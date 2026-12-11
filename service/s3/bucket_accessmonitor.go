package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type PutBucketAccessMonitorInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 存储桶访问追踪配置。
	AccessMonitorConfiguration *AccessMonitorConfiguration `locationName:"AccessMonitorConfiguration" type:"structure" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketAccessMonitorInput `json:"-" xml:"-"`
}

type metadataPutBucketAccessMonitorInput struct {
	SDKShapeTraits bool `type:"structure" payload:"AccessMonitorConfiguration"`
}

type AccessMonitorConfiguration struct {
	// 是否启用访问追踪，取值 Enabled（以访问追踪启用时间作为桶内所有对象的默认最后访问时间）、
	// Disabled（仅当桶内不存在匹配最后访问时间的生命周期规则时可改为 Disabled）。
	Status *string `locationName:"Status" type:"string" required:"true"`
}

type PutBucketAccessMonitorOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) PutBucketAccessMonitorRequest(input *PutBucketAccessMonitorInput) (req *aws.Request, output *PutBucketAccessMonitorOutput) {
	op := &aws.Operation{
		Name:       "PutBucketAccessMonitor",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?accessmonitor",
	}

	if input == nil {
		input = &PutBucketAccessMonitorInput{}
	}

	req = c.newRequest(op, input, output)
	output = &PutBucketAccessMonitorOutput{}
	req.Data = output
	return
}

// PutBucketAccessMonitor 设置存储桶访问追踪配置。
func (c *S3) PutBucketAccessMonitor(input *PutBucketAccessMonitorInput) (*PutBucketAccessMonitorOutput, error) {
	req, out := c.PutBucketAccessMonitorRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutBucketAccessMonitorWithContext(ctx aws.Context, input *PutBucketAccessMonitorInput) (*PutBucketAccessMonitorOutput, error) {
	req, out := c.PutBucketAccessMonitorRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetBucketAccessMonitorInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetBucketAccessMonitorOutput struct {
	// 存储桶访问追踪配置。
	AccessMonitorConfiguration *AccessMonitorConfiguration `locationName:"AccessMonitorConfiguration" type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketAccessMonitorOutput `json:"-" xml:"-"`
}

type metadataGetBucketAccessMonitorOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"AccessMonitorConfiguration"`
}

func (c *S3) GetBucketAccessMonitorRequest(input *GetBucketAccessMonitorInput) (req *aws.Request, output *GetBucketAccessMonitorOutput) {
	op := &aws.Operation{
		Name:       "GetBucketAccessMonitor",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?accessmonitor",
	}

	if input == nil {
		input = &GetBucketAccessMonitorInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetBucketAccessMonitorOutput{}
	req.Data = output
	return
}

// GetBucketAccessMonitor 获取存储桶访问追踪配置。
func (c *S3) GetBucketAccessMonitor(input *GetBucketAccessMonitorInput) (*GetBucketAccessMonitorOutput, error) {
	req, out := c.GetBucketAccessMonitorRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketAccessMonitorWithContext(ctx aws.Context, input *GetBucketAccessMonitorInput) (*GetBucketAccessMonitorOutput, error) {
	req, out := c.GetBucketAccessMonitorRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
