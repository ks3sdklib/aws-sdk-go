package vectors

import "github.com/ks3sdklib/aws-sdk-go/aws"

// CreateVectorBucketInput 创建向量存储桶的输入参数。
type CreateVectorBucketInput struct {
	// 向量存储桶名称，3-63 字符，仅小写字母/数字/连字符，字母数字开头结尾。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// CreateVectorBucketOutput 创建向量存储桶的输出参数。
type CreateVectorBucketOutput struct {
	// 创建后返回的向量桶 ARN。
	VectorBucketArn *string `json:"vectorBucketArn,omitempty" type:"string" locationName:"vectorBucketArn"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// CreateVectorBucketRequest 生成创建向量存储桶操作的请求。
func (c *VectorsClient) CreateVectorBucketRequest(input *CreateVectorBucketInput) (req *aws.Request, output *CreateVectorBucketOutput) {
	op := &aws.Operation{
		Name:       "CreateVectorBucket",
		HTTPMethod: "POST",
		HTTPPath:   "/CreateVectorBucket",
	}

	if input == nil {
		input = &CreateVectorBucketInput{}
	}

	req = c.newRequest(op, input, output)
	output = &CreateVectorBucketOutput{}
	req.Data = output
	return
}

// CreateVectorBucket 创建向量存储桶。
func (c *VectorsClient) CreateVectorBucket(input *CreateVectorBucketInput) (*CreateVectorBucketOutput, error) {
	req, out := c.CreateVectorBucketRequest(input)
	err := req.Send()
	return out, err
}

// CreateVectorBucketWithContext 创建向量存储桶，支持传入上下文。
func (c *VectorsClient) CreateVectorBucketWithContext(ctx aws.Context, input *CreateVectorBucketInput) (*CreateVectorBucketOutput, error) {
	req, out := c.CreateVectorBucketRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// GetVectorBucketInput 获取向量存储桶详情的输入参数。VectorBucketName 或 VectorBucketArn 二选一。
type GetVectorBucketInput struct {
	// 向量存储桶名称（与 VectorBucketArn 二选一）。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`

	// 向量存储桶的 ARN 标识（与 VectorBucketName 二选一）。
	VectorBucketArn *string `json:"vectorBucketArn,omitempty" type:"string" locationName:"vectorBucketArn"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// VectorBucket 向量存储桶信息。
type VectorBucket struct {
	// 创建时间（Unix 毫秒时间戳）。
	CreationTime *int64 `json:"creationTime,omitempty" type:"long" locationName:"creationTime"`

	// 向量存储桶所在区域。
	Location *string `json:"location,omitempty" type:"string" locationName:"location"`

	// 向量存储桶的 ARN 标识。
	VectorBucketArn *string `json:"vectorBucketArn,omitempty" type:"string" locationName:"vectorBucketArn"`

	// 向量存储桶名称。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`
}

// GetVectorBucketOutput 获取向量存储桶详情的输出参数。
type GetVectorBucketOutput struct {
	// 向量存储桶详细信息。
	VectorBucket *VectorBucket `json:"vectorBucket,omitempty" type:"structure" locationName:"vectorBucket"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// GetVectorBucketRequest 生成获取向量存储桶详情操作的请求。
func (c *VectorsClient) GetVectorBucketRequest(input *GetVectorBucketInput) (req *aws.Request, output *GetVectorBucketOutput) {
	op := &aws.Operation{
		Name:       "GetVectorBucket",
		HTTPMethod: "POST",
		HTTPPath:   "/GetVectorBucket",
	}

	if input == nil {
		input = &GetVectorBucketInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetVectorBucketOutput{
		VectorBucket: &VectorBucket{},
	}
	req.Data = output
	return
}

// GetVectorBucket 获取向量存储桶的详细信息。
func (c *VectorsClient) GetVectorBucket(input *GetVectorBucketInput) (*GetVectorBucketOutput, error) {
	req, out := c.GetVectorBucketRequest(input)
	err := req.Send()
	return out, err
}

// GetVectorBucketWithContext 获取向量存储桶详情，支持传入上下文。
func (c *VectorsClient) GetVectorBucketWithContext(ctx aws.Context, input *GetVectorBucketInput) (*GetVectorBucketOutput, error) {
	req, out := c.GetVectorBucketRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// DeleteVectorBucketInput 删除向量存储桶的输入参数。VectorBucketName 或 VectorBucketArn 二选一。
type DeleteVectorBucketInput struct {
	// 向量存储桶名称（与 VectorBucketArn 二选一）。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`

	// 向量存储桶的 ARN 标识（与 VectorBucketName 二选一）。
	VectorBucketArn *string `json:"vectorBucketArn,omitempty" type:"string" locationName:"vectorBucketArn"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// DeleteVectorBucketOutput 删除向量存储桶的输出参数。
type DeleteVectorBucketOutput struct {
	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// DeleteVectorBucketRequest 生成删除向量存储桶操作的请求。
func (c *VectorsClient) DeleteVectorBucketRequest(input *DeleteVectorBucketInput) (req *aws.Request, output *DeleteVectorBucketOutput) {
	op := &aws.Operation{
		Name:       "DeleteVectorBucket",
		HTTPMethod: "POST",
		HTTPPath:   "/DeleteVectorBucket",
	}

	if input == nil {
		input = &DeleteVectorBucketInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteVectorBucketOutput{}
	req.Data = output
	return
}

// DeleteVectorBucket 删除向量存储桶。
func (c *VectorsClient) DeleteVectorBucket(input *DeleteVectorBucketInput) (*DeleteVectorBucketOutput, error) {
	req, out := c.DeleteVectorBucketRequest(input)
	err := req.Send()
	return out, err
}

// DeleteVectorBucketWithContext 删除向量存储桶，支持传入上下文。
func (c *VectorsClient) DeleteVectorBucketWithContext(ctx aws.Context, input *DeleteVectorBucketInput) (*DeleteVectorBucketOutput, error) {
	req, out := c.DeleteVectorBucketRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// ListVectorBucketsInput 列举向量存储桶的输入参数。
type ListVectorBucketsInput struct {
	// 单次返回的最大数量（分页大小）。
	MaxResults *int64 `json:"maxResults,omitempty" type:"integer" locationName:"maxResults"`

	// 分页令牌，首次请求不传，后续请求传入上次响应返回的 nextToken。
	NextToken *string `json:"nextToken,omitempty" type:"string" locationName:"nextToken"`

	// 按向量桶名称前缀过滤。
	Prefix *string `json:"prefix,omitempty" type:"string" locationName:"prefix"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// ListVectorBucketsOutput 列举向量存储桶的输出参数。
type ListVectorBucketsOutput struct {
	// 向量存储桶列表。
	VectorBuckets []*VectorBucket `json:"vectorBuckets,omitempty" type:"list" locationName:"vectorBuckets"`

	// 下一页分页令牌，为空表示已列举完毕。
	NextToken *string `json:"nextToken,omitempty" type:"string" locationName:"nextToken"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// ListVectorBucketsRequest 生成列举向量存储桶操作的请求。
func (c *VectorsClient) ListVectorBucketsRequest(input *ListVectorBucketsInput) (req *aws.Request, output *ListVectorBucketsOutput) {
	op := &aws.Operation{
		Name:       "ListVectorBuckets",
		HTTPMethod: "POST",
		HTTPPath:   "/ListVectorBuckets",
	}

	if input == nil {
		input = &ListVectorBucketsInput{}
	}

	req = c.newRequest(op, input, output)
	output = &ListVectorBucketsOutput{}
	req.Data = output
	return
}

// ListVectorBuckets 列举向量存储桶。
func (c *VectorsClient) ListVectorBuckets(input *ListVectorBucketsInput) (*ListVectorBucketsOutput, error) {
	req, out := c.ListVectorBucketsRequest(input)
	err := req.Send()
	return out, err
}

// ListVectorBucketsWithContext 列举向量存储桶，支持传入上下文。
func (c *VectorsClient) ListVectorBucketsWithContext(ctx aws.Context, input *ListVectorBucketsInput) (*ListVectorBucketsOutput, error) {
	req, out := c.ListVectorBucketsRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
