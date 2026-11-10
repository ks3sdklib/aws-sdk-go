package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

// PutBucketLoggingInput 设置桶日志配置的输入参数
type PutBucketLoggingInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 桶日志状态配置的容器。
	BucketLoggingStatus *BucketLoggingStatus `locationName:"BucketLoggingStatus" type:"structure" required:"true" xmlURI:"http://s3.amazonaws.com/doc/2006-03-01/"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketLoggingInput `json:"-" xml:"-"`
}

type metadataPutBucketLoggingInput struct {
	SDKShapeTraits bool `type:"structure" payload:"BucketLoggingStatus"`
}

// BucketLoggingStatus 桶日志状态配置的容器
type BucketLoggingStatus struct {
	// 日志配置信息。
	LoggingEnabled *LoggingEnabled `type:"structure"`

	metadataBucketLoggingStatus `json:"-" xml:"-"`
}

type metadataBucketLoggingStatus struct {
	SDKShapeTraits bool `type:"structure"`
}

// LoggingEnabled 日志配置信息
type LoggingEnabled struct {
	// 指定用于存储服务器访问日志的目标桶。
	// 日志可投递到您拥有的任意桶，包括被记录的桶本身；多个桶的日志也可投递到同一目标桶，
	// 此时需为每个源桶设置不同的 TargetPrefix，以便按 key 区分日志文件。
	TargetBucket *string `type:"string"`

	// 日志授权目标列表。
	TargetGrants []*TargetGrant `locationNameList:"Grant" type:"list"`

	// 指定日志文件 key 的前缀。
	TargetPrefix *string `type:"string"`

	metadataLoggingEnabled `json:"-" xml:"-"`
}

type metadataLoggingEnabled struct {
	SDKShapeTraits bool `type:"structure"`
}

// TargetGrant 日志授权目标
type TargetGrant struct {
	// 被授权人信息。
	Grantee *Grantee `type:"structure"`

	// 授予被授权人对桶的日志访问权限。
	Permission *string `type:"string"`

	metadataTargetGrant `json:"-" xml:"-"`
}

type metadataTargetGrant struct {
	SDKShapeTraits bool `type:"structure"`
}

// PutBucketLoggingOutput 设置桶日志配置的输出参数
type PutBucketLoggingOutput struct {
	metadataPutBucketLoggingOutput `json:"-" xml:"-"`

	// http响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

type metadataPutBucketLoggingOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

// PutBucketLoggingRequest 设置桶日志配置操作的请求。
func (c *S3) PutBucketLoggingRequest(input *PutBucketLoggingInput) (req *aws.Request, output *PutBucketLoggingOutput) {
	op := &aws.Operation{
		Name:       "PutBucketLogging",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?logging",
	}

	if input == nil {
		input = &PutBucketLoggingInput{}
	}

	req = c.newRequest(op, input, output)
	output = &PutBucketLoggingOutput{}
	req.Data = output
	return
}

// PutBucketLogging 设置桶日志配置。
func (c *S3) PutBucketLogging(input *PutBucketLoggingInput) (*PutBucketLoggingOutput, error) {
	req, out := c.PutBucketLoggingRequest(input)
	err := req.Send()
	return out, err
}

// PutBucketLoggingWithContext 设置桶日志配置，支持传入上下文。
func (c *S3) PutBucketLoggingWithContext(ctx aws.Context, input *PutBucketLoggingInput) (*PutBucketLoggingOutput, error) {
	req, out := c.PutBucketLoggingRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// GetBucketLoggingInput 获取桶日志配置的输入参数
type GetBucketLoggingInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataGetBucketLoggingInput `json:"-" xml:"-"`
}

type metadataGetBucketLoggingInput struct {
	SDKShapeTraits bool `type:"structure"`
}

// GetBucketLoggingOutput 获取桶日志配置的输出参数
type GetBucketLoggingOutput struct {
	// 日志配置信息。
	LoggingEnabled *LoggingEnabled `type:"structure"`

	metadataGetBucketLoggingOutput `json:"-" xml:"-"`

	// http响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

type metadataGetBucketLoggingOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

// GetBucketLoggingRequest 获取桶日志配置操作的请求。
func (c *S3) GetBucketLoggingRequest(input *GetBucketLoggingInput) (req *aws.Request, output *GetBucketLoggingOutput) {
	op := &aws.Operation{
		Name:       "GetBucketLogging",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?logging",
	}

	if input == nil {
		input = &GetBucketLoggingInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetBucketLoggingOutput{}
	req.Data = output
	return
}

// GetBucketLogging 获取桶日志配置。
func (c *S3) GetBucketLogging(input *GetBucketLoggingInput) (*GetBucketLoggingOutput, error) {
	req, out := c.GetBucketLoggingRequest(input)
	err := req.Send()
	return out, err
}

// GetBucketLoggingWithContext 获取桶日志配置，支持传入上下文。
func (c *S3) GetBucketLoggingWithContext(ctx aws.Context, input *GetBucketLoggingInput) (*GetBucketLoggingOutput, error) {
	req, out := c.GetBucketLoggingRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
