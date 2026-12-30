package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
	"time"
)

type PutBucketRetentionInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	RetentionConfiguration *BucketRetentionConfiguration `locationName:"RetentionConfiguration" type:"structure"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketRetentionInput `json:"-" xml:"-"`
}

type metadataPutBucketRetentionInput struct {
	SDKShapeTraits bool `type:"structure" payload:"RetentionConfiguration"`

	AutoFillMD5 bool
}

type BucketRetentionConfiguration struct {
	// 是否启用回收站的多版本功能。请求未携带此参数时，默认启用多版本。
	EnableMultipleVersion *bool `locationName:"EnableMultipleVersion" type:"boolean"`

	// 回收站规则，包含一条具体的回收站规则。
	Rule *RetentionRule `locationName:"Rule" type:"structure" required:"true"`
}

type RetentionRule struct {
	// 回收站的启用状态，不区分大小写，取值 Enabled/Disabled。Enabled 表示启用回收站，Disabled 表示禁用回收站。
	Status *string `locationName:"Status" type:"string" required:"true"`

	// 对象进入回收站后多少天被彻底删除，取值范围 1-365；未设置时对象将永久保留在回收站中。
	Days *int64 `locationName:"Days" type:"integer"`
}

type PutBucketRetentionOutput struct {
	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) PutBucketRetentionRequest(input *PutBucketRetentionInput) (req *aws.Request, output *PutBucketRetentionOutput) {
	op := &aws.Operation{
		Name:       "PutBucketRetention",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?retention",
	}

	if input == nil {
		input = &PutBucketRetentionInput{}
	}

	input.AutoFillMD5 = true
	req = c.newRequest(op, input, output)
	output = &PutBucketRetentionOutput{}
	req.Data = output
	return
}

// PutBucketRetention 设置桶的回收站配置。
func (c *S3) PutBucketRetention(input *PutBucketRetentionInput) (*PutBucketRetentionOutput, error) {
	req, out := c.PutBucketRetentionRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutBucketRetentionWithContext(ctx aws.Context, input *PutBucketRetentionInput) (*PutBucketRetentionOutput, error) {
	req, out := c.PutBucketRetentionRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetBucketRetentionInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetBucketRetentionOutput struct {
	RetentionConfiguration *BucketRetentionConfiguration `locationName:"RetentionConfiguration" type:"structure"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketRetentionOutput `json:"-" xml:"-"`
}

type metadataGetBucketRetentionOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"RetentionConfiguration"`
}

func (c *S3) GetBucketRetentionRequest(input *GetBucketRetentionInput) (req *aws.Request, output *GetBucketRetentionOutput) {
	op := &aws.Operation{
		Name:       "GetBucketRetention",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?retention",
	}

	if input == nil {
		input = &GetBucketRetentionInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetBucketRetentionOutput{
		RetentionConfiguration: &BucketRetentionConfiguration{},
	}
	req.Data = output
	return
}

// GetBucketRetention 获取桶的回收站配置。
func (c *S3) GetBucketRetention(input *GetBucketRetentionInput) (*GetBucketRetentionOutput, error) {
	req, out := c.GetBucketRetentionRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketRetentionWithContext(ctx aws.Context, input *GetBucketRetentionInput) (*GetBucketRetentionOutput, error) {
	req, out := c.GetBucketRetentionRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type ListRetentionInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 指定列举桶内对象时的起始 Key。
	Marker *string `location:"querystring" locationName:"marker" type:"string"`

	// 指定响应中返回的最大 Key 数量。响应可能返回更少的 Key，但不会超过此值。
	MaxKeys *int64 `location:"querystring" locationName:"max-keys" type:"integer"`

	// 仅返回以指定前缀开头的 Key。
	Prefix *string `location:"querystring" locationName:"prefix" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type ListRetentionOutput struct {
	// 回收站对象列表信息。
	ListRetentionResult *ListRetentionResult `locationName:"ListRetentionResult" type:"structure"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataListRetentionOutput `json:"-" xml:"-"`
}

type metadataListRetentionOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"ListRetentionResult"`
}

type ListRetentionResult struct {
	// 存储桶名称。
	Name *string `type:"string"`

	// 本次列举请求指定的 Key 前缀。
	Prefix *string `type:"string"`

	// 返回对象的最大数量，默认为 1000。
	MaxKeys *int64 `type:"integer"`

	// 本次列举的起始位置（起始 Key）。
	Marker *string `type:"string"`

	// 下次列举的起始位置。可作为下一次 ListRetention 请求的 marker 参数。
	NextMarker *string `type:"string"`

	// 是否已被截断。当对象列表的记录数超过设定上限时，返回结果会被截断。
	IsTruncated *bool `type:"boolean"`

	// 对象 Key 的编码方式。
	EncodingType *string `type:"string"`

	// 列举出的对象列表。
	Contents []*RetentionObject `type:"list" flattened:"true"`
}

type RetentionObject struct {
	// 对象 Key。
	Key *string `type:"string"`

	// 对象大小，单位：字节。
	Size *int64 `type:"integer"`

	// 对象的实体标签 ETag，上传对象时生成，用于标识对象内容。
	ETag *string `type:"string"`

	// 对象最后修改时间。
	LastModified *time.Time `type:"timestamp" timestampFormat:"iso8601"`

	// 桶拥有者信息。
	Owner *Owner `type:"structure"`

	// 对象使用的存储类型。
	StorageClass *string `type:"string"`

	// 对象在回收站中的删除 ID。
	RetentionId *string `type:"string"`

	// 对象进入回收站的时间。
	RecycleTime *time.Time `type:"timestamp" timestampFormat:"iso8601"`

	// 对象从回收站被彻底删除的时间。
	EstimatedClearTime *time.Time `type:"timestamp" timestampFormat:"iso8601"`
}

func (c *S3) ListRetentionRequest(input *ListRetentionInput) (req *aws.Request, output *ListRetentionOutput) {
	op := &aws.Operation{
		Name:       "ListRetention",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?recycle",
	}

	if input == nil {
		input = &ListRetentionInput{}
	}

	req = c.newRequest(op, input, output)
	output = &ListRetentionOutput{}
	req.Data = output
	return
}

// ListRetention 列出回收站中的对象。
func (c *S3) ListRetention(input *ListRetentionInput) (*ListRetentionOutput, error) {
	req, out := c.ListRetentionRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) ListRetentionWithContext(ctx aws.Context, input *ListRetentionInput) (*ListRetentionOutput, error) {
	req, out := c.ListRetentionRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type RecoverObjectInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 从回收站恢复对象时若桶内已存在同名对象是否覆盖，true 为覆盖，被覆盖的桶内对象将进入回收站。
	RetentionOverwrite *bool `location:"header" locationName:"x-kss-retention-overwrite" type:"boolean"`

	// 指定要恢复对象的删除 ID。不传该请求头时，默认仅恢复最新版本。
	RetentionId *string `location:"header" locationName:"x-kss-retention-id" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type RecoverObjectOutput struct {
	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) RecoverObjectRequest(input *RecoverObjectInput) (req *aws.Request, output *RecoverObjectOutput) {
	op := &aws.Operation{
		Name:       "RecoverObject",
		HTTPMethod: "POST",
		HTTPPath:   "/{Bucket}/{Key+}?recover",
	}

	if input == nil {
		input = &RecoverObjectInput{}
	}

	req = c.newRequest(op, input, output)
	output = &RecoverObjectOutput{}
	req.Data = output
	return
}

// RecoverObject 从回收站恢复对象。
func (c *S3) RecoverObject(input *RecoverObjectInput) (*RecoverObjectOutput, error) {
	req, out := c.RecoverObjectRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) RecoverObjectWithContext(ctx aws.Context, input *RecoverObjectInput) (*RecoverObjectOutput, error) {
	req, out := c.RecoverObjectRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type ClearObjectInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 指定被删除对象的删除 ID。
	RetentionId *string `location:"header" locationName:"x-kss-retention-id" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type ClearObjectOutput struct {
	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) ClearObjectRequest(input *ClearObjectInput) (req *aws.Request, output *ClearObjectOutput) {
	op := &aws.Operation{
		Name:       "ClearObject",
		HTTPMethod: "DELETE",
		HTTPPath:   "/{Bucket}/{Key+}?clear",
	}

	if input == nil {
		input = &ClearObjectInput{}
	}

	req = c.newRequest(op, input, output)
	output = &ClearObjectOutput{}
	req.Data = output
	return
}

// ClearObject 从回收站中彻底删除对象。
func (c *S3) ClearObject(input *ClearObjectInput) (*ClearObjectOutput, error) {
	req, out := c.ClearObjectRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) ClearObjectWithContext(ctx aws.Context, input *ClearObjectInput) (*ClearObjectOutput, error) {
	req, out := c.ClearObjectRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
