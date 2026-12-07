package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type PutRequesterQosInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 请求者流控配置的容器。
	RequesterQosConfiguration *RequesterQosConfiguration `locationName:"RequesterQosConfiguration" type:"structure" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutRequesterQosInput `json:"-" xml:"-"`
}

type metadataPutRequesterQosInput struct {
	SDKShapeTraits bool `type:"structure" payload:"RequesterQosConfiguration"`
}

type RequesterQosConfiguration struct {
	// 预留带宽汇总，仅 summary=true 时返回。
	TotalBandwidthSummary *RequesterQosTotalBandwidthSummary `locationName:"TotalBandwidthSummary" type:"structure"`

	// 设置请求者流控规则。
	Rules []*RequesterQosRule `locationName:"Rule" type:"list" flattened:"true" required:"true"`
}

type RequesterQosTotalBandwidthSummary struct {
	// 该桶自身设置的预留带宽。
	BucketOccupyBandwidth *OccupyBandwidth `locationName:"BucketOccupyBandwidth" type:"structure"`

	// 该桶内所有请求者配置的预留带宽之和。
	RequesterOccupyBandwidth *OccupyBandwidth `locationName:"RequesterOccupyBandwidth" type:"structure"`
}

type RequesterQosRule struct {
	// 需要进行流控的账号类型，取值 User/Role。
	UserType *string `locationName:"UserType" type:"string" required:"true"`

	// 需要进行流控的账号，格式为 accountId/userName 或 accountId/roleName。
	Krn *string `locationName:"Krn" type:"string" required:"true"`

	// 设置访问账号的流控配额。
	Quotas []*BucketQosQuota `locationName:"Quota" type:"list" flattened:"true" required:"true"`
}

type PutRequesterQosOutput struct {
	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// PutRequesterQosRequest 设置请求者流控配置操作的请求。
func (c *S3) PutRequesterQosRequest(input *PutRequesterQosInput) (req *aws.Request, output *PutRequesterQosOutput) {
	op := &aws.Operation{
		Name:       "PutRequesterQos",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?requesterqos",
	}

	if input == nil {
		input = &PutRequesterQosInput{}
	}

	req = c.newRequest(op, input, output)
	output = &PutRequesterQosOutput{}
	req.Data = output
	return
}

// PutRequesterQos 设置请求者流控配置。
func (c *S3) PutRequesterQos(input *PutRequesterQosInput) (*PutRequesterQosOutput, error) {
	req, out := c.PutRequesterQosRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutRequesterQosWithContext(ctx aws.Context, input *PutRequesterQosInput) (*PutRequesterQosOutput, error) {
	req, out := c.PutRequesterQosRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetRequesterQosInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 是否返回预留带宽汇总，默认 false。
	Summary *bool `location:"querystring" locationName:"summary" type:"boolean"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetRequesterQosOutput struct {
	// 请求者流控配置的容器。
	RequesterQosConfiguration *RequesterQosConfiguration `locationName:"RequesterQosConfiguration" type:"structure"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetRequesterQosOutput `json:"-" xml:"-"`
}

type metadataGetRequesterQosOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"RequesterQosConfiguration"`
}

// GetRequesterQosRequest 获取请求者流控配置操作的请求。
func (c *S3) GetRequesterQosRequest(input *GetRequesterQosInput) (req *aws.Request, output *GetRequesterQosOutput) {
	op := &aws.Operation{
		Name:       "GetRequesterQos",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?requesterqos",
	}

	if input == nil {
		input = &GetRequesterQosInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetRequesterQosOutput{}
	req.Data = output
	return
}

// GetRequesterQos 获取请求者流控配置。
func (c *S3) GetRequesterQos(input *GetRequesterQosInput) (*GetRequesterQosOutput, error) {
	req, out := c.GetRequesterQosRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetRequesterQosWithContext(ctx aws.Context, input *GetRequesterQosInput) (*GetRequesterQosOutput, error) {
	req, out := c.GetRequesterQosRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type DeleteRequesterQosInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type DeleteRequesterQosOutput struct {
	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// DeleteRequesterQosRequest 删除请求者流控配置操作的请求。
func (c *S3) DeleteRequesterQosRequest(input *DeleteRequesterQosInput) (req *aws.Request, output *DeleteRequesterQosOutput) {
	op := &aws.Operation{
		Name:       "DeleteRequesterQos",
		HTTPMethod: "DELETE",
		HTTPPath:   "/{Bucket}?requesterqos",
	}

	if input == nil {
		input = &DeleteRequesterQosInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteRequesterQosOutput{}
	req.Data = output
	return
}

// DeleteRequesterQos 删除请求者流控配置。
func (c *S3) DeleteRequesterQos(input *DeleteRequesterQosInput) (*DeleteRequesterQosOutput, error) {
	req, out := c.DeleteRequesterQosRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) DeleteRequesterQosWithContext(ctx aws.Context, input *DeleteRequesterQosInput) (*DeleteRequesterQosOutput, error) {
	req, out := c.DeleteRequesterQosRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
