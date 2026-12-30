package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/internal/apierr"
	"time"
)

type GeneratePresignedUrlInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 预签名请求使用的 HTTP 方法。
	HTTPMethod HTTPMethod `locationName:"HTTPMethod" type:"string" required:"true"`

	// 预签名 URL 的过期时间，单位：秒。
	Expires int64 `locationName:"Expires" type:"integer" required:"true"`

	// 应用于对象的预定义 ACL。
	ACL *string `location:"header" locationName:"x-amz-acl" type:"string"`

	// 描述对象数据格式的标准 MIME 类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	ContentMd5 *string `location:"header" locationName:"Content-Md5" type:"string"`

	// 随对象一起存储的元数据。
	Metadata map[string]*string `location:"headers" locationName:"x-amz-meta-" type:"map"`

	// 单次请求的带宽限制，单位：bit。例如 10 * 1024 * 1024 * 8 表示 10MB/s。
	TrafficLimit *int64 `location:"querystring" locationName:"x-kss-traffic-limit"  type:"integer"`

	// 设置响应的 Cache-Control 头。
	ResponseCacheControl *string `location:"querystring" locationName:"response-cache-control" type:"string"`

	// 设置响应的 Content-Disposition 头。
	ResponseContentDisposition *string `location:"querystring" locationName:"response-content-disposition" type:"string"`

	// 设置响应的 Content-Encoding 头。
	ResponseContentEncoding *string `location:"querystring" locationName:"response-content-encoding" type:"string"`

	// 设置响应的 Content-Language 头。
	ResponseContentLanguage *string `location:"querystring" locationName:"response-content-language" type:"string"`

	// 设置响应的 Content-Type 头。
	ResponseContentType *string `location:"querystring" locationName:"response-content-type" type:"string"`

	// 设置响应的 Expires 头。
	ResponseExpires *time.Time `location:"querystring" locationName:"response-expires" type:"timestamp" timestampFormat:"iso8601"`

	// 已废弃，请改用 ExtendHeaders。
	Headers map[string]*string `location:"extendHeaders" type:"map"`

	// 已废弃，请改用 ExtendQueryParams。
	Parameters map[string]*string `location:"extendQueryParams" type:"map"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataGeneratePresignedUrlInput `json:"-" xml:"-"`
}

type metadataGeneratePresignedUrlInput struct {
	SDKShapeTraits bool `type:"structure" payload:"GeneratePresignedUrlInput"`
}

type GeneratePresignedUrlOutput struct {
	url *string
}

// GeneratePresignedUrl 为对象生成预签名 URL。
func (c *S3) GeneratePresignedUrl(input *GeneratePresignedUrlInput) (url string, err error) {
	if input == nil {
		input = &GeneratePresignedUrlInput{}
	}

	op := &aws.Operation{
		HTTPMethod: string(input.HTTPMethod),
		HTTPPath:   "/{Bucket}/{Key+}",
	}

	if input.ExtendHeaders == nil {
		input.ExtendHeaders = input.Headers
	}

	if input.ExtendQueryParams == nil {
		input.ExtendQueryParams = input.Parameters
	}

	output := &GeneratePresignedUrlOutput{}
	req := c.newRequest(op, input, output)

	aws.ValidateParameters(req)
	if req.Error != nil {
		return "", req.Error
	}

	if string(input.HTTPMethod) == "" {
		return "", apierr.New("InvalidParameter", "missing required parameter: HTTPMethod", nil)
	}

	if input.Expires <= 0 {
		return "", apierr.New("InvalidParameter", "Expires is required and must bigger than 0", nil)
	}

	if IsV4Signature(c.Config.SignerVersion) {
		if input.Expires > 604800 {
			return "", apierr.New("InvalidParameter", "Expires must between 1 and 604800 in V4 signature", nil)
		}
		req.ExpireTime = input.Expires
	} else {
		req.ExpireTime = input.Expires + time.Now().Unix()
	}

	if err := req.Sign(); err != nil {
		return "", err
	}

	return req.HTTPRequest.URL.String(), nil
}
