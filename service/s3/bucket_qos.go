package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type PutBucketQosInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 桶流控配置的容器。
	BucketQosConfiguration *BucketQosConfiguration `locationName:"BucketQosConfiguration" type:"structure" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketQosInput `json:"-" xml:"-"`
}

type metadataPutBucketQosInput struct {
	SDKShapeTraits bool `type:"structure" payload:"BucketQosConfiguration"`
}

type BucketQosConfiguration struct {
	// 桶名称，仅 ListBucketQos 响应返回。
	BucketName *string `locationName:"BucketName" type:"string"`

	// 设置桶流控配额。
	Quotas []*BucketQosQuota `locationName:"Quota" type:"list" flattened:"true" required:"true"`
}

type BucketQosQuota struct {
	// 指定需要进行流控的存储介质类型，取值 Extreme/Normal（默认）。
	// Extreme：SSD 存储介质；Normal（默认）：HDD 存储介质。
	StorageMedium *string `locationName:"StorageMedium" type:"string"`

	// 外网上传带宽，单位 Gbps，值必须是正整数。
	ExtranetUploadBandwidth *int64 `locationName:"ExtranetUploadBandwidth" type:"integer"`

	// 内网上传带宽，单位 Gbps，值必须是正整数。
	IntranetUploadBandwidth *int64 `locationName:"IntranetUploadBandwidth" type:"integer"`

	// 外网下载带宽，单位 Gbps，值必须是正整数。
	ExtranetDownloadBandwidth *int64 `locationName:"ExtranetDownloadBandwidth" type:"integer"`

	// 内网下载带宽，单位 Gbps，值必须是正整数。
	IntranetDownloadBandwidth *int64 `locationName:"IntranetDownloadBandwidth" type:"integer"`

	// 预留的外网上传带宽，单位 Gbps，值必须是正整数。
	OccupyExtranetUploadBandwidth *int64 `locationName:"OccupyExtranetUploadBandwidth" type:"integer"`

	// 预留的内网上传带宽，单位 Gbps，值必须是正整数。
	OccupyIntranetUploadBandwidth *int64 `locationName:"OccupyIntranetUploadBandwidth" type:"integer"`

	// 预留的外网下载带宽，单位 Gbps，值必须是正整数。
	OccupyExtranetDownloadBandwidth *int64 `locationName:"OccupyExtranetDownloadBandwidth" type:"integer"`

	// 预留的内网下载带宽，单位 Gbps，值必须是正整数。
	OccupyIntranetDownloadBandwidth *int64 `locationName:"OccupyIntranetDownloadBandwidth" type:"integer"`

	// 外网上行+下行总带宽，单位 Gbps，值必须是正整数。
	ExtranetTotalBandwidth *int64 `locationName:"ExtranetTotalBandwidth" type:"integer"`

	// 内网上行+下行总带宽，单位 Gbps，值必须是正整数。
	IntranetTotalBandwidth *int64 `locationName:"IntranetTotalBandwidth" type:"integer"`
}

type PutBucketQosOutput struct {
	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// PutBucketQosRequest 设置桶流控配置操作的请求。
func (c *S3) PutBucketQosRequest(input *PutBucketQosInput) (req *aws.Request, output *PutBucketQosOutput) {
	op := &aws.Operation{
		Name:       "PutBucketQos",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?bucketqos",
	}

	if input == nil {
		input = &PutBucketQosInput{}
	}

	req = c.newRequest(op, input, output)
	output = &PutBucketQosOutput{}
	req.Data = output
	return
}

// PutBucketQos 设置桶流控配置。
func (c *S3) PutBucketQos(input *PutBucketQosInput) (*PutBucketQosOutput, error) {
	req, out := c.PutBucketQosRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutBucketQosWithContext(ctx aws.Context, input *PutBucketQosInput) (*PutBucketQosOutput, error) {
	req, out := c.PutBucketQosRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetBucketQosInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetBucketQosOutput struct {
	// 桶流控配置的容器。
	BucketQosConfiguration *BucketQosConfiguration `locationName:"BucketQosConfiguration" type:"structure"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketQosOutput `json:"-" xml:"-"`
}

type metadataGetBucketQosOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"BucketQosConfiguration"`
}

// GetBucketQosRequest 获取桶流控配置操作的请求。
func (c *S3) GetBucketQosRequest(input *GetBucketQosInput) (req *aws.Request, output *GetBucketQosOutput) {
	op := &aws.Operation{
		Name:       "GetBucketQos",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?bucketqos",
	}

	if input == nil {
		input = &GetBucketQosInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetBucketQosOutput{}
	req.Data = output
	return
}

// GetBucketQos 获取桶流控配置。
func (c *S3) GetBucketQos(input *GetBucketQosInput) (*GetBucketQosOutput, error) {
	req, out := c.GetBucketQosRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketQosWithContext(ctx aws.Context, input *GetBucketQosInput) (*GetBucketQosOutput, error) {
	req, out := c.GetBucketQosRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type DeleteBucketQosInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type DeleteBucketQosOutput struct {
	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// DeleteBucketQosRequest 删除桶流控配置操作的请求。
func (c *S3) DeleteBucketQosRequest(input *DeleteBucketQosInput) (req *aws.Request, output *DeleteBucketQosOutput) {
	op := &aws.Operation{
		Name:       "DeleteBucketQos",
		HTTPMethod: "DELETE",
		HTTPPath:   "/{Bucket}?bucketqos",
	}

	if input == nil {
		input = &DeleteBucketQosInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteBucketQosOutput{}
	req.Data = output
	return
}

// DeleteBucketQos 删除桶流控配置。
func (c *S3) DeleteBucketQos(input *DeleteBucketQosInput) (*DeleteBucketQosOutput, error) {
	req, out := c.DeleteBucketQosRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) DeleteBucketQosWithContext(ctx aws.Context, input *DeleteBucketQosInput) (*DeleteBucketQosOutput, error) {
	req, out := c.DeleteBucketQosRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type ListBucketQosInput struct {
	// 单次返回的最大数量，取值范围 1-1000，默认 1000。
	MaxResults *int64 `location:"querystring" locationName:"maxResults" type:"integer"`

	// 分页令牌，首次请求不传，后续请求传入上次响应返回的 NextToken。
	NextToken *string `location:"querystring" locationName:"nextToken" type:"string"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type ListBucketQosOutput struct {
	// 账号级带宽限速值与该 Region 全部桶预留带宽之和的汇总，与分页结果无关。
	TotalBandwidthSummary *BucketQosTotalBandwidthSummary `locationName:"TotalBandwidthSummary" type:"structure"`

	// 有流控规则的桶配置列表。
	BucketQosConfigurations []*BucketQosConfiguration `locationName:"BucketQosConfiguration" type:"list" flattened:"true"`

	// 下一页分页令牌，全部列举完则不返回。
	NextToken *string `locationName:"NextToken" type:"string"`

	// 本次返回结果是否被截断。
	IsTruncated *bool `locationName:"IsTruncated" type:"boolean"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

type BucketQosTotalBandwidthSummary struct {
	// 账号级别带宽限速值。
	AccountBandwidthLimit *AccountBandwidthLimit `locationName:"AccountBandwidthLimit" type:"structure"`

	// 该 Region 全部桶的预留带宽之和。
	OccupyBandwidth *OccupyBandwidth `locationName:"OccupyBandwidth" type:"structure"`
}

type AccountBandwidthLimit struct {
	// 账号级别内网下载带宽限速值，单位 Gbps。
	IntranetDownloadBandwidth *int64 `locationName:"IntranetDownloadBandwidth" type:"integer"`

	// 账号级别内网上传带宽限速值，单位 Gbps。
	IntranetUploadBandwidth *int64 `locationName:"IntranetUploadBandwidth" type:"integer"`

	// 账号级别外网下载带宽限速值，单位 Gbps。
	ExtranetDownloadBandwidth *int64 `locationName:"ExtranetDownloadBandwidth" type:"integer"`

	// 账号级别外网上传带宽限速值，单位 Gbps。
	ExtranetUploadBandwidth *int64 `locationName:"ExtranetUploadBandwidth" type:"integer"`
}

type OccupyBandwidth struct {
	// 预留内网下载带宽，单位 Gbps。
	OccupyIntranetDownloadBandwidth *int64 `locationName:"OccupyIntranetDownloadBandwidth" type:"integer"`

	// 预留内网上传带宽，单位 Gbps。
	OccupyIntranetUploadBandwidth *int64 `locationName:"OccupyIntranetUploadBandwidth" type:"integer"`

	// 预留外网下载带宽，单位 Gbps。
	OccupyExtranetDownloadBandwidth *int64 `locationName:"OccupyExtranetDownloadBandwidth" type:"integer"`

	// 预留外网上传带宽，单位 Gbps。
	OccupyExtranetUploadBandwidth *int64 `locationName:"OccupyExtranetUploadBandwidth" type:"integer"`
}

// ListBucketQosRequest 列举桶流控配置操作的请求。
func (c *S3) ListBucketQosRequest(input *ListBucketQosInput) (req *aws.Request, output *ListBucketQosOutput) {
	op := &aws.Operation{
		Name:       "ListBucketQos",
		HTTPMethod: "GET",
		HTTPPath:   "/?bucketqos",
	}

	if input == nil {
		input = &ListBucketQosInput{}
	}

	req = c.newRequest(op, input, output)
	output = &ListBucketQosOutput{}
	req.Data = output
	return
}

// ListBucketQos 列举桶流控配置。
func (c *S3) ListBucketQos(input *ListBucketQosInput) (*ListBucketQosOutput, error) {
	req, out := c.ListBucketQosRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) ListBucketQosWithContext(ctx aws.Context, input *ListBucketQosInput) (*ListBucketQosOutput, error) {
	req, out := c.ListBucketQosRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
