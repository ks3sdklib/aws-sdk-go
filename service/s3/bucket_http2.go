package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type PutBucketHttp2Input struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// HTTP/2 配置。
	Http2Configuration *Http2Configuration `locationName:"Http2Configuration" type:"structure" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketHttp2Input `json:"-" xml:"-"`
}

type metadataPutBucketHttp2Input struct {
	SDKShapeTraits bool `type:"structure" payload:"Http2Configuration"`

	AutoFillMD5 bool
}

// Http2Configuration HTTP/2 配置。
type Http2Configuration struct {
	// HTTP/2 协议的开启状态。Enabled 表示开启，Disabled 表示关闭。
	Status *string `locationName:"Status" type:"string" required:"true"`
}

type PutBucketHttp2Output struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataPutBucketHttp2Output `json:"-" xml:"-"`
}

type metadataPutBucketHttp2Output struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) PutBucketHttp2Request(input *PutBucketHttp2Input) (req *aws.Request, output *PutBucketHttp2Output) {
	op := &aws.Operation{
		Name:       "PutBucketHttp2",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?http2",
	}

	if input == nil {
		input = &PutBucketHttp2Input{}
	}

	input.AutoFillMD5 = true
	req = c.newRequest(op, input, output)
	output = &PutBucketHttp2Output{}
	req.Data = output
	return
}

// PutBucketHttp2 设置桶 HTTP/2 配置。
func (c *S3) PutBucketHttp2(input *PutBucketHttp2Input) (*PutBucketHttp2Output, error) {
	req, out := c.PutBucketHttp2Request(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutBucketHttp2WithContext(ctx aws.Context, input *PutBucketHttp2Input) (*PutBucketHttp2Output, error) {
	req, out := c.PutBucketHttp2Request(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetBucketHttp2Input struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetBucketHttp2Output struct {
	// HTTP/2 配置。
	Http2Configuration *Http2Configuration `locationName:"Http2Configuration" type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketHttp2Output `json:"-" xml:"-"`
}

type metadataGetBucketHttp2Output struct {
	SDKShapeTraits bool `type:"structure" payload:"Http2Configuration"`
}

func (c *S3) GetBucketHttp2Request(input *GetBucketHttp2Input) (req *aws.Request, output *GetBucketHttp2Output) {
	op := &aws.Operation{
		Name:       "GetBucketHttp2",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?http2",
	}

	if input == nil {
		input = &GetBucketHttp2Input{}
	}

	req = c.newRequest(op, input, output)
	output = &GetBucketHttp2Output{}
	req.Data = output
	return
}

// GetBucketHttp2 获取桶 HTTP/2 配置。
func (c *S3) GetBucketHttp2(input *GetBucketHttp2Input) (*GetBucketHttp2Output, error) {
	req, out := c.GetBucketHttp2Request(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketHttp2WithContext(ctx aws.Context, input *GetBucketHttp2Input) (*GetBucketHttp2Output, error) {
	req, out := c.GetBucketHttp2Request(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
