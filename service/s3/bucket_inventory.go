package s3

import "github.com/ks3sdklib/aws-sdk-go/aws"

type PutBucketInventoryInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 清单规则名称，在单个桶内唯一。
	Id *string `location:"querystring" locationName:"id" type:"string" required:"true"`

	// 清单配置。
	InventoryConfiguration *InventoryConfiguration `locationName:"InventoryConfiguration" type:"structure" required:"true"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketInventoryInput `json:"-" xml:"-"`
}

type metadataPutBucketInventoryInput struct {
	SDKShapeTraits bool `type:"structure" payload:"InventoryConfiguration"`

	AutoFillMD5 bool
}

type InventoryConfiguration struct {
	// 用户指定的清单名称，在单个桶内唯一。
	Id *string `locationName:"Id" type:"string" required:"true"`

	// 是否启用清单功能。
	IsEnabled *bool `locationName:"IsEnabled" type:"boolean" required:"true"`

	// 清单过滤条件，可配置对象 Key 前缀与最后修改时间范围。
	Filter *InventoryFilter `locationName:"Filter" type:"structure"`

	// 清单结果的存放目标。
	Destination *Destination `locationName:"Destination" type:"structure" required:"true"`

	// 清单导出周期。
	Schedule *Schedule `locationName:"Schedule" type:"structure" required:"true"`

	// 设置清单结果中包含的配置项。
	OptionalFields *OptionalFields `locationName:"OptionalFields" type:"structure" required:"true"`
}

type InventoryFilter struct {
	// 清单扫描的对象 Key 前缀。
	Prefix *string `locationName:"Prefix" type:"string" required:"true"`

	// 按文件最后修改时间过滤的起始时间戳，单位：秒。
	LastModifyBeginTimeStamp *string `locationName:"LastModifyBeginTimeStamp" type:"string"`

	// 按文件最后修改时间过滤的结束时间戳，单位：秒。
	LastModifyEndTimeStamp *string `locationName:"LastModifyEndTimeStamp" type:"string"`
}

type Destination struct {
	// 导出清单结果后存放的目标桶信息。
	KS3BucketDestination *KS3BucketDestination `locationName:"KS3BucketDestination" type:"structure" required:"true"`
}

type KS3BucketDestination struct {
	// 导出清单文件的格式，取值 CSV/ORC/Parquet。
	Format *string `locationName:"Format" type:"string" required:"true"`

	// 目标桶所有者的账户 ID。
	AccountId *string `locationName:"AccountId" type:"string"`

	// 用于存放导出清单文件的桶。
	Bucket *string `locationName:"Bucket" type:"string" required:"true"`

	// 清单文件的存储路径前缀。
	Prefix *string `locationName:"Prefix" type:"string"`
}

type Schedule struct {
	// 清单文件的导出周期。
	Frequency *string `locationName:"Frequency" type:"string" required:"true"`
}

type OptionalFields struct {
	// 清单结果中包含的配置项，取值 Size（对象大小）、LastModifiedDate（最后修改时间）、LastAccessDate（最后访问时间）、ETag（对象 ETag）、
	// StorageClass（存储类型）、IsMultipartUploaded（是否分片上传）、EncryptionStatus（是否加密）。
	Field []*string `locationName:"Field" type:"list" flattened:"true"`
}

type PutBucketInventoryOutput struct {
	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) PutBucketInventoryRequest(input *PutBucketInventoryInput) (req *aws.Request, output *PutBucketInventoryOutput) {
	op := &aws.Operation{
		Name:       "PutBucketInventory",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?inventory",
	}

	if input == nil {
		input = &PutBucketInventoryInput{}
	}

	input.AutoFillMD5 = true
	req = c.newRequest(op, input, output)
	output = &PutBucketInventoryOutput{}
	req.Data = output
	return
}

// PutBucketInventory 创建新的清单配置。
func (c *S3) PutBucketInventory(input *PutBucketInventoryInput) (*PutBucketInventoryOutput, error) {
	req, out := c.PutBucketInventoryRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutBucketInventoryWithContext(ctx aws.Context, input *PutBucketInventoryInput) (*PutBucketInventoryOutput, error) {
	req, out := c.PutBucketInventoryRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetBucketInventoryInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 清单规则名称，在单个桶内唯一。
	Id *string `location:"querystring" locationName:"id" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetBucketInventoryOutput struct {
	InventoryConfiguration *InventoryConfiguration `locationName:"Inventory" type:"structure"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketInventoryOutput `json:"-" xml:"-"`
}

type metadataGetBucketInventoryOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"InventoryConfiguration"`
}

func (c *S3) GetBucketInventoryRequest(input *GetBucketInventoryInput) (req *aws.Request, output *GetBucketInventoryOutput) {
	op := &aws.Operation{
		Name:       "GetBucketInventory",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?inventory",
	}

	if input == nil {
		input = &GetBucketInventoryInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetBucketInventoryOutput{}
	req.Data = output
	return
}

// GetBucketInventory 获取桶的清单配置。
func (c *S3) GetBucketInventory(input *GetBucketInventoryInput) (*GetBucketInventoryOutput, error) {
	req, out := c.GetBucketInventoryRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketInventoryWithContext(ctx aws.Context, input *GetBucketInventoryInput) (*GetBucketInventoryOutput, error) {
	req, out := c.GetBucketInventoryRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type ListBucketInventoryInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 分页符，取上次响应返回的 NextContinuationToken 以继续列举。
	ContinuationToken *string `location:"querystring" locationName:"continuation-token" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type ListInventoryConfigurationsResult struct {
	InventoryConfigurations []*InventoryConfiguration `locationName:"InventoryConfiguration" type:"list" flattened:"true"`

	IsTruncated *bool `locationName:"IsTruncated" type:"boolean"`

	NextContinuationToken *string `locationName:"NextContinuationToken" type:"string"`
}

type ListBucketInventoryOutput struct {
	InventoryConfigurationsResult *ListInventoryConfigurationsResult `locationName:"InventoryConfigurationsResult" type:"structure"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataListBucketInventoryOutput `json:"-" xml:"-"`
}

type metadataListBucketInventoryOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"InventoryConfigurationsResult"`
}

func (c *S3) ListBucketInventoryRequest(input *ListBucketInventoryInput) (req *aws.Request, output *ListBucketInventoryOutput) {
	op := &aws.Operation{
		Name:       "ListBucketInventory",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?inventory",
	}

	if input == nil {
		input = &ListBucketInventoryInput{}
	}

	req = c.newRequest(op, input, output)
	output = &ListBucketInventoryOutput{}
	req.Data = output
	return
}

// ListBucketInventory 列出桶的清单配置。
func (c *S3) ListBucketInventory(input *ListBucketInventoryInput) (*ListBucketInventoryOutput, error) {
	req, out := c.ListBucketInventoryRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) ListBucketInventoryWithContext(ctx aws.Context, input *ListBucketInventoryInput) (*ListBucketInventoryOutput, error) {
	req, out := c.ListBucketInventoryRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type DeleteBucketInventoryInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 清单规则名称，在单个桶内唯一。
	Id *string `location:"querystring" locationName:"id" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type DeleteBucketInventoryOutput struct {
	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) DeleteBucketInventoryRequest(input *DeleteBucketInventoryInput) (req *aws.Request, output *DeleteBucketInventoryOutput) {
	op := &aws.Operation{
		Name:       "DeleteBucketInventory",
		HTTPMethod: "DELETE",
		HTTPPath:   "/{Bucket}?inventory",
	}

	if input == nil {
		input = &DeleteBucketInventoryInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteBucketInventoryOutput{}
	req.Data = output
	return
}

// DeleteBucketInventory 删除桶的清单配置。
func (c *S3) DeleteBucketInventory(input *DeleteBucketInventoryInput) (*DeleteBucketInventoryOutput, error) {
	req, out := c.DeleteBucketInventoryRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) DeleteBucketInventoryWithContext(ctx aws.Context, input *DeleteBucketInventoryInput) (*DeleteBucketInventoryOutput, error) {
	req, out := c.DeleteBucketInventoryRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
