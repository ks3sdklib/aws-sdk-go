package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type PutBucketLoggingInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 桶日志状态配置。
	BucketLoggingStatus *BucketLoggingStatus `locationName:"BucketLoggingStatus" type:"structure" required:"true" xmlURI:"http://s3.amazonaws.com/doc/2006-03-01/"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketLoggingInput `json:"-" xml:"-"`
}

type metadataPutBucketLoggingInput struct {
	SDKShapeTraits bool `type:"structure" payload:"BucketLoggingStatus"`
}

// BucketLoggingStatus 桶日志状态配置。
type BucketLoggingStatus struct {
	// 日志配置信息。
	LoggingEnabled *LoggingEnabled `type:"structure"`

	metadataBucketLoggingStatus `json:"-" xml:"-"`
}

type metadataBucketLoggingStatus struct {
	SDKShapeTraits bool `type:"structure"`
}

// LoggingEnabled 日志配置信息。
type LoggingEnabled struct {
	// 存储服务器访问日志的目标桶，可为任意桶（含被记录桶本身）；
	// 多个源桶投递到同一目标桶时需为每个源桶设置不同的 TargetPrefix 以区分日志文件。
	TargetBucket *string `type:"string"`

	// 日志授权目标列表。
	TargetGrants []*TargetGrant `locationNameList:"Grant" type:"list"`

	// 指定日志文件 Key 的前缀。
	TargetPrefix *string `type:"string"`

	metadataLoggingEnabled `json:"-" xml:"-"`
}

type metadataLoggingEnabled struct {
	SDKShapeTraits bool `type:"structure"`
}

// TargetGrant 日志授权目标。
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

type PutBucketLoggingOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataPutBucketLoggingOutput `json:"-" xml:"-"`
}

type metadataPutBucketLoggingOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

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

func (c *S3) PutBucketLoggingWithContext(ctx aws.Context, input *PutBucketLoggingInput) (*PutBucketLoggingOutput, error) {
	req, out := c.PutBucketLoggingRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetBucketLoggingInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataGetBucketLoggingInput `json:"-" xml:"-"`
}

type metadataGetBucketLoggingInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type GetBucketLoggingOutput struct {
	// 日志配置信息。
	LoggingEnabled *LoggingEnabled `type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketLoggingOutput `json:"-" xml:"-"`
}

type metadataGetBucketLoggingOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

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

func (c *S3) GetBucketLoggingWithContext(ctx aws.Context, input *GetBucketLoggingInput) (*GetBucketLoggingOutput, error) {
	req, out := c.GetBucketLoggingRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
