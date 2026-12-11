package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
	"time"
)

type PutBucketDataRedundancySwitchInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`
	// 存储桶的数据冗余类型，取值 LRS（本地冗余存储）、ZRS（同城冗余存储）。
	DataRedundancyType *string `location:"header" locationName:"x-amz-data-redundancy-type" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type PutBucketDataRedundancySwitchOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`
	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) PutBucketDataRedundancySwitchRequest(input *PutBucketDataRedundancySwitchInput) (req *aws.Request, output *PutBucketDataRedundancySwitchOutput) {
	op := &aws.Operation{
		Name:       "PutBucketDataRedundancySwitch",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?dataRedundancySwitch",
	}

	if input == nil {
		input = &PutBucketDataRedundancySwitchInput{}
	}

	req = c.newRequest(op, input, output)
	output = &PutBucketDataRedundancySwitchOutput{}
	req.Data = output
	return
}

// PutBucketDataRedundancySwitch 设置存储桶的数据冗余类型。
func (c *S3) PutBucketDataRedundancySwitch(input *PutBucketDataRedundancySwitchInput) (*PutBucketDataRedundancySwitchOutput, error) {
	req, out := c.PutBucketDataRedundancySwitchRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutBucketDataRedundancySwitchWithContext(ctx aws.Context, input *PutBucketDataRedundancySwitchInput) (*PutBucketDataRedundancySwitchOutput, error) {
	req, out := c.PutBucketDataRedundancySwitchRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetBucketDataRedundancySwitchInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetBucketDataRedundancySwitchOutput struct {
	// 存储桶数据冗余开关配置。
	DataRedundancySwitch *DataRedundancySwitch `locationName:"DataRedundancySwitch" type:"structure"`
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`
	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketDataRedundancySwitchOutput `json:"-" xml:"-"`
}

type DataRedundancySwitch struct {
	// 存储桶的数据冗余类型。
	DataRedundancyType *string `locationName:"DataRedundancyType" type:"string"`
	// 同城冗余开启时间。
	SwitchTime *time.Time `locationName:"SwitchTime" type:"timestamp" timestampFormat:"iso8601"`
}

type metadataGetBucketDataRedundancySwitchOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"DataRedundancySwitch"`
}

func (c *S3) GetBucketDataRedundancySwitchRequest(input *GetBucketDataRedundancySwitchInput) (req *aws.Request, output *GetBucketDataRedundancySwitchOutput) {
	op := &aws.Operation{
		Name:       "GetBucketDataRedundancySwitch",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?dataRedundancySwitch",
	}

	if input == nil {
		input = &GetBucketDataRedundancySwitchInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetBucketDataRedundancySwitchOutput{}
	req.Data = output
	return
}

// GetBucketDataRedundancySwitch 获取存储桶的数据冗余开关配置。
func (c *S3) GetBucketDataRedundancySwitch(input *GetBucketDataRedundancySwitchInput) (*GetBucketDataRedundancySwitchOutput, error) {
	req, out := c.GetBucketDataRedundancySwitchRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketDataRedundancySwitchWithContext(ctx aws.Context, input *GetBucketDataRedundancySwitchInput) (*GetBucketDataRedundancySwitchOutput, error) {
	req, out := c.GetBucketDataRedundancySwitchRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
