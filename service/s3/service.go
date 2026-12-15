package s3

import (
	"fmt"
	"strings"

	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/internal/protocol/body"
	"github.com/ks3sdklib/aws-sdk-go/internal/signer/v2"
	"github.com/ks3sdklib/aws-sdk-go/internal/signer/v4"
)

// S3 客户端。
type S3 struct {
	*aws.Service
}

// 用于自定义服务初始化逻辑。
var initService func(*aws.Service)

// 用于自定义请求初始化逻辑。
var initRequest func(*aws.Request)

// New 返回一个新的 S3 客户端。
func New(config *aws.Config) *S3 {
	service := &aws.Service{
		Config:      aws.DefaultConfig.Merge(config),
		ServiceName: "s3",
		APIVersion:  "2006-03-01",
	}
	service.Initialize()

	if service.Config.SignerVersion == "V4" || service.Config.SignerVersion == "V4_UNSIGNED_PAYLOAD_SIGNER" {
		service.Handlers.Sign.PushBack(v4.Sign)
	} else {
		service.Handlers.Sign.PushBack(v2.Sign)
	}

	service.Handlers.Build.PushBack(body.Build)
	service.Handlers.Build.PushBack(limitUploadBandwidth)
	service.Handlers.Unmarshal.PushBack(body.UnmarshalBody)
	service.Handlers.UnmarshalMeta.PushBack(body.UnmarshalMeta)
	service.Handlers.UnmarshalMeta.PushBack(limitDownloadBandwidth)
	service.Handlers.UnmarshalError.PushBack(body.UnmarshalError)

	if initService != nil {
		initService(service)
	}

	return &S3{service}
}

// limitUploadBandwidth 为带请求体的上传请求注入带宽限速。
func limitUploadBandwidth(r *aws.Request) {
	limiter := r.Config.UploadBandwidthLimit
	if limiter == nil || r.Body == nil || r.HTTPRequest.Body == nil {
		return
	}
	switch r.HTTPRequest.Method {
	case "GET", "DELETE", "HEAD":
		return
	}
	r.HTTPRequest.Body = aws.NewBandwidthLimitedReadCloser(r.HTTPRequest.Body, limiter, r.HTTPRequest.Context())
}

// limitDownloadBandwidth 为 GetObject 的响应体注入带宽限速。
func limitDownloadBandwidth(r *aws.Request) {
	limiter := r.Config.DownloadBandwidthLimit
	if limiter == nil || r.Operation.Name != "GetObject" ||
		r.HTTPResponse == nil || r.HTTPResponse.Body == nil {
		return
	}
	r.HTTPResponse.Body = aws.NewBandwidthLimitedReadCloser(r.HTTPResponse.Body, limiter, r.HTTPRequest.Context())
}

// 最小带宽，单位：字节/秒。
const minBandwidth = 1024

func checkBandwidth(bytesPerSecond int64) error {
	if bytesPerSecond < minBandwidth {
		return fmt.Errorf("bandwidth must be at least %d byte/s", minBandwidth)
	}
	return nil
}

// LimitUploadBandwidth 设置上传带宽限速，单位：字节/秒，最小 1KB/s。
func (c *S3) LimitUploadBandwidth(bytesPerSecond int64) error {
	if err := checkBandwidth(bytesPerSecond); err != nil {
		return err
	}
	c.Config.UploadBandwidthLimit = aws.NewBandwidthLimiter(bytesPerSecond)
	return nil
}

// LimitDownloadBandwidth 设置下载带宽限速，单位：字节/秒，最小 1KB/s。
func (c *S3) LimitDownloadBandwidth(bytesPerSecond int64) error {
	if err := checkBandwidth(bytesPerSecond); err != nil {
		return err
	}
	c.Config.DownloadBandwidthLimit = aws.NewBandwidthLimiter(bytesPerSecond)
	return nil
}

// LimitBandwidth 将上传和下载带宽各自限速为指定值，单位：字节/秒，最小 1KB/s。
func (c *S3) LimitBandwidth(bytesPerSecond int64) error {
	if err := checkBandwidth(bytesPerSecond); err != nil {
		return err
	}
	c.Config.UploadBandwidthLimit = aws.NewBandwidthLimiter(bytesPerSecond)
	c.Config.DownloadBandwidthLimit = aws.NewBandwidthLimiter(bytesPerSecond)
	return nil
}

func (c *S3) newRequest(op *aws.Operation, params, data interface{}) *aws.Request {
	r := aws.NewRequest(c.Service, op, params, data)
	if r.Config.DomainMode {
		r.HTTPRequest.URL.Path = strings.Replace(r.HTTPRequest.URL.Path, "/{Bucket}", "", -1)
		if r.HTTPRequest.URL.Path == "" {
			r.HTTPRequest.URL.Path = "/"
		}
	} else {
		updateHostWithBucket(r)
	}
	// 存在自定义请求初始化逻辑时执行。
	if initRequest != nil {
		initRequest(r)
	}
	return r
}
