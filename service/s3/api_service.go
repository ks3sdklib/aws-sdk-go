package s3

import (
	"strings"
	"time"

	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type ListBucketsInput struct {
	// 项目 ID 过滤规则，多个值用逗号分隔。
	ProjectIds []int64 `location:"querystrings" locationName:"projectIds" type:"list"`

	// 桶名前缀过滤规则，多个值为"或"的关系。
	Prefixes []string `type:"list"`

	// 桶所在区域过滤规则，多个值为"或"的关系。
	Regions []string `type:"list"`

	// 桶存储类型过滤规则，多个值为"或"的关系。
	BucketTypes []string `type:"list"`

	// 桶访问类型过滤规则，多个值为"或"的关系。
	VisitTypes []string `type:"list"`

	// 桶数据冗余类型过滤规则，多个值为"或"的关系。
	DataRedundancyTypes []string `type:"list"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type Bucket struct {
	// 存储桶的创建时间。
	CreationDate *time.Time `type:"timestamp" timestampFormat:"iso8601"`

	// 存储桶名称。
	Name *string `type:"string"`

	// 桶所在区域。
	Region *string `type:"string"`

	// 桶的存储类型，取值：NORMAL、IA、ARCHIVE。
	Type *string `type:"string"`

	// 存储桶的访问类型，NORMAL 为标准类型，FREQUENTLIST 为高频列举类型。
	VisitType *string `type:"string"`

	// 存储桶的数据冗余类型。
	DataRedundancyType *string `type:"string"`

	// 桶创建者信息。
	BucketCreatorInfo *BucketCreatorInfo `type:"structure"`
}

// BucketCreatorInfo 桶创建者信息。
type BucketCreatorInfo struct {
	// 桶创建者的 AK 信息（Base64 编码）。
	AccessKeyId *string `type:"string"`

	// 桶创建者的 KRN 信息（Base64 编码）。
	KRN *string `type:"string"`

	// 创建桶时的来源 IP。
	IpAddress *string `type:"string"`
}

type ListBucketsOutput struct {
	// 桶列表。
	Buckets []*Bucket `locationNameList:"Bucket" type:"list"`

	// 桶拥有者信息。
	Owner *Owner `type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataListBucketsOutput `json:"-" xml:"-"`
}

type metadataListBucketsOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) ListBucketsRequest(input *ListBucketsInput) (req *aws.Request, output *ListBucketsOutput) {
	op := &aws.Operation{
		Name:       "ListBuckets",
		HTTPMethod: "GET",
		HTTPPath:   "/",
	}

	if input == nil {
		input = &ListBucketsInput{}
	}

	req = c.newRequest(op, input, output)
	output = &ListBucketsOutput{}
	req.Data = output
	return
}

// ListBuckets 列举桶。
func (c *S3) ListBuckets(input *ListBucketsInput) (*ListBucketsOutput, error) {
	req, out := c.ListBucketsRequest(input)
	err := req.Send()
	if err != nil {
		return out, err
	}
	out.Buckets = input.filterBuckets(out.Buckets)
	return out, nil
}

func (c *S3) ListBucketsWithContext(ctx aws.Context, input *ListBucketsInput) (*ListBucketsOutput, error) {
	req, out := c.ListBucketsRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	if err != nil {
		return out, err
	}
	out.Buckets = input.filterBuckets(out.Buckets)
	return out, nil
}

// filterBuckets 根据输入参数中的过滤规则过滤桶列表，同一条件内多值为"或"，不同条件间为"且"。
func (input *ListBucketsInput) filterBuckets(buckets []*Bucket) []*Bucket {
	if input == nil {
		return buckets
	}
	if len(input.Prefixes) == 0 && len(input.Regions) == 0 &&
		len(input.BucketTypes) == 0 && len(input.VisitTypes) == 0 &&
		len(input.DataRedundancyTypes) == 0 {
		return buckets
	}

	result := make([]*Bucket, 0, len(buckets))
	for _, bucket := range buckets {
		if !matchPrefix(bucket.Name, input.Prefixes) ||
			!matchValue(bucket.Region, input.Regions) ||
			!matchValue(bucket.Type, input.BucketTypes) ||
			!matchValue(bucket.VisitType, input.VisitTypes) ||
			!matchValue(bucket.DataRedundancyType, input.DataRedundancyTypes) {
			continue
		}
		result = append(result, bucket)
	}
	return result
}

// matchPrefix 判断桶名是否匹配任一前缀，无过滤规则时返回 true。
func matchPrefix(name *string, prefixes []string) bool {
	if len(prefixes) == 0 {
		return true
	}
	if name == nil {
		return false
	}
	for _, prefix := range prefixes {
		if strings.HasPrefix(*name, prefix) {
			return true
		}
	}
	return false
}

// matchValue 判断字段值是否匹配任一过滤值，无过滤规则时返回 true。
func matchValue(value *string, filters []string) bool {
	if len(filters) == 0 {
		return true
	}
	if value == nil {
		return false
	}
	for _, filter := range filters {
		if *value == filter {
			return true
		}
	}
	return false
}

type GetSellBandwidthQuotaInput struct {
	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

// BandwidthQuotaConfiguration 带宽配额配置。
type BandwidthQuotaConfiguration struct {
	// 带宽配额规则。
	Rules []*BandwidthQuotaRule `locationName:"Rule" type:"list" flattened:"true" required:"true"`
}

// BandwidthQuotaRule 带宽配额规则。
type BandwidthQuotaRule struct {
	// 规则类型，如 Quota（配额）、Burst（突发）。
	Type *string `locationName:"Type" type:"string"`

	// 该规则下的带宽配额配置。
	Quotas []*BandwidthQuota `locationName:"Quota" type:"list" flattened:"true"`
}

// BandwidthQuota 购买带宽配额。
type BandwidthQuota struct {
	// 存储介质。Normal（HDD，标准及更冷存储类型）、Extreme（SSD，EXTREME_* 存储类型）。
	StorageMedium *string `locationName:"StorageMedium" type:"string"`

	// 内网下载带宽配额。
	IntranetDownload *int64 `locationName:"IntranetDownload" type:"integer"`

	// 内网上传带宽配额。
	IntranetUpload *int64 `locationName:"IntranetUpload" type:"integer"`

	// 外网下载带宽配额。
	ExtranetDownload *int64 `locationName:"ExtranetDownload" type:"integer"`

	// 外网上传带宽配额。
	ExtranetUpload *int64 `locationName:"ExtranetUpload" type:"integer"`
}

type GetSellBandwidthQuotaOutput struct {
	// 带宽配额配置。
	BandwidthQuotaConfiguration *BandwidthQuotaConfiguration `locationName:"BandwidthQuotaConfiguration" type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetSellBandwidthQuotaOutput `json:"-" xml:"-"`
}

type metadataGetSellBandwidthQuotaOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"BandwidthQuotaConfiguration"`
}

func (c *S3) GetSellBandwidthQuotaRequest(input *GetSellBandwidthQuotaInput) (req *aws.Request, output *GetSellBandwidthQuotaOutput) {
	op := &aws.Operation{
		Name:       "GetSellBandwidthQuota",
		HTTPMethod: "GET",
		HTTPPath:   "/?sellbandwidthquota",
	}

	if input == nil {
		input = &GetSellBandwidthQuotaInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetSellBandwidthQuotaOutput{}
	req.Data = output
	return
}

// GetSellBandwidthQuota 获取带宽配额购买记录。
func (c *S3) GetSellBandwidthQuota(input *GetSellBandwidthQuotaInput) (*GetSellBandwidthQuotaOutput, error) {
	req, out := c.GetSellBandwidthQuotaRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetSellBandwidthQuotaWithContext(ctx aws.Context, input *GetSellBandwidthQuotaInput) (*GetSellBandwidthQuotaOutput, error) {
	req, out := c.GetSellBandwidthQuotaRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
