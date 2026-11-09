package vectors

import "github.com/ks3sdklib/aws-sdk-go/aws"

// PutVectorsInput 向索引写入向量数据的输入参数。IndexArn，或 VectorBucketName+IndexName 二选一。
type PutVectorsInput struct {
	// 向量桶名称（与 IndexArn 二选一时必填）。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`

	// 索引名称（与 IndexArn 二选一时必填）。
	IndexName *string `json:"indexName,omitempty" type:"string" locationName:"indexName"`

	// 索引 ARN（与 VectorBucketName + IndexName 二选一，二者互斥）。
	IndexArn *string `json:"indexArn,omitempty" type:"string" locationName:"indexArn"`

	// 写入的向量列表，单批最多 500 条。
	Vectors []*InputVector `json:"vectors,omitempty" type:"list" locationName:"vectors" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// InputVector 写入向量数据的单条向量。
type InputVector struct {
	// 向量主键，索引内唯一，1-1024 字符（UTF-8），同 key 写入覆盖原值。
	Key *string `json:"key,omitempty" type:"string" locationName:"key" required:"true"`

	// 向量数据，维度与数据类型须与索引匹配。
	Data *VectorData `json:"data,omitempty" type:"structure" locationName:"data" required:"true"`

	// 向量关联的元数据，可选，支持整数/浮点/字符串/布尔/数组/对象，总大小上限 2KB。
	Metadata map[string]interface{} `json:"metadata,omitempty" type:"map" locationName:"metadata"`
}

// VectorData 向量数据。
type VectorData struct {
	// 向量分量数组，维度须与索引 Dimension 一致（1-4096），单向量总大小 1KB-500KB。
	Float32 []float32 `json:"float32,omitempty" type:"list" locationName:"float32"`
}

// PutVectorsOutput 写入向量数据的输出参数。
type PutVectorsOutput struct {
	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// PutVectorsRequest 生成写入向量数据操作的请求。
func (c *VectorsClient) PutVectorsRequest(input *PutVectorsInput) (req *aws.Request, output *PutVectorsOutput) {
	op := &aws.Operation{
		Name:       "PutVectors",
		HTTPMethod: "POST",
		HTTPPath:   "/PutVectors",
	}

	if input == nil {
		input = &PutVectorsInput{}
	}

	req = c.newRequest(op, input, output)
	output = &PutVectorsOutput{}
	req.Data = output
	return
}

// PutVectors 向索引中写入向量数据。
func (c *VectorsClient) PutVectors(input *PutVectorsInput) (*PutVectorsOutput, error) {
	req, out := c.PutVectorsRequest(input)
	err := req.Send()
	return out, err
}

// PutVectorsWithContext 写入向量数据，支持传入上下文。
func (c *VectorsClient) PutVectorsWithContext(ctx aws.Context, input *PutVectorsInput) (*PutVectorsOutput, error) {
	req, out := c.PutVectorsRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// GetVectorsInput 根据 key 获取向量数据的输入参数。IndexArn，或 VectorBucketName+IndexName 二选一。
type GetVectorsInput struct {
	// 向量桶名称（与 IndexArn 二选一时必填）。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`

	// 索引名称（与 IndexArn 二选一时必填）。
	IndexName *string `json:"indexName,omitempty" type:"string" locationName:"indexName"`

	// 索引 ARN（与 VectorBucketName + IndexName 二选一，二者互斥）。
	IndexArn *string `json:"indexArn,omitempty" type:"string" locationName:"indexArn"`

	// 目标向量主键列表，单次最多 100 条。
	Keys []*string `json:"keys,omitempty" type:"list" locationName:"keys" required:"true"`

	// 是否返回向量数据，默认 false。
	ReturnData *bool `json:"returnData,omitempty" type:"boolean" locationName:"returnData"`

	// 是否返回向量元数据，默认 false。
	ReturnMetadata *bool `json:"returnMetadata,omitempty" type:"boolean" locationName:"returnMetadata"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// OutputVector 读取出的单条向量。
type OutputVector struct {
	// 向量主键。
	Key *string `json:"key,omitempty" type:"string" locationName:"key" required:"true"`

	// 向量数据，仅在请求 returnData=true 时返回。
	Data *VectorData `json:"data,omitempty" type:"structure" locationName:"data"`

	// 向量元数据，仅在请求 returnMetadata=true 时返回。
	Metadata map[string]interface{} `json:"metadata,omitempty" type:"map" locationName:"metadata"`
}

// GetVectorsOutput 根据 key 获取向量数据的输出参数。
type GetVectorsOutput struct {
	// 获取到的向量列表，响应不含 distance。
	Vectors []*OutputVector `json:"vectors,omitempty" type:"list" locationName:"vectors"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// GetVectorsRequest 生成获取向量数据操作的请求。
func (c *VectorsClient) GetVectorsRequest(input *GetVectorsInput) (req *aws.Request, output *GetVectorsOutput) {
	op := &aws.Operation{
		Name:       "GetVectors",
		HTTPMethod: "POST",
		HTTPPath:   "/GetVectors",
	}

	if input == nil {
		input = &GetVectorsInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetVectorsOutput{}
	req.Data = output
	return
}

// GetVectors 根据 key 获取一条或多条向量数据。
func (c *VectorsClient) GetVectors(input *GetVectorsInput) (*GetVectorsOutput, error) {
	req, out := c.GetVectorsRequest(input)
	err := req.Send()
	return out, err
}

// GetVectorsWithContext 获取向量数据，支持传入上下文。
func (c *VectorsClient) GetVectorsWithContext(ctx aws.Context, input *GetVectorsInput) (*GetVectorsOutput, error) {
	req, out := c.GetVectorsRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// ListVectorsInput 列举向量数据的输入参数。IndexArn，或 VectorBucketName+IndexName 二选一。
type ListVectorsInput struct {
	// 向量桶名称（与 IndexArn 二选一时必填）。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`

	// 索引名称（与 IndexArn 二选一时必填）。
	IndexName *string `json:"indexName,omitempty" type:"string" locationName:"indexName"`

	// 索引 ARN（与 VectorBucketName + IndexName 二选一，二者互斥）。
	IndexArn *string `json:"indexArn,omitempty" type:"string" locationName:"indexArn"`

	// 单次返回的最大数量，取值范围 1-1000，默认 500；累计超过 1MB 时提前截断。
	MaxResults *int64 `json:"maxResults,omitempty" type:"integer" locationName:"maxResults"`

	// 分页令牌，首次请求不传，后续请求传入上次响应返回的 nextToken。
	NextToken *string `json:"nextToken,omitempty" type:"string" locationName:"nextToken"`

	// 是否返回向量数据，默认 false。
	ReturnData *bool `json:"returnData,omitempty" type:"boolean" locationName:"returnData"`

	// 是否返回向量元数据，默认 false。
	ReturnMetadata *bool `json:"returnMetadata,omitempty" type:"boolean" locationName:"returnMetadata"`

	// 并行列举的段数，取值范围 1-16，需与 SegmentIndex 同时指定。
	SegmentCount *int64 `json:"segmentCount,omitempty" type:"integer" locationName:"segmentCount"`

	// 当前列举的段索引，取值范围 1 到 SegmentCount（闭区间），需与 SegmentCount 同时指定。
	SegmentIndex *int64 `json:"segmentIndex,omitempty" type:"integer" locationName:"segmentIndex"`

	// 元数据过滤器，任意 JSON 值，操作符需带 $ 前缀（如 $eq/$gt/$lt），嵌套 ≤8 层、累计 ≤64KB、项数 ≤1024。
	Filter map[string]interface{} `json:"filter,omitempty" type:"map" locationName:"filter"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// ListVectorsOutput 列举向量数据的输出参数。
type ListVectorsOutput struct {
	// 下一页分页令牌，为空表示已列举完毕。
	NextToken *string `json:"nextToken,omitempty" type:"string" locationName:"nextToken"`

	// 列举出的向量列表，响应不含 distance。
	Vectors []*OutputVector `json:"vectors,omitempty" type:"list" locationName:"vectors"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// ListVectorsRequest 生成列举向量数据操作的请求。
func (c *VectorsClient) ListVectorsRequest(input *ListVectorsInput) (req *aws.Request, output *ListVectorsOutput) {
	op := &aws.Operation{
		Name:       "ListVectors",
		HTTPMethod: "POST",
		HTTPPath:   "/ListVectors",
	}

	if input == nil {
		input = &ListVectorsInput{}
	}

	req = c.newRequest(op, input, output)
	output = &ListVectorsOutput{}
	req.Data = output
	return
}

// ListVectors 列举向量索引中的所有向量数据。
func (c *VectorsClient) ListVectors(input *ListVectorsInput) (*ListVectorsOutput, error) {
	req, out := c.ListVectorsRequest(input)
	err := req.Send()
	return out, err
}

// ListVectorsWithContext 列举向量数据，支持传入上下文。
func (c *VectorsClient) ListVectorsWithContext(ctx aws.Context, input *ListVectorsInput) (*ListVectorsOutput, error) {
	req, out := c.ListVectorsRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// DeleteVectorsInput 删除向量数据的输入参数。IndexArn，或 VectorBucketName+IndexName 二选一。
type DeleteVectorsInput struct {
	// 向量桶名称（与 IndexArn 二选一时必填）。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`

	// 索引名称（与 IndexArn 二选一时必填）。
	IndexName *string `json:"indexName,omitempty" type:"string" locationName:"indexName"`

	// 索引 ARN（与 VectorBucketName + IndexName 二选一，二者互斥）。
	IndexArn *string `json:"indexArn,omitempty" type:"string" locationName:"indexArn"`

	// 要删除的向量主键列表，不能为空。
	Keys []*string `json:"keys,omitempty" type:"list" locationName:"keys" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// DeleteVectorsOutput 删除向量数据的输出参数。
type DeleteVectorsOutput struct {
	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// DeleteVectorsRequest 生成删除向量数据操作的请求。
func (c *VectorsClient) DeleteVectorsRequest(input *DeleteVectorsInput) (req *aws.Request, output *DeleteVectorsOutput) {
	op := &aws.Operation{
		Name:       "DeleteVectors",
		HTTPMethod: "POST",
		HTTPPath:   "/DeleteVectors",
	}

	if input == nil {
		input = &DeleteVectorsInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteVectorsOutput{}
	req.Data = output
	return
}

// DeleteVectors 删除向量索引中的指定向量数据。
func (c *VectorsClient) DeleteVectors(input *DeleteVectorsInput) (*DeleteVectorsOutput, error) {
	req, out := c.DeleteVectorsRequest(input)
	err := req.Send()
	return out, err
}

// DeleteVectorsWithContext 删除向量数据，支持传入上下文。
func (c *VectorsClient) DeleteVectorsWithContext(ctx aws.Context, input *DeleteVectorsInput) (*DeleteVectorsOutput, error) {
	req, out := c.DeleteVectorsRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// QueryVectorsInput 向量相似性检索的输入参数。IndexArn，或 VectorBucketName+IndexName 二选一。
type QueryVectorsInput struct {
	// 向量桶名称（与 IndexArn 二选一时必填）。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`

	// 索引名称（与 IndexArn 二选一时必填）。
	IndexName *string `json:"indexName,omitempty" type:"string" locationName:"indexName"`

	// 索引 ARN（与 VectorBucketName + IndexName 二选一，二者互斥）。
	IndexArn *string `json:"indexArn,omitempty" type:"string" locationName:"indexArn"`

	// 查询向量，维度与数据类型须与索引匹配。
	QueryVector *VectorData `json:"queryVector,omitempty" type:"structure" locationName:"queryVector" required:"true"`

	// 返回的最近邻结果数，取值范围 1-100。
	TopK *int64 `json:"topK,omitempty" type:"integer" locationName:"topK" required:"true"`

	// 元数据预过滤器，任意 JSON 值，操作符需带 $ 前缀（如 $eq/$gt/$lt），嵌套 ≤8 层、累计 ≤64KB、项数 ≤1024。
	Filter map[string]interface{} `json:"filter,omitempty" type:"map" locationName:"filter"`

	// 是否返回向量数据，默认 false。
	ReturnData *bool `json:"returnData,omitempty" type:"boolean" locationName:"returnData"`

	// 是否返回向量元数据，默认 false。
	ReturnMetadata *bool `json:"returnMetadata,omitempty" type:"boolean" locationName:"returnMetadata"`

	// 是否返回相似度距离，默认 false。
	ReturnDistance *bool `json:"returnDistance,omitempty" type:"boolean" locationName:"returnDistance"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// QueryOutputVector 相似性检索结果中的单条向量。
type QueryOutputVector struct {
	// 向量主键。
	Key *string `json:"key,omitempty" type:"string" locationName:"key" required:"true"`

	// 向量数据，仅在请求 returnData=true 时返回。
	Data *VectorData `json:"data,omitempty" type:"structure" locationName:"data"`

	// 向量元数据，仅在请求 returnMetadata=true 时返回。
	Metadata map[string]interface{} `json:"metadata,omitempty" type:"map" locationName:"metadata"`

	// 结果向量与查询向量的相似度距离，仅在请求 returnDistance=true 时返回。
	Distance *float64 `json:"distance,omitempty" type:"double" locationName:"distance"`
}

// QueryVectorsOutput 向量相似性检索的输出参数。
type QueryVectorsOutput struct {
	// 检索到的向量列表，按相似度排序。
	Vectors []*QueryOutputVector `json:"vectors,omitempty" type:"list" locationName:"vectors"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// QueryVectorsRequest 生成向量相似性检索操作的请求。
func (c *VectorsClient) QueryVectorsRequest(input *QueryVectorsInput) (req *aws.Request, output *QueryVectorsOutput) {
	op := &aws.Operation{
		Name:       "QueryVectors",
		HTTPMethod: "POST",
		HTTPPath:   "/QueryVectors",
	}

	if input == nil {
		input = &QueryVectorsInput{}
	}

	req = c.newRequest(op, input, output)
	output = &QueryVectorsOutput{}
	req.Data = output
	return
}

// QueryVectors 进行向量相似性检索。
func (c *VectorsClient) QueryVectors(input *QueryVectorsInput) (*QueryVectorsOutput, error) {
	req, out := c.QueryVectorsRequest(input)
	err := req.Send()
	return out, err
}

// QueryVectorsWithContext 向量相似性检索，支持传入上下文。
func (c *VectorsClient) QueryVectorsWithContext(ctx aws.Context, input *QueryVectorsInput) (*QueryVectorsOutput, error) {
	req, out := c.QueryVectorsRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
