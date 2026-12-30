package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type PutBucketMirrorInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	BucketMirror *BucketMirror `locationName:"BucketMirror" json:"-" type:"structure"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketMirrorInput `json:"-" xml:"-"`
}

type metadataPutBucketMirrorInput struct {
	SDKShapeTraits bool `type:"structure" payload:"BucketMirror"`
}

type BucketMirror struct {
	Version          *string            `json:"version" type:"string" locationName:"version"`
	UseDefaultRobots *bool              `json:"use_default_robots" locationName:"use_default_robots"`
	AsyncMirrorRule  *AsyncMirrorRule   `json:"async_mirror_rule,omitempty" type:"structure" locationName:"async_mirror_rule"`
	SyncMirrorRules  []*SyncMirrorRules `json:"sync_mirror_rules,omitempty" type:"list" locationName:"sync_mirror_rules"`
	CreatedTime      *string            `json:"created_time,omitempty" type:"string" locationName:"created_time"`
	LastModifiedTime *string            `json:"last_modified_time,omitempty" type:"string" locationName:"last_modified_time"`
}

type SavingSetting struct {
	// 回源文件上传到 KS3 后的 ACL，取值 public-read、private。
	ACL *string `json:"acl,omitempty"  required:"true" locationName:"acl"`
}

type AsyncMirrorRule struct {
	// 回源地址列表，最多 10 个，必须以 http:// 或 https:// 开头，域名最长 256 字符，路径最长 1024 字符。
	MirrorUrls []*string `json:"mirror_urls,omitempty" required:"true" locationName:"mirror_urls"`
	// 回源文件上传到 KS3 的配置。
	SavingSetting *SavingSetting `json:"saving_setting,omitempty" required:"true" locationName:"saving_setting"`
	MirrorType    *string        `json:"mirror_type,omitempty" locationName:"mirror_type"`
}

type MatchCondition struct {
	HTTPCodes   []*string `json:"http_codes" locationName:"http_codes"`
	KeyPrefixes []*string `json:"key_prefixes" locationName:"key_prefixes"`
}

type SetHeaders struct {
	// 自定义请求头的名称。
	Key *string `json:"key,omitempty" locationName:"key"`

	// 自定义请求头的值。
	Value *string `json:"value,omitempty" locationName:"value"`
}

type RemoveHeaders struct {
	// 需要移除的请求头名称。
	Key *string `json:"key,omitempty" locationName:"key"`
}

type PassHeaders struct {
	// 需要透传的客户端请求头名称。
	Key *string `json:"key,omitempty" locationName:"key"`
}

type HeaderSetting struct {
	SetHeaders    []*SetHeaders    `json:"set_headers,omitempty" locationName:"set_headers"`
	RemoveHeaders []*RemoveHeaders `json:"remove_headers,omitempty" locationName:"remove_headers"`
	PassAll       *bool            `json:"pass_all,omitempty" locationName:"pass_all"`
	PassHeaders   []*PassHeaders   `json:"pass_headers,omitempty" locationName:"pass_headers"`
}

type MirrorRequestSetting struct {
	PassQueryString *bool          `json:"pass_query_string,omitempty" locationName:"pass_query_string"`
	Follow3Xx       *bool          `json:"follow3xx,omitempty" locationName:"follow3xx"`
	HeaderSetting   *HeaderSetting `json:"header_setting,omitempty" locationName:"header_setting"`
}

type SyncMirrorRules struct {
	MatchCondition       MatchCondition        `json:"match_condition" locationName:"match_condition"`
	MirrorURL            *string               `json:"mirror_url,omitempty" locationName:"mirror_url"`
	MirrorRequestSetting *MirrorRequestSetting `json:"mirror_request_setting,omitempty" locationName:"mirror_request_setting"`
	SavingSetting        *SavingSetting        `json:"saving_setting,omitempty" locationName:"saving_setting"`
	MirrorType           *string               `json:"mirror_type,omitempty" locationName:"mirror_type"`
}

type PutBucketMirrorOutput struct {
	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`
}

type GetBucketMirrorInput struct {
	// 存储桶名称。
	Bucket      *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetBucketMirrorOutput struct {
	BucketMirror *BucketMirror `locationName:"BucketMirror" type:"structure"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketMirrorOutput `json:"-" xml:"-"`
}

type metadataGetBucketMirrorOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"BucketMirror"`
}

type DeleteBucketMirrorInput struct {
	// 存储桶名称。
	Bucket      *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type DeleteBucketMirrorOutput struct {
	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) PutBucketMirrorRequest(input *PutBucketMirrorInput) (req *aws.Request, output *PutBucketMirrorOutput) {
	op := &aws.Operation{
		Name:       "PutBucketMirror",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?mirror",
	}

	if input == nil {
		input = &PutBucketMirrorInput{}
	}

	req = c.newRequest(op, input, output)
	req.ContentType = "application/json"
	output = &PutBucketMirrorOutput{}
	req.Data = output
	return
}

func (c *S3) PutBucketMirror(input *PutBucketMirrorInput) (*PutBucketMirrorOutput, error) {
	req, out := c.PutBucketMirrorRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutBucketMirrorWithContext(ctx aws.Context, input *PutBucketMirrorInput) (*PutBucketMirrorOutput, error) {
	req, out := c.PutBucketMirrorRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketMirrorRequest(input *GetBucketMirrorInput) (req *aws.Request, output *GetBucketMirrorOutput) {
	op := &aws.Operation{
		Name:       "GetBucketMirror",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?mirror",
	}

	if input == nil {
		input = &GetBucketMirrorInput{}
	}

	req = c.newRequest(op, input, output)
	req.ContentType = "application/json"
	output = &GetBucketMirrorOutput{
		BucketMirror: &BucketMirror{},
	}
	req.Data = output
	return
}

func (c *S3) GetBucketMirror(input *GetBucketMirrorInput) (*GetBucketMirrorOutput, error) {
	req, out := c.GetBucketMirrorRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketMirrorWithContext(ctx aws.Context, input *GetBucketMirrorInput) (*GetBucketMirrorOutput, error) {
	req, out := c.GetBucketMirrorRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

func (c *S3) DeleteBucketMirrorRequest(input *DeleteBucketMirrorInput) (req *aws.Request, output *DeleteBucketMirrorOutput) {
	op := &aws.Operation{
		Name:       "DeleteBucketMirror",
		HTTPMethod: "DELETE",
		HTTPPath:   "/{Bucket}?mirror",
	}

	if input == nil {
		input = &DeleteBucketMirrorInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteBucketMirrorOutput{}
	req.Data = output
	return
}

func (c *S3) DeleteBucketMirror(input *DeleteBucketMirrorInput) (*DeleteBucketMirrorOutput, error) {
	req, out := c.DeleteBucketMirrorRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) DeleteBucketMirrorWithContext(ctx aws.Context, input *DeleteBucketMirrorInput) (*DeleteBucketMirrorOutput, error) {
	req, out := c.DeleteBucketMirrorRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
