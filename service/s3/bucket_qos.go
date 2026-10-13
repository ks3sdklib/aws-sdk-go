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
