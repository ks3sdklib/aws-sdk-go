package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type InitiateBucketWormInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 合规保留策略配置。
	InitiateWormConfiguration *InitiateWormConfiguration `locationName:"InitiateWormConfiguration" type:"structure" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataInitiateBucketWormInput `json:"-" xml:"-"`
}

type metadataInitiateBucketWormInput struct {
	SDKShapeTraits bool `type:"structure" payload:"InitiateWormConfiguration"`
}

// InitiateWormConfiguration 合规保留策略配置。
type InitiateWormConfiguration struct {
	// 指定保留天数，取值范围为[1, 36500]。
	RetentionPeriodInDays *int64 `locationName:"RetentionPeriodInDays" type:"integer" required:"true"`
}

type InitiateBucketWormOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataInitiateBucketWormOutput `json:"-" xml:"-"`
}

type metadataInitiateBucketWormOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) InitiateBucketWormRequest(input *InitiateBucketWormInput) (req *aws.Request, output *InitiateBucketWormOutput) {
	op := &aws.Operation{
		Name:       "InitiateBucketWorm",
		HTTPMethod: "POST",
		HTTPPath:   "/{Bucket}?worm",
	}

	if input == nil {
		input = &InitiateBucketWormInput{}
	}

	req = c.newRequest(op, input, output)
	output = &InitiateBucketWormOutput{}
	req.Data = output
	return
}

// InitiateBucketWorm 新建合规保留策略。
func (c *S3) InitiateBucketWorm(input *InitiateBucketWormInput) (*InitiateBucketWormOutput, error) {
	req, out := c.InitiateBucketWormRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) InitiateBucketWormWithContext(ctx aws.Context, input *InitiateBucketWormInput) (*InitiateBucketWormOutput, error) {
	req, out := c.InitiateBucketWormRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type CompleteBucketWormInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 保留策略 ID。
	WormId *string `location:"querystring" locationName:"wormId" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type CompleteBucketWormOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) CompleteBucketWormRequest(input *CompleteBucketWormInput) (req *aws.Request, output *CompleteBucketWormOutput) {
	op := &aws.Operation{
		Name:       "CompleteBucketWorm",
		HTTPMethod: "POST",
		HTTPPath:   "/{Bucket}?wormId",
	}

	if input == nil {
		input = &CompleteBucketWormInput{}
	}

	req = c.newRequest(op, input, output)
	output = &CompleteBucketWormOutput{}
	req.Data = output
	return
}

// CompleteBucketWorm 锁定合规保留策略。
func (c *S3) CompleteBucketWorm(input *CompleteBucketWormInput) (*CompleteBucketWormOutput, error) {
	req, out := c.CompleteBucketWormRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) CompleteBucketWormWithContext(ctx aws.Context, input *CompleteBucketWormInput) (*CompleteBucketWormOutput, error) {
	req, out := c.CompleteBucketWormRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type ExtendBucketWormInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 保留策略 ID。
	WormId *string `location:"querystring" locationName:"wormId" type:"string" required:"true"`

	// 延长保留策略配置。
	ExtendWormConfiguration *ExtendWormConfiguration `locationName:"ExtendWormConfiguration" type:"structure" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataExtendBucketWormInput `json:"-" xml:"-"`
}

type metadataExtendBucketWormInput struct {
	SDKShapeTraits bool `type:"structure" payload:"ExtendWormConfiguration"`
}

// ExtendWormConfiguration 延长保留策略配置。
type ExtendWormConfiguration struct {
	// 指定保留天数，取值范围为[1, 36500]，延长后的保留天数必须大于当前保留天数。
	RetentionPeriodInDays *int64 `locationName:"RetentionPeriodInDays" type:"integer" required:"true"`
}

type ExtendBucketWormOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataExtendBucketWormOutput `json:"-" xml:"-"`
}

type metadataExtendBucketWormOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) ExtendBucketWormRequest(input *ExtendBucketWormInput) (req *aws.Request, output *ExtendBucketWormOutput) {
	op := &aws.Operation{
		Name:       "ExtendBucketWorm",
		HTTPMethod: "POST",
		HTTPPath:   "/{Bucket}?wormId&wormExtend",
	}

	if input == nil {
		input = &ExtendBucketWormInput{}
	}

	req = c.newRequest(op, input, output)
	output = &ExtendBucketWormOutput{}
	req.Data = output
	return
}

// ExtendBucketWorm 延长已锁定的合规保留策略所对应存储桶中对象的保留天数。
func (c *S3) ExtendBucketWorm(input *ExtendBucketWormInput) (*ExtendBucketWormOutput, error) {
	req, out := c.ExtendBucketWormRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) ExtendBucketWormWithContext(ctx aws.Context, input *ExtendBucketWormInput) (*ExtendBucketWormOutput, error) {
	req, out := c.ExtendBucketWormRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetBucketWormInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetBucketWormOutput struct {
	// 合规保留策略配置信息。
	WormConfiguration *WormConfiguration `locationName:"WormConfiguration" type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketWormOutput `json:"-" xml:"-"`
}

type metadataGetBucketWormOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"WormConfiguration"`
}

// WormConfiguration 合规保留策略配置信息。
type WormConfiguration struct {
	// 保留策略 ID。
	WormId *string `locationName:"WormId" type:"string"`

	// 保留策略状态，可选值为：InProgress（配置中）、Locked（已锁定）、Expired（已失效）。
	State *string `locationName:"State" type:"string"`

	// 保留天数。
	RetentionPeriodInDays *int64 `locationName:"RetentionPeriodInDays" type:"integer"`

	// 保留策略创建时间，格式为 ISO 8601。
	CreationDate *string `locationName:"CreationDate" type:"string"`
}

func (c *S3) GetBucketWormRequest(input *GetBucketWormInput) (req *aws.Request, output *GetBucketWormOutput) {
	op := &aws.Operation{
		Name:       "GetBucketWorm",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?worm",
	}

	if input == nil {
		input = &GetBucketWormInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetBucketWormOutput{}
	req.Data = output
	return
}

// GetBucketWorm 获取合规保留策略信息。
func (c *S3) GetBucketWorm(input *GetBucketWormInput) (*GetBucketWormOutput, error) {
	req, out := c.GetBucketWormRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketWormWithContext(ctx aws.Context, input *GetBucketWormInput) (*GetBucketWormOutput, error) {
	req, out := c.GetBucketWormRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type AbortBucketWormInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type AbortBucketWormOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) AbortBucketWormRequest(input *AbortBucketWormInput) (req *aws.Request, output *AbortBucketWormOutput) {
	op := &aws.Operation{
		Name:       "AbortBucketWorm",
		HTTPMethod: "DELETE",
		HTTPPath:   "/{Bucket}?worm",
	}

	if input == nil {
		input = &AbortBucketWormInput{}
	}

	req = c.newRequest(op, input, output)
	output = &AbortBucketWormOutput{}
	req.Data = output
	return
}

// AbortBucketWorm 删除未锁定的合规保留策略。
func (c *S3) AbortBucketWorm(input *AbortBucketWormInput) (*AbortBucketWormOutput, error) {
	req, out := c.AbortBucketWormRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) AbortBucketWormWithContext(ctx aws.Context, input *AbortBucketWormInput) (*AbortBucketWormOutput, error) {
	req, out := c.AbortBucketWormRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
