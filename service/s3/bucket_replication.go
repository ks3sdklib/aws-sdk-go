package s3

import "github.com/ks3sdklib/aws-sdk-go/aws"

type PutBucketReplicationInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 跨区域复制规则配置。
	ReplicationConfiguration *ReplicationConfiguration `locationName:"Replication" type:"structure" required:"true" xmlURI:"http://s3.amazonaws.com/doc/2006-03-01/"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketReplicationInput `json:"-" xml:"-"`
}

type metadataPutBucketReplicationInput struct {
	SDKShapeTraits bool `type:"structure" payload:"ReplicationConfiguration"`

	AutoFillMD5 bool
}

type ReplicationConfiguration struct {
	// 对象 Key 前缀列表，仅匹配这些前缀的对象会被复制；每条复制规则最多 10 个前缀，且前缀之间不能重叠。
	Prefix []*string `locationName:"prefix" type:"list" flattened:"true"`

	// 是否启用删除复制，取值 Enabled（启用）、Disabled（禁用，默认）；启用后源桶删除对象时目标桶中该对象的副本也会被删除。
	DeleteMarkerStatus *string `locationName:"DeleteMarkerStatus" type:"string" required:"true"`

	// 复制规则的目标桶。
	TargetBucket *string `locationName:"targetBucket" type:"string" required:"true"`

	// 是否复制历史数据，取值 Enabled（复制历史数据，默认）、Disabled（仅复制规则启用后的新数据）。
	HistoricalObjectReplication *string `locationName:"HistoricalObjectReplication" type:"string"`

	// 目标桶所在的地域。
	Region *string `locationName:"region" type:"string"`
}

type PutBucketReplicationOutput struct {
	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) PutBucketReplicationRequest(input *PutBucketReplicationInput) (req *aws.Request, output *PutBucketReplicationOutput) {
	op := &aws.Operation{
		Name:       "PutBucketReplication",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?crr",
	}

	if input == nil {
		input = &PutBucketReplicationInput{}
	}

	input.AutoFillMD5 = true
	req = c.newRequest(op, input, output)
	output = &PutBucketReplicationOutput{}
	req.Data = output
	return
}

// PutBucketReplication 创建新的复制配置。
func (c *S3) PutBucketReplication(input *PutBucketReplicationInput) (*PutBucketReplicationOutput, error) {
	req, out := c.PutBucketReplicationRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutBucketReplicationWithContext(ctx aws.Context, input *PutBucketReplicationInput) (*PutBucketReplicationOutput, error) {
	req, out := c.PutBucketReplicationRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetBucketReplicationInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetBucketReplicationOutput struct {
	ReplicationConfiguration *ReplicationConfiguration `locationName:"Replication" type:"structure"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketReplicationOutput `json:"-" xml:"-"`
}

type metadataGetBucketReplicationOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"ReplicationConfiguration"`
}

func (c *S3) GetBucketReplicationRequest(input *GetBucketReplicationInput) (req *aws.Request, output *GetBucketReplicationOutput) {
	op := &aws.Operation{
		Name:       "GetBucketReplication",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?crr",
	}

	if input == nil {
		input = &GetBucketReplicationInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetBucketReplicationOutput{}
	req.Data = output
	return
}

// GetBucketReplication 获取桶的复制配置。
func (c *S3) GetBucketReplication(input *GetBucketReplicationInput) (*GetBucketReplicationOutput, error) {
	req, out := c.GetBucketReplicationRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketReplicationWithContext(ctx aws.Context, input *GetBucketReplicationInput) (*GetBucketReplicationOutput, error) {
	req, out := c.GetBucketReplicationRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type DeleteBucketReplicationInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type DeleteBucketReplicationOutput struct {
	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) DeleteBucketReplicationRequest(input *DeleteBucketReplicationInput) (req *aws.Request, output *DeleteBucketReplicationOutput) {
	op := &aws.Operation{
		Name:       "DeleteBucketReplication",
		HTTPMethod: "DELETE",
		HTTPPath:   "/{Bucket}?crr",
	}

	if input == nil {
		input = &DeleteBucketReplicationInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteBucketReplicationOutput{}
	req.Data = output
	return
}

// DeleteBucketReplication 删除桶的复制配置。
func (c *S3) DeleteBucketReplication(input *DeleteBucketReplicationInput) (*DeleteBucketReplicationOutput, error) {
	req, out := c.DeleteBucketReplicationRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) DeleteBucketReplicationWithContext(ctx aws.Context, input *DeleteBucketReplicationInput) (*DeleteBucketReplicationOutput, error) {
	req, out := c.DeleteBucketReplicationRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
