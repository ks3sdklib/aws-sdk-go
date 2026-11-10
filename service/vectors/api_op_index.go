package vectors

import "github.com/ks3sdklib/aws-sdk-go/aws"

// CreateIndexInput 创建向量索引的输入参数。VectorBucketName 或 VectorBucketArn 二选一。
type CreateIndexInput struct {
	// 向量桶名称（与 VectorBucketArn 二选一，二者互斥）。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`

	// 向量桶 ARN（与 VectorBucketName 二选一，二者互斥）。
	VectorBucketArn *string `json:"vectorBucketArn,omitempty" type:"string" locationName:"vectorBucketArn"`

	// 索引名称，桶内唯一，3-63 字符，仅小写字母与数字，首字符须为字母。
	IndexName *string `json:"indexName,omitempty" type:"string" locationName:"indexName" required:"true"`

	// 向量数据类型，固定 float32，缺省时由 SDK 自动填充。
	DataType *string `json:"dataType,omitempty" type:"string" locationName:"dataType"`

	// 向量维度，取值范围 1-4096，须与嵌入模型输出维度一致，创建后不可修改。
	Dimension *int64 `json:"dimension,omitempty" type:"integer" locationName:"dimension" required:"true"`

	// 距离度量函数，euclidean（欧氏距离）/ cosine（余弦距离）。
	DistanceMetric *string `json:"distanceMetric,omitempty" type:"string" locationName:"distanceMetric" required:"true"`

	// 元数据配置，可选。
	MetadataConfiguration *MetadataConfiguration `json:"metadataConfiguration,omitempty" type:"structure" locationName:"metadataConfiguration"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// MetadataConfiguration 向量索引的元数据配置。
type MetadataConfiguration struct {
	// 不可用于筛选的元数据键列表，最多 10 个，每个键 1-63 字符。
	NonFilterableMetadataKeys []*string `json:"nonFilterableMetadataKeys,omitempty" type:"list" locationName:"nonFilterableMetadataKeys"`
}

// CreateIndexOutput 创建向量索引的输出参数。
type CreateIndexOutput struct {
	// 创建后返回的索引 ARN，格式 krn:ksc:ks3vectors:<region>:<uid>:bucket/<bucket-name>/index/<index-name>。
	IndexArn *string `json:"indexArn,omitempty" type:"string" locationName:"indexArn"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// CreateIndexRequest 生成创建向量索引操作的请求。
func (c *VectorsClient) CreateIndexRequest(input *CreateIndexInput) (req *aws.Request, output *CreateIndexOutput) {
	op := &aws.Operation{
		Name:       "CreateIndex",
		HTTPMethod: "POST",
		HTTPPath:   "/CreateIndex",
	}

	if input == nil {
		input = &CreateIndexInput{}
	}

	// DataType 未设置时默认填充 float32。
	if input.DataType == nil {
		input.DataType = aws.String("float32")
	}

	req = c.newRequest(op, input, output)
	output = &CreateIndexOutput{}
	req.Data = output
	return
}

// CreateIndex 创建向量索引。
func (c *VectorsClient) CreateIndex(input *CreateIndexInput) (*CreateIndexOutput, error) {
	req, out := c.CreateIndexRequest(input)
	err := req.Send()
	return out, err
}

// CreateIndexWithContext 创建向量索引，支持传入上下文。
func (c *VectorsClient) CreateIndexWithContext(ctx aws.Context, input *CreateIndexInput) (*CreateIndexOutput, error) {
	req, out := c.CreateIndexRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// GetIndexInput 获取向量索引详情的输入参数。IndexArn，或 VectorBucketName+IndexName 二选一。
type GetIndexInput struct {
	// 向量桶名称（与 IndexArn 二选一时必填）。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`

	// 索引名称（与 IndexArn 二选一时必填）。
	IndexName *string `json:"indexName,omitempty" type:"string" locationName:"indexName"`

	// 索引 ARN（与 VectorBucketName + IndexName 二选一，二者互斥）。
	IndexArn *string `json:"indexArn,omitempty" type:"string" locationName:"indexArn"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// VectorIndex 向量索引信息。
type VectorIndex struct {
	// 创建时间，epoch 毫秒时间戳。
	CreationTime *int64 `json:"creationTime,omitempty" type:"long" locationName:"creationTime"`

	// 向量数据类型，当前固定 float32。
	DataType *string `json:"dataType,omitempty" type:"string" locationName:"dataType"`

	// 向量维度，1-4096。
	Dimension *int64 `json:"dimension,omitempty" type:"integer" locationName:"dimension"`

	// 距离度量函数，euclidean（欧氏距离）/ cosine（余弦距离）。
	DistanceMetric *string `json:"distanceMetric,omitempty" type:"string" locationName:"distanceMetric"`

	// 索引 ARN，格式 krn:ksc:ks3vectors:<region>:<uid>:bucket/<bucket-name>/index/<index-name>。
	IndexArn *string `json:"indexArn,omitempty" type:"string" locationName:"indexArn"`

	// 索引名称。
	IndexName *string `json:"indexName,omitempty" type:"string" locationName:"indexName"`

	// 元数据配置，可能缺省。
	MetadataConfiguration *MetadataConfiguration `json:"metadataConfiguration,omitempty" type:"structure" locationName:"metadataConfiguration"`

	// 所属向量桶名称。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`
}

// GetIndexOutput 获取向量索引详情的输出参数。
type GetIndexOutput struct {
	// 索引详情。
	Index *VectorIndex `json:"index,omitempty" type:"structure" locationName:"index"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// GetIndexRequest 生成获取向量索引详情操作的请求。
func (c *VectorsClient) GetIndexRequest(input *GetIndexInput) (req *aws.Request, output *GetIndexOutput) {
	op := &aws.Operation{
		Name:       "GetIndex",
		HTTPMethod: "POST",
		HTTPPath:   "/GetIndex",
	}

	if input == nil {
		input = &GetIndexInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetIndexOutput{
		Index: &VectorIndex{},
	}
	req.Data = output
	return
}

// GetIndex 获取向量索引的详细信息。
func (c *VectorsClient) GetIndex(input *GetIndexInput) (*GetIndexOutput, error) {
	req, out := c.GetIndexRequest(input)
	err := req.Send()
	return out, err
}

// GetIndexWithContext 获取向量索引详情，支持传入上下文。
func (c *VectorsClient) GetIndexWithContext(ctx aws.Context, input *GetIndexInput) (*GetIndexOutput, error) {
	req, out := c.GetIndexRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// ListIndexesInput 列举向量索引的输入参数。VectorBucketName 或 VectorBucketArn 二选一。
type ListIndexesInput struct {
	// 单次返回的最大数量，取值范围 1-500，不设时默认 100。
	MaxResults *int64 `json:"maxResults,omitempty" type:"integer" locationName:"maxResults"`

	// 分页令牌，首次请求不传，后续请求传入上次响应返回的 nextToken。
	NextToken *string `json:"nextToken,omitempty" type:"string" locationName:"nextToken"`

	// 按索引名称前缀过滤。
	Prefix *string `json:"prefix,omitempty" type:"string" locationName:"prefix"`

	// 向量桶名称（与 VectorBucketArn 二选一，二者互斥）。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`

	// 向量桶 ARN（与 VectorBucketName 二选一，二者互斥）。
	VectorBucketArn *string `json:"vectorBucketArn,omitempty" type:"string" locationName:"vectorBucketArn"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// ListIndexesOutput 列举向量索引的输出参数。
type ListIndexesOutput struct {
	// 下一页分页令牌，为空表示已列举完毕。
	NextToken *string `json:"nextToken,omitempty" type:"string" locationName:"nextToken"`

	// 索引列表。
	Indexes []*VectorIndex `json:"indexes,omitempty" type:"list" locationName:"indexes"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// ListIndexesRequest 生成列举向量索引操作的请求。
func (c *VectorsClient) ListIndexesRequest(input *ListIndexesInput) (req *aws.Request, output *ListIndexesOutput) {
	op := &aws.Operation{
		Name:       "ListIndexes",
		HTTPMethod: "POST",
		HTTPPath:   "/ListIndexes",
	}

	if input == nil {
		input = &ListIndexesInput{}
	}

	req = c.newRequest(op, input, output)
	output = &ListIndexesOutput{}
	req.Data = output
	return
}

// ListIndexes 列举向量桶中的所有向量索引。
func (c *VectorsClient) ListIndexes(input *ListIndexesInput) (*ListIndexesOutput, error) {
	req, out := c.ListIndexesRequest(input)
	err := req.Send()
	return out, err
}

// ListIndexesWithContext 列举向量索引，支持传入上下文。
func (c *VectorsClient) ListIndexesWithContext(ctx aws.Context, input *ListIndexesInput) (*ListIndexesOutput, error) {
	req, out := c.ListIndexesRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// DeleteIndexInput 删除向量索引的输入参数。IndexArn，或 VectorBucketName+IndexName 二选一。
type DeleteIndexInput struct {
	// 向量桶名称（与 IndexArn 二选一时必填）。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`

	// 索引名称（与 IndexArn 二选一时必填）。
	IndexName *string `json:"indexName,omitempty" type:"string" locationName:"indexName"`

	// 索引 ARN（与 VectorBucketName + IndexName 二选一，二者互斥）。
	IndexArn *string `json:"indexArn,omitempty" type:"string" locationName:"indexArn"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// DeleteIndexOutput 删除向量索引的输出参数。
type DeleteIndexOutput struct {
	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// DeleteIndexRequest 生成删除向量索引操作的请求。
func (c *VectorsClient) DeleteIndexRequest(input *DeleteIndexInput) (req *aws.Request, output *DeleteIndexOutput) {
	op := &aws.Operation{
		Name:       "DeleteIndex",
		HTTPMethod: "POST",
		HTTPPath:   "/DeleteIndex",
	}

	if input == nil {
		input = &DeleteIndexInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteIndexOutput{}
	req.Data = output
	return
}

// DeleteIndex 删除向量索引。
func (c *VectorsClient) DeleteIndex(input *DeleteIndexInput) (*DeleteIndexOutput, error) {
	req, out := c.DeleteIndexRequest(input)
	err := req.Send()
	return out, err
}

// DeleteIndexWithContext 删除向量索引，支持传入上下文。
func (c *VectorsClient) DeleteIndexWithContext(ctx aws.Context, input *DeleteIndexInput) (*DeleteIndexOutput, error) {
	req, out := c.DeleteIndexRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
