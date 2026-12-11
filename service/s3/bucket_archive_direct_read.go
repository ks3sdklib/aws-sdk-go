package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type PutBucketArchiveDirectReadInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 归档直读配置。
	ArchiveDirectReadConfiguration *ArchiveDirectReadConfiguration `locationName:"ArchiveDirectReadConfiguration" type:"structure" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketArchiveDirectReadInput `json:"-" xml:"-"`
}

type metadataPutBucketArchiveDirectReadInput struct {
	SDKShapeTraits bool `type:"structure" payload:"ArchiveDirectReadConfiguration"`

	AutoFillMD5 bool
}

// ArchiveDirectReadConfiguration 归档直读配置。
type ArchiveDirectReadConfiguration struct {
	// 是否开启归档直读。true：开启，false：关闭。
	Enabled *bool `locationName:"Enabled" type:"boolean" required:"true"`
}

type PutBucketArchiveDirectReadOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataPutBucketArchiveDirectReadOutput `json:"-" xml:"-"`
}

type metadataPutBucketArchiveDirectReadOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) PutBucketArchiveDirectReadRequest(input *PutBucketArchiveDirectReadInput) (req *aws.Request, output *PutBucketArchiveDirectReadOutput) {
	op := &aws.Operation{
		Name:       "PutBucketArchiveDirectRead",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?archiveDirectRead",
	}

	if input == nil {
		input = &PutBucketArchiveDirectReadInput{}
	}

	input.AutoFillMD5 = true
	req = c.newRequest(op, input, output)
	output = &PutBucketArchiveDirectReadOutput{}
	req.Data = output
	return
}

// PutBucketArchiveDirectRead 设置桶归档直读配置。
func (c *S3) PutBucketArchiveDirectRead(input *PutBucketArchiveDirectReadInput) (*PutBucketArchiveDirectReadOutput, error) {
	req, out := c.PutBucketArchiveDirectReadRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutBucketArchiveDirectReadWithContext(ctx aws.Context, input *PutBucketArchiveDirectReadInput) (*PutBucketArchiveDirectReadOutput, error) {
	req, out := c.PutBucketArchiveDirectReadRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetBucketArchiveDirectReadInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetBucketArchiveDirectReadOutput struct {
	// 归档直读配置。
	ArchiveDirectReadConfiguration *ArchiveDirectReadConfiguration `locationName:"ArchiveDirectReadConfiguration" type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketArchiveDirectReadOutput `json:"-" xml:"-"`
}

type metadataGetBucketArchiveDirectReadOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"ArchiveDirectReadConfiguration"`
}

func (c *S3) GetBucketArchiveDirectReadRequest(input *GetBucketArchiveDirectReadInput) (req *aws.Request, output *GetBucketArchiveDirectReadOutput) {
	op := &aws.Operation{
		Name:       "GetBucketArchiveDirectRead",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?archiveDirectRead",
	}

	if input == nil {
		input = &GetBucketArchiveDirectReadInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetBucketArchiveDirectReadOutput{}
	req.Data = output
	return
}

// GetBucketArchiveDirectRead 获取桶归档直读配置。
func (c *S3) GetBucketArchiveDirectRead(input *GetBucketArchiveDirectReadInput) (*GetBucketArchiveDirectReadOutput, error) {
	req, out := c.GetBucketArchiveDirectReadRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketArchiveDirectReadWithContext(ctx aws.Context, input *GetBucketArchiveDirectReadInput) (*GetBucketArchiveDirectReadOutput, error) {
	req, out := c.GetBucketArchiveDirectReadRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
