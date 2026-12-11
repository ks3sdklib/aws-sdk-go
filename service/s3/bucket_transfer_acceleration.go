package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type PutBucketTransferAccelerationInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 存储桶传输加速配置。
	TransferAccelerationConfiguration *TransferAccelerationConfiguration `locationName:"TransferAccelerationConfiguration" type:"structure" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketTransferAccelerationInput `json:"-" xml:"-"`
}

type metadataPutBucketTransferAccelerationInput struct {
	SDKShapeTraits bool `type:"structure" payload:"TransferAccelerationConfiguration"`

	AutoFillMD5 bool
}

type TransferAccelerationConfiguration struct {
	// 存储桶是否已启用传输加速。
	Enabled *bool `locationName:"Enabled" type:"boolean" required:"true"`
}

type PutBucketTransferAccelerationOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) PutBucketTransferAccelerationRequest(input *PutBucketTransferAccelerationInput) (req *aws.Request, output *PutBucketTransferAccelerationOutput) {
	op := &aws.Operation{
		Name:       "PutBucketTransferAcceleration",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?transferAcceleration",
	}

	if input == nil {
		input = &PutBucketTransferAccelerationInput{}
	}

	input.AutoFillMD5 = true
	req = c.newRequest(op, input, output)
	output = &PutBucketTransferAccelerationOutput{}
	req.Data = output
	return
}

// PutBucketTransferAcceleration 设置存储桶传输加速配置。
func (c *S3) PutBucketTransferAcceleration(input *PutBucketTransferAccelerationInput) (*PutBucketTransferAccelerationOutput, error) {
	req, out := c.PutBucketTransferAccelerationRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutBucketTransferAccelerationWithContext(ctx aws.Context, input *PutBucketTransferAccelerationInput) (*PutBucketTransferAccelerationOutput, error) {
	req, out := c.PutBucketTransferAccelerationRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetBucketTransferAccelerationInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetBucketTransferAccelerationOutput struct {
	// 存储桶传输加速配置。
	TransferAccelerationConfiguration *TransferAccelerationConfiguration `locationName:"TransferAccelerationConfiguration" type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketTransferAccelerationOutput `json:"-" xml:"-"`
}

type metadataGetBucketTransferAccelerationOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"TransferAccelerationConfiguration"`
}

func (c *S3) GetBucketTransferAccelerationRequest(input *GetBucketTransferAccelerationInput) (req *aws.Request, output *GetBucketTransferAccelerationOutput) {
	op := &aws.Operation{
		Name:       "GetBucketTransferAcceleration",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?transferAcceleration",
	}

	if input == nil {
		input = &GetBucketTransferAccelerationInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetBucketTransferAccelerationOutput{}
	req.Data = output
	return
}

// GetBucketTransferAcceleration 获取存储桶传输加速配置。
func (c *S3) GetBucketTransferAcceleration(input *GetBucketTransferAccelerationInput) (*GetBucketTransferAccelerationOutput, error) {
	req, out := c.GetBucketTransferAccelerationRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketTransferAccelerationWithContext(ctx aws.Context, input *GetBucketTransferAccelerationInput) (*GetBucketTransferAccelerationOutput, error) {
	req, out := c.GetBucketTransferAccelerationRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
