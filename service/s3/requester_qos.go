package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type PutRequesterQosInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 请求者流控配置。
	RequesterQosConfiguration *RequesterQosConfiguration `locationName:"RequesterQosConfiguration" type:"structure" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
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

// RequesterQosQuota 请求者流控的带宽配额。总带宽限速仅桶流控支持，故不含总带宽字段。
type RequesterQosQuota struct {
	// 存储介质类型，取值 Extreme（SSD）/Normal（默认，HDD）。
	StorageMedium *string `locationName:"StorageMedium" type:"string"`

	// 外网上传带宽，单位：Gbps，值必须是正整数。
	ExtranetUploadBandwidth *int64 `locationName:"ExtranetUploadBandwidth" type:"integer"`

	// 内网上传带宽，单位：Gbps，值必须是正整数。
	IntranetUploadBandwidth *int64 `locationName:"IntranetUploadBandwidth" type:"integer"`

	// 外网下载带宽，单位：Gbps，值必须是正整数。
	ExtranetDownloadBandwidth *int64 `locationName:"ExtranetDownloadBandwidth" type:"integer"`

	// 内网下载带宽，单位：Gbps，值必须是正整数。
	IntranetDownloadBandwidth *int64 `locationName:"IntranetDownloadBandwidth" type:"integer"`

	// 预留的外网上传带宽，单位：Gbps，值必须是正整数。
	OccupyExtranetUploadBandwidth *int64 `locationName:"OccupyExtranetUploadBandwidth" type:"integer"`

	// 预留的内网上传带宽，单位：Gbps，值必须是正整数。
	OccupyIntranetUploadBandwidth *int64 `locationName:"OccupyIntranetUploadBandwidth" type:"integer"`

	// 预留的外网下载带宽，单位：Gbps，值必须是正整数。
	OccupyExtranetDownloadBandwidth *int64 `locationName:"OccupyExtranetDownloadBandwidth" type:"integer"`

	// 预留的内网下载带宽，单位：Gbps，值必须是正整数。
	OccupyIntranetDownloadBandwidth *int64 `locationName:"OccupyIntranetDownloadBandwidth" type:"integer"`
}

type RequesterQosRule struct {
	// 需要进行流控的账号类型，取值 User/Role。
	UserType *string `locationName:"UserType" type:"string" required:"true"`

	// 需要进行流控的账号，格式为 accountId/userName 或 accountId/roleName。
	Krn *string `locationName:"Krn" type:"string" required:"true"`

	// 设置访问账号的流控配额。
	Quotas []*RequesterQosQuota `locationName:"Quota" type:"list" flattened:"true" required:"true"`
}

type PutRequesterQosOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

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

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetRequesterQosOutput struct {
	// 请求者流控配置。
	RequesterQosConfiguration *RequesterQosConfiguration `locationName:"RequesterQosConfiguration" type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetRequesterQosOutput `json:"-" xml:"-"`
}

type metadataGetRequesterQosOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"RequesterQosConfiguration"`
}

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

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type DeleteRequesterQosOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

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
