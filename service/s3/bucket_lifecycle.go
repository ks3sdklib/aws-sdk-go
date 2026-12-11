package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
	"time"
)

type PutBucketLifecycleInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	LifecycleConfiguration *LifecycleConfiguration `locationName:"LifecycleConfiguration" type:"structure"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 指定生命周期规则是否允许前缀重叠。
	AllowSameActionOverlap *bool `location:"header" locationName:"x-amz-allow-same-action-overlap" type:"boolean"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketLifecycleInput `json:"-" xml:"-"`
}

type metadataPutBucketLifecycleInput struct {
	SDKShapeTraits bool `type:"structure" payload:"LifecycleConfiguration"`

	AutoFillMD5 bool
}

type LifecycleConfiguration struct {
	// 生命周期规则列表。
	Rules []*LifecycleRule `locationName:"Rule" type:"list" flattened:"true" required:"true"`
}

type LifecycleRule struct {
	// 规则唯一标识，不能超过 255 个字符。
	ID *string `type:"string"`

	// 规则状态。Enabled 表示规则当前生效，Disabled 表示规则当前未生效。
	Status *string `type:"string" required:"true"`

	// 规则匹配条件，每条 Rule 只能有一个 Filter，且不同 Rule 的前缀不能冲突。
	Filter *LifecycleFilter `type:"structure"`

	// 指定对象过期删除的时间。
	Expiration *LifecycleExpiration `type:"structure"`

	// 指定对象转换为指定存储类型的时间。
	Transitions []*Transition `locationName:"Transition" type:"list" flattened:"true"`

	// 指定未完成分片上传的过期时间。
	AbortIncompleteMultipartUpload *AbortIncompleteMultipartUpload `type:"structure"`
}

// LifecycleFilter 生命周期规则过滤器。
type LifecycleFilter struct {
	// 对象前缀。
	Prefix *string `type:"string"`

	// 逻辑与条件，当存在多个筛选条件时使用。
	And *And `locationName:"And" type:"structure"`

	// 筛选条件，指定规则所适用的对象的大小必须大于某值（不包括等于），单位：字节。
	ObjectSizeGreaterThan *int64 `type:"integer"`

	// 筛选条件，指定规则所适用的对象的大小必须小于某值（不包括等于），单位：字节。
	ObjectSizeLessThan *int64 `type:"integer"`

	// Not 取反规则列表，单个 Filter 下最多一个 Nots 节点。
	Nots *Nots `locationName:"Nots" type:"structure"`
}

// And 逻辑与条件，用于组合多个筛选条件。
type And struct {
	// 对象前缀。
	Prefix *string `type:"string"`

	// 标签列表。
	Tags []*Tag `locationName:"Tag" type:"list" flattened:"true"`
}

// Nots Not 取反规则列表。
type Nots struct {
	// 取反规则列表，单个 Nots 下至少存在 1 个 Not，不同 Not 之间为或的关系。
	NotList []*Not `locationName:"Not" type:"list" flattened:"true"`
}

// Not 取反规则，如果对象满足该条件，则跳过本条规则的匹配。
type Not struct {
	// 本条排除规则所适用的对象前缀。
	Prefix *string `type:"string"`

	// 本条排除规则所适用的对象标签，至多一个。
	Tag *Tag `locationName:"Tag" type:"structure"`
}

type LifecycleExpiration struct {
	// 指定对象过期删除的日期，ISO 8601 格式。
	Date *time.Time `type:"timestamp" timestampFormat:"iso8601"`

	// 规则适用对象的存活天数，必须为非零正整数。
	Days *int64 `type:"integer"`
}

type Transition struct {
	// 指定对象转换存储类型的日期，ISO 8601 格式。
	Date *time.Time `type:"timestamp" timestampFormat:"iso8601"`

	// 对象最后修改或访问后经过多少天规则生效，IsAccessTime 为 true 时基于最后访问时间，
	// 否则基于最后修改时间；与 Date 互斥。
	Days *int64 `type:"integer"`

	// 对象的目标存储类型。
	StorageClass *string `type:"string"`

	// 是否使用最后访问时间匹配规则，true 为最后访问时间，false 为最后修改时间。
	IsAccessTime *bool `type:"boolean"`

	// 对象转为其它存储类型后再次被访问时是否转回标准存储，仅 IsAccessTime 为 true 时有效。
	ReturnToStdWhenVisit *bool `type:"boolean"`
}

type AbortIncompleteMultipartUpload struct {
	// 自分片上传开始后经过的天数，超过该天数仍未完成的分片上传将被删除，取值范围 1-10000。
	DaysAfterInitiation *int64 `type:"integer"`
	// 在此日期之前发起、仍未完成的分片上传将被终止。
	Date *string `type:"string"`
}

type PutBucketLifecycleOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) PutBucketLifecycleRequest(input *PutBucketLifecycleInput) (req *aws.Request, output *PutBucketLifecycleOutput) {
	op := &aws.Operation{
		Name:       "PutBucketLifecycle",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?lifecycle",
	}

	if input == nil {
		input = &PutBucketLifecycleInput{}
	}

	input.AutoFillMD5 = true
	req = c.newRequest(op, input, output)
	output = &PutBucketLifecycleOutput{}
	req.Data = output
	return
}

// PutBucketLifecycle 设置桶的生命周期配置，若已存在配置则覆盖。
func (c *S3) PutBucketLifecycle(input *PutBucketLifecycleInput) (*PutBucketLifecycleOutput, error) {
	req, out := c.PutBucketLifecycleRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutBucketLifecycleWithContext(ctx aws.Context, input *PutBucketLifecycleInput) (*PutBucketLifecycleOutput, error) {
	req, out := c.PutBucketLifecycleRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetBucketLifecycleInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetBucketLifecycleOutput struct {
	Rules []*LifecycleRule `locationName:"Rule" type:"list" flattened:"true"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketLifecycleOutput `json:"-" xml:"-"`
}

type metadataGetBucketLifecycleOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) GetBucketLifecycleRequest(input *GetBucketLifecycleInput) (req *aws.Request, output *GetBucketLifecycleOutput) {
	op := &aws.Operation{
		Name:       "GetBucketLifecycle",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?lifecycle",
	}

	if input == nil {
		input = &GetBucketLifecycleInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetBucketLifecycleOutput{}
	req.Data = output
	return
}

// GetBucketLifecycle 获取桶上设置的生命周期配置信息。
func (c *S3) GetBucketLifecycle(input *GetBucketLifecycleInput) (*GetBucketLifecycleOutput, error) {
	req, out := c.GetBucketLifecycleRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketLifecycleWithContext(ctx aws.Context, input *GetBucketLifecycleInput) (*GetBucketLifecycleOutput, error) {
	req, out := c.GetBucketLifecycleRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type DeleteBucketLifecycleInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type DeleteBucketLifecycleOutput struct {
	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) DeleteBucketLifecycleRequest(input *DeleteBucketLifecycleInput) (req *aws.Request, output *DeleteBucketLifecycleOutput) {
	op := &aws.Operation{
		Name:       "DeleteBucketLifecycle",
		HTTPMethod: "DELETE",
		HTTPPath:   "/{Bucket}?lifecycle",
	}

	if input == nil {
		input = &DeleteBucketLifecycleInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteBucketLifecycleOutput{}
	req.Data = output
	return
}

// DeleteBucketLifecycle 删除桶的生命周期配置。
func (c *S3) DeleteBucketLifecycle(input *DeleteBucketLifecycleInput) (*DeleteBucketLifecycleOutput, error) {
	req, out := c.DeleteBucketLifecycleRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) DeleteBucketLifecycleWithContext(ctx aws.Context, input *DeleteBucketLifecycleInput) (*DeleteBucketLifecycleOutput, error) {
	req, out := c.DeleteBucketLifecycleRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
