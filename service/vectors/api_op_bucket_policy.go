package vectors

import (
	"encoding/json"

	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/internal/apierr"
)

// PutVectorBucketPolicyInput 设置向量桶策略的输入参数。VectorBucketName 或 VectorBucketArn 二选一。
type PutVectorBucketPolicyInput struct {
	// 向量桶名称（与 VectorBucketArn 二选一，二者互斥）。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`

	// 向量桶 ARN（与 VectorBucketName 二选一，二者互斥）。
	VectorBucketArn *string `json:"vectorBucketArn,omitempty" type:"string" locationName:"vectorBucketArn"`

	// 完整 Policy JSON 文本，语法同 KS3 IAM（Action 前缀 ks3:，Resource 为向量桶/索引 KRN）。
	Policy *string `json:"policy,omitempty" type:"string" locationName:"policy" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// PutVectorBucketPolicyOutput 设置向量桶策略的输出参数。
type PutVectorBucketPolicyOutput struct {
	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// PutVectorBucketPolicyRequest 生成设置向量桶策略操作的请求。
func (c *VectorsClient) PutVectorBucketPolicyRequest(input *PutVectorBucketPolicyInput) (req *aws.Request, output *PutVectorBucketPolicyOutput) {
	op := &aws.Operation{
		Name:       "PutVectorBucketPolicy",
		HTTPMethod: "POST",
		HTTPPath:   "/PutVectorBucketPolicy",
	}

	if input == nil {
		input = &PutVectorBucketPolicyInput{}
	}

	req = c.newRequest(op, input, output)
	output = &PutVectorBucketPolicyOutput{}
	req.Data = output
	return
}

// PutVectorBucketPolicy 设置向量桶策略。
func (c *VectorsClient) PutVectorBucketPolicy(input *PutVectorBucketPolicyInput) (*PutVectorBucketPolicyOutput, error) {
	req, out := c.PutVectorBucketPolicyRequest(input)
	err := req.Send()
	return out, err
}

// PutVectorBucketPolicyWithContext 设置向量桶策略，支持传入上下文。
func (c *VectorsClient) PutVectorBucketPolicyWithContext(ctx aws.Context, input *PutVectorBucketPolicyInput) (*PutVectorBucketPolicyOutput, error) {
	req, out := c.PutVectorBucketPolicyRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// GetVectorBucketPolicyInput 获取向量桶策略的输入参数。VectorBucketName 或 VectorBucketArn 二选一。
type GetVectorBucketPolicyInput struct {
	// 向量桶名称（与 VectorBucketArn 二选一，二者互斥）。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`

	// 向量桶 ARN（与 VectorBucketName 二选一，二者互斥）。
	VectorBucketArn *string `json:"vectorBucketArn,omitempty" type:"string" locationName:"vectorBucketArn"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// GetVectorBucketPolicyOutput 获取向量桶策略的输出参数。
type GetVectorBucketPolicyOutput struct {
	// Policy JSON 文本，可直接回写给 PutVectorBucketPolicy。
	Policy string

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// unmarshalVectorBucketPolicyBody 解析 GetVectorBucketPolicy 响应，policy 统一为 JSON 文本。
func unmarshalVectorBucketPolicyBody(r *aws.Request) {
	if r.HTTPResponse == nil || r.HTTPResponse.Body == nil {
		return
	}
	defer r.HTTPResponse.Body.Close()
	var resp struct {
		Policy json.RawMessage `json:"policy"`
	}
	if err := json.NewDecoder(r.HTTPResponse.Body).Decode(&resp); err != nil {
		r.Error = apierr.New("Unmarshal", "failed decoding vectors policy response", err)
		return
	}
	if out, ok := r.Data.(*GetVectorBucketPolicyOutput); ok && len(resp.Policy) > 0 {
		// policy 可能为 JSON 字符串或对象，统一返回未转义的 JSON 文本。
		var s string
		if err := json.Unmarshal(resp.Policy, &s); err == nil {
			out.Policy = s
		} else {
			out.Policy = string(resp.Policy)
		}
	}
}

// GetVectorBucketPolicyRequest 生成获取向量桶策略操作的请求。
func (c *VectorsClient) GetVectorBucketPolicyRequest(input *GetVectorBucketPolicyInput) (req *aws.Request, output *GetVectorBucketPolicyOutput) {
	op := &aws.Operation{
		Name:       "GetVectorBucketPolicy",
		HTTPMethod: "POST",
		HTTPPath:   "/GetVectorBucketPolicy",
	}

	if input == nil {
		input = &GetVectorBucketPolicyInput{}
	}

	req = c.newRequest(op, input, output)
	req.Handlers.Unmarshal.Clear()
	req.Handlers.Unmarshal.PushBack(unmarshalVectorBucketPolicyBody)
	output = &GetVectorBucketPolicyOutput{}
	req.Data = output
	return
}

// GetVectorBucketPolicy 获取向量桶策略。
func (c *VectorsClient) GetVectorBucketPolicy(input *GetVectorBucketPolicyInput) (*GetVectorBucketPolicyOutput, error) {
	req, out := c.GetVectorBucketPolicyRequest(input)
	err := req.Send()
	return out, err
}

// GetVectorBucketPolicyWithContext 获取向量桶策略，支持传入上下文。
func (c *VectorsClient) GetVectorBucketPolicyWithContext(ctx aws.Context, input *GetVectorBucketPolicyInput) (*GetVectorBucketPolicyOutput, error) {
	req, out := c.GetVectorBucketPolicyRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// DeleteVectorBucketPolicyInput 删除向量桶策略的输入参数。VectorBucketName 或 VectorBucketArn 二选一。
type DeleteVectorBucketPolicyInput struct {
	// 向量桶名称（与 VectorBucketArn 二选一，二者互斥）。
	VectorBucketName *string `json:"vectorBucketName,omitempty" type:"string" locationName:"vectorBucketName"`

	// 向量桶 ARN（与 VectorBucketName 二选一，二者互斥）。
	VectorBucketArn *string `json:"vectorBucketArn,omitempty" type:"string" locationName:"vectorBucketArn"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `json:"-" location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `json:"-" location:"extendQueryParams" type:"map"`
}

// DeleteVectorBucketPolicyOutput 删除向量桶策略的输出参数。
type DeleteVectorBucketPolicyOutput struct {
	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// DeleteVectorBucketPolicyRequest 生成删除向量桶策略操作的请求。
func (c *VectorsClient) DeleteVectorBucketPolicyRequest(input *DeleteVectorBucketPolicyInput) (req *aws.Request, output *DeleteVectorBucketPolicyOutput) {
	op := &aws.Operation{
		Name:       "DeleteVectorBucketPolicy",
		HTTPMethod: "POST",
		HTTPPath:   "/DeleteVectorBucketPolicy",
	}

	if input == nil {
		input = &DeleteVectorBucketPolicyInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteVectorBucketPolicyOutput{}
	req.Data = output
	return
}

// DeleteVectorBucketPolicy 删除向量桶策略。
func (c *VectorsClient) DeleteVectorBucketPolicy(input *DeleteVectorBucketPolicyInput) (*DeleteVectorBucketPolicyOutput, error) {
	req, out := c.DeleteVectorBucketPolicyRequest(input)
	err := req.Send()
	return out, err
}

// DeleteVectorBucketPolicyWithContext 删除向量桶策略，支持传入上下文。
func (c *VectorsClient) DeleteVectorBucketPolicyWithContext(ctx aws.Context, input *DeleteVectorBucketPolicyInput) (*DeleteVectorBucketPolicyOutput, error) {
	req, out := c.DeleteVectorBucketPolicyRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
