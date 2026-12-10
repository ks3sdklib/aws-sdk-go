package bill

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type QueryKs3DataInput struct {
	// 查询用量开始时间，格式 yyyyMMdd，如 20250901
	StartTime *string `location:"querystring" locationName:"StartTime" type:"string" required:"true"`

	// 查询用量结束时间，格式 yyyyMMdd，如 20250902
	EndTime *string `location:"querystring" locationName:"EndTime" type:"string" required:"true"`

	// 支持按天粒度查询，固定值：Day
	DateType *string `location:"querystring" locationName:"DateType" type:"string"`

	// 存储空间名称，最多支持同时查询5个存储桶的用量明细
	BucketNames []string `location:"querystrings" locationName:"Bucketname" type:"list" required:"true"`

	// 可以查询单个或多个计费项，如果不填，则查询除带宽外的所有计费项
	// DataSize：存储量
	// NetworkFlowUp：外网上行流量
	// NetworkFlow：外网下行流量
	// CDNFlow：CDN回源流量
	// ReplicationFlow：跨区域复制流量
	// RequestsGet：GET类请求次数
	// RequestsPut：PUT类请求次数
	// RestoreSize：数据取回量
	// TagNum：对象标签数量
	// BandwidthUp：上行带宽（不区分外网和CDN）
	// BandwidthDown：下行带宽（不区分外网和CDN）
	// NetBandwidthUp：外网上行带宽
	// NetBandwidthDown：外网下行带宽
	// CDNBandwidthDown：CDN回源带宽
	// IntranetBandwidthUp：内网上行带宽
	// IntranetBandwidthDown：内网下行带宽
	// IntranetFlowUp：内网上行流量
	// IntranetFlowDown：内网下行流量
	// ObjectNum：桶内的对象数量
	Ks3Products []string `location:"querystrings" locationName:"Ks3Product" type:"list"`
}

type QueryKs3DataOutput struct {
	// 查询结果
	Ks3DataResult *Ks3DataResult `locationName:"Ks3DataResult" type:"structure"`

	// 响应头
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 状态码
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataQueryKs3DataOutput `json:"-" xml:"-"`
}

type metadataQueryKs3DataOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"Ks3DataResult"`
}

type Ks3DataResult struct {
	// 响应码
	Code *string `locationName:"Code" type:"string"`

	// 响应信息
	Message *string `locationName:"Message" type:"string"`

	// 包含一个或多个Bucket的容器
	Data *Ks3Data `locationName:"Data" type:"structure"`

	// 请求ID
	RequestId *string `locationName:"RequestId" type:"string"`
}

type Ks3Data struct {
	// 包含一个或多个Bucket的列表
	Buckets []*Ks3DataBucket `locationName:"Buckets" type:"list"`
}

type Ks3DataBucket struct {
	// Bucket的名称
	Name *string `locationName:"Name" type:"string"`

	// 数据开始时间
	StartTime *string `locationName:"StartTime" type:"string"`

	// 数据结束时间
	EndTime *string `locationName:"EndTime" type:"string"`

	// Bucket的标准存储量，单位是Bytes
	StandardDataSize *string `locationName:"StandardDataSize" type:"string"`

	// Bucket的低频存储量，单位是Bytes
	StandardIADataSize *string `locationName:"StandardIADataSize" type:"string"`

	// Bucket的归档存储量，单位是Bytes
	ArchiveDataSize *string `locationName:"ArchiveDataSize" type:"string"`

	// 标准存储的PUT请求次数
	StandardPutRequest *string `locationName:"StandardPutRequest" type:"string"`

	// 低频存储的PUT请求次数
	StandardIAPutRequest *string `locationName:"StandardIAPutRequest" type:"string"`

	// 归档存储的PUT请求次数
	ArchivePutRequest *string `locationName:"ArchivePutRequest" type:"string"`

	// 标准存储的GET请求次数
	StandardGetRequest *string `locationName:"StandardGetRequest" type:"string"`

	// 低频存储的GET请求次数
	StandardIAGetRequest *string `locationName:"StandardIAGetRequest" type:"string"`

	// 归档存储的GET请求次数
	ArchiveGetRequest *string `locationName:"ArchiveGetRequest" type:"string"`

	// 外网下行流量，单位是Bytes
	NetworkFlow *string `locationName:"NetworkFlow" type:"string"`

	// CDN回源流量，单位是Bytes
	CDNFlow *string `locationName:"CDNFlow" type:"string"`

	// 跨区域复制流量，单位是Bytes
	ReplicationFlow *string `locationName:"ReplicationFlow" type:"string"`

	// 外网上行带宽，不区分外网上行和CDN上行，单位是bps
	BandwidthUp []map[string]*string `locationName:"BandwidthUp" type:"list"`

	// 外网下行带宽，不区分外网下行和CDN下行，单位是bps
	BandwidthDown []map[string]*string `locationName:"BandwidthDown" type:"list"`

	// 外网下行带宽，单位是bps
	OuterBandwidthDown []map[string]*string `locationName:"OuterBandwidthDown" type:"list"`

	// CDN回源带宽，单位是bps
	CDNBandwidthDown []map[string]*string `locationName:"CDNBandwidthDown" type:"list"`

	// 低频存储数据取回量，单位是Bytes
	StandardIAData *string `locationName:"StandardIAData" type:"string"`

	// 外网上行带宽
	NetBandwidthUp []map[string]*string `locationName:"NetBandwidthUp" type:"list"`

	// 外网下行带宽
	NetBandwidthDown []map[string]*string `locationName:"NetBandwidthDown" type:"list"`

	// 外网上行流量
	NetworkFlowUp *string `locationName:"NetworkFlowUp" type:"string"`

	// 内网上行带宽
	IntranetBandwidthUp []map[string]*string `locationName:"IntranetBandwidthUp" type:"list"`

	// 内网上行流量
	IntranetFlowUp *string `locationName:"IntranetFlowUp" type:"string"`

	// 内网下行带宽
	IntranetBandwidthDown []map[string]*string `locationName:"IntranetBandwidthDown" type:"list"`

	// 内网下行流量
	IntranetFlowDown *string `locationName:"IntranetFlowDown" type:"string"`

	// 桶内的对象数量
	ObjectNum *string `locationName:"ObjectNum" type:"string"`

	// 归档存储解冻数据量，单位是Bytes
	ArchiveData *string `locationName:"ArchiveData" type:"string"`

	// 对象标签的数量
	TagNum *string `locationName:"TagNum" type:"string"`
}

// QueryKs3DataRequest generates a request for the QueryKs3Data operation.
func (c *BillClient) QueryKs3DataRequest(input *QueryKs3DataInput) (req *aws.Request, output *QueryKs3DataOutput) {
	op := &aws.Operation{
		Name:       "QueryKs3Data",
		HTTPMethod: "GET",
		HTTPPath:   "/?Action=QueryKs3Data&Service=ks3bill&Version=v1",
	}

	if input == nil {
		input = &QueryKs3DataInput{}
	}

	input.DateType = defaultDateType(input.DateType)

	output = &QueryKs3DataOutput{
		Ks3DataResult: &Ks3DataResult{},
	}
	req = c.newRequest(op, input, output)
	return
}

// QueryKs3Data 桶用量详情及业务分析查询
func (c *BillClient) QueryKs3Data(input *QueryKs3DataInput) (*QueryKs3DataOutput, error) {
	req, out := c.QueryKs3DataRequest(input)
	err := req.Send()
	return out, err
}

func (c *BillClient) QueryKs3DataWithContext(ctx aws.Context, input *QueryKs3DataInput) (*QueryKs3DataOutput, error) {
	req, out := c.QueryKs3DataRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type QueryBucketRankInput struct {
	// 查询用量开始时间，格式 yyyyMMdd，如 20250901
	StartTime *string `location:"querystring" locationName:"StartTime" type:"string" required:"true"`

	// 查询用量结束时间，格式 yyyyMMdd，如 20250902
	EndTime *string `location:"querystring" locationName:"EndTime" type:"string" required:"true"`

	// 支持按天粒度查询，固定值：Day
	DateType *string `location:"querystring" locationName:"DateType" type:"string"`

	// 可以查询单个或多个统计项，如果不填，则查询所有统计项
	// DataSize：存储量
	// Flow：外网下行流量
	// RequestsGet：GET类请求次数
	// RequestsPut：PUT类请求次数
	Ks3Products []string `location:"querystrings" locationName:"Ks3Product" type:"list"`

	// TOP排序的Bucket数量，取值范围为[1-500]，默认值为200
	Number *int64 `location:"querystring" locationName:"Number" type:"integer"`
}

type QueryBucketRankOutput struct {
	// 查询结果
	BucketRankResult *BucketRankResult `locationName:"BucketRankResult" type:"structure"`

	// 响应头
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 状态码
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataQueryBucketRankOutput `json:"-" xml:"-"`
}

type metadataQueryBucketRankOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"BucketRankResult"`
}

type BucketRankResult struct {
	// 响应码
	Code *string `locationName:"Code" type:"string"`

	// 响应信息
	Message *string `locationName:"Message" type:"string"`

	// 桶用量排序数据
	Data *BucketRankData `locationName:"Data" type:"structure"`

	// 请求ID
	RequestId *string `locationName:"RequestId" type:"string"`
}

type BucketRankData struct {
	// Bucket的存储量，单位是Bytes
	DataSize []map[string]*string `locationName:"DataSize" type:"list"`

	// Bucket的外网下行流量，单位是Bytes
	Flow []map[string]*string `locationName:"Flow" type:"list"`

	// Bucket的GET类请求次数，单位是次
	RequestsGet []map[string]*string `locationName:"RequestsGet" type:"list"`

	// Bucket的PUT类请求次数，单位是次
	RequestsPut []map[string]*string `locationName:"RequestsPut" type:"list"`
}

// QueryBucketRankRequest generates a request for the QueryBucketRank operation.
func (c *BillClient) QueryBucketRankRequest(input *QueryBucketRankInput) (req *aws.Request, output *QueryBucketRankOutput) {
	op := &aws.Operation{
		Name:       "QueryBucketRank",
		HTTPMethod: "GET",
		HTTPPath:   "/?Action=QueryBucketRank&Service=ks3bill&Version=v1",
	}

	if input == nil {
		input = &QueryBucketRankInput{}
	}

	input.DateType = defaultDateType(input.DateType)

	if input.Number == nil {
		input.Number = aws.Long(200)
	}

	output = &QueryBucketRankOutput{
		BucketRankResult: &BucketRankResult{},
	}
	req = c.newRequest(op, input, output)
	return
}

// QueryBucketRank 桶用量排序查询
func (c *BillClient) QueryBucketRank(input *QueryBucketRankInput) (*QueryBucketRankOutput, error) {
	req, out := c.QueryBucketRankRequest(input)
	err := req.Send()
	return out, err
}

func (c *BillClient) QueryBucketRankWithContext(ctx aws.Context, input *QueryBucketRankInput) (*QueryBucketRankOutput, error) {
	req, out := c.QueryBucketRankRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type QueryKs3CapacityInput struct {
	// 查询用量开始时间，格式 yyyyMMdd，如 20250901
	StartTime *string `location:"querystring" locationName:"StartTime" type:"string" required:"true"`

	// 查询用量结束时间，格式 yyyyMMdd，如 20250902
	EndTime *string `location:"querystring" locationName:"EndTime" type:"string" required:"true"`

	// 支持按天粒度查询，固定值：Day
	DateType *string `location:"querystring" locationName:"DateType" type:"string"`

	// 查询类型
	// Bucket：按桶查询，默认值
	// Account：按账号查询
	SearchType *string `location:"querystring" locationName:"SearchType" type:"string"`

	// 存储空间名称，SearchType 为 Bucket 时必填，最多支持同时查询5个存储桶
	BucketNames []string `location:"querystrings" locationName:"BucketName" type:"list"`

	// 存储类型，默认 STANDARD
	// EXTREME_PL3：极速型 PL3
	// EXTREME_PL2：极速型 PL2
	// EXTREME_PL1：极速型 PL1
	// STANDARD：标准存储
	// STANDARD_IA：低频存储
	// ARCHIVE：归档存储
	// COLD_ARCHIVE：冷归档存储
	StorageClasses []string `location:"querystrings" locationName:"StorageClass" type:"list"`

	// 数据冗余类型
	// LRS：本地冗余
	// ZRS：同城冗余
	DataRedundancyTypes []string `location:"querystrings" locationName:"DataRedundancyType" type:"list"`
}

type QueryKs3CapacityOutput struct {
	// 查询结果
	Ks3CapacityResult *Ks3CapacityResult `locationName:"Ks3CapacityResult" type:"structure"`

	// 响应头
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 状态码
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataQueryKs3CapacityOutput `json:"-" xml:"-"`
}

type metadataQueryKs3CapacityOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"Ks3CapacityResult"`
}

type Ks3CapacityResult struct {
	// 响应码
	Code *string `locationName:"Code" type:"string"`

	// 响应信息
	Message *string `locationName:"Message" type:"string"`

	// 桶容量数据
	Data *Ks3CapacityData `locationName:"Data" type:"structure"`

	// 请求ID
	RequestId *string `locationName:"RequestId" type:"string"`
}

type Ks3CapacityData struct {
	// 各桶的容量明细
	Buckets []*Ks3CapacityBucket `locationName:"Buckets" type:"list"`

	// 所有桶按时间粒度汇总的容量
	Summary []*Ks3CapacitySummary `locationName:"Summary" type:"list"`
}

type Ks3CapacityBucket struct {
	// Bucket的名称
	Name *string `locationName:"Name" type:"string"`

	// 数据开始时间
	StartTime *string `locationName:"StartTime" type:"string"`

	// 数据结束时间
	EndTime *string `locationName:"EndTime" type:"string"`

	// 各存储类型的容量，key 为存储类型，如 STANDARD、STANDARD_IA、ARCHIVE
	StorageClasses map[string]*Ks3CapacitySize `locationName:"-" type:"map"`
}

type Ks3CapacitySummary struct {
	// 数据开始时间
	StartTime *string `locationName:"StartTime" type:"string"`

	// 数据结束时间
	EndTime *string `locationName:"EndTime" type:"string"`

	// 各存储类型的容量，key 为存储类型，如 STANDARD、STANDARD_IA、ARCHIVE
	StorageClasses map[string]*Ks3CapacitySize `locationName:"-" type:"map"`
}

type Ks3CapacitySize struct {
	// 总容量，单位是字节
	TotalSize *string `locationName:"TotalSize" type:"string"`

	// 新增容量，单位是字节
	AddSize *string `locationName:"AddSize" type:"string"`

	// 删除容量，单位是字节
	DelSize *string `locationName:"DelSize" type:"string"`
}

// QueryKs3CapacityRequest generates a request for the QueryKs3Capacity operation.
func (c *BillClient) QueryKs3CapacityRequest(input *QueryKs3CapacityInput) (req *aws.Request, output *QueryKs3CapacityOutput) {
	op := &aws.Operation{
		Name:       "QueryKs3Capacity",
		HTTPMethod: "GET",
		HTTPPath:   "/?Action=QueryKs3Capacity&Service=ks3bill&Version=v1",
	}

	if input == nil {
		input = &QueryKs3CapacityInput{}
	}

	input.DateType = defaultDateType(input.DateType)

	if input.SearchType == nil || aws.ToString(input.SearchType) == "" {
		input.SearchType = aws.String("Bucket")
	}
	if len(input.StorageClasses) == 0 {
		input.StorageClasses = []string{"STANDARD"}
	}

	output = &QueryKs3CapacityOutput{
		Ks3CapacityResult: &Ks3CapacityResult{},
	}
	req = c.newRequest(op, input, output)
	return
}

// QueryKs3Capacity 桶容量详情查询
func (c *BillClient) QueryKs3Capacity(input *QueryKs3CapacityInput) (*QueryKs3CapacityOutput, error) {
	req, out := c.QueryKs3CapacityRequest(input)
	err := req.Send()
	return out, err
}

func (c *BillClient) QueryKs3CapacityWithContext(ctx aws.Context, input *QueryKs3CapacityInput) (*QueryKs3CapacityOutput, error) {
	req, out := c.QueryKs3CapacityRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type QueryKs3TopDataInput struct {
	// 查询用量开始时间，格式 yyyyMMdd，如 20250901
	StartTime *string `location:"querystring" locationName:"StartTime" type:"string" required:"true"`

	// 查询用量结束时间，格式 yyyyMMdd，如 20250902
	EndTime *string `location:"querystring" locationName:"EndTime" type:"string" required:"true"`

	// 支持按天粒度查询，固定值：Day
	DateType *string `location:"querystring" locationName:"DateType" type:"string"`

	// 存储空间名称，最多支持同时查询5个存储桶
	BucketNames []string `location:"querystrings" locationName:"Bucketname" type:"list" required:"true"`

	// 流量统计维度，可选值：Object、Referer、IP、UA、Domain，返回TOP200数据
	Transfers []string `location:"querystrings" locationName:"Transfer" type:"list"`

	// 请求次数统计维度，可选值：Object、Referer、IP、UA、Domain，返回TOP200数据
	Requests []string `location:"querystrings" locationName:"Request" type:"list"`

	// TOP数据来源
	// NetworkDown：外网下行 + 内网下行
	// CDN：CDN回源
	TopDataSource *string `location:"querystring" locationName:"TopDataSource" type:"string"`

	// TOP数据存储类型
	// Standard：标准存储
	// Standard_IA：低频存储
	// Archive：归档存储
	TopDataStorageClasses []string `location:"querystrings" locationName:"TopDataStorageClass" type:"list"`
}

type QueryKs3TopDataOutput struct {
	// 查询结果
	Ks3TopDataResult *Ks3TopDataResult `locationName:"Ks3TopDataResult" type:"structure"`

	// 响应头
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 状态码
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataQueryKs3TopDataOutput `json:"-" xml:"-"`
}

type metadataQueryKs3TopDataOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"Ks3TopDataResult"`
}

type Ks3TopDataResult struct {
	// 响应码
	Code *string `locationName:"Code" type:"string"`

	// 响应信息
	Message *string `locationName:"Message" type:"string"`

	// TOP用量数据
	Data *Ks3TopData `locationName:"Data" type:"structure"`

	// 请求ID
	RequestId *string `locationName:"RequestId" type:"string"`
}

type Ks3TopData struct {
	// 包含一个或多个Bucket的列表
	Buckets []*Ks3TopDataBucket `locationName:"Buckets" type:"list"`
}

type Ks3TopDataBucket struct {
	// Bucket的名称
	Name *string `locationName:"Name" type:"string"`

	// 数据开始时间
	StartTime *string `locationName:"StartTime" type:"string"`

	// 数据结束时间
	EndTime *string `locationName:"EndTime" type:"string"`

	// 流量TOP数据，key 为统计维度（Object、Referer、IP、UA、Domain），value 为该维度下的 TOP 数据项
	Transfer map[string][]Ks3TopItem `locationName:"Transfer" type:"map"`

	// 请求次数TOP数据，key 为统计维度（Object、Referer、IP、UA、Domain），value 为该维度下的 TOP 数据项
	Request map[string][]Ks3TopItem `locationName:"Request" type:"map"`
}

// Ks3TopItem 单条TOP数据项，key 为维度名（object、referer、ip、ua、domain），
// 另含 traffic（流量）或 times（请求次数）
type Ks3TopItem map[string]*string

// QueryKs3TopDataRequest generates a request for the QueryKs3TopData operation.
func (c *BillClient) QueryKs3TopDataRequest(input *QueryKs3TopDataInput) (req *aws.Request, output *QueryKs3TopDataOutput) {
	op := &aws.Operation{
		Name:       "QueryKs3TopData",
		HTTPMethod: "GET",
		HTTPPath:   "/?Action=QueryKs3TopData&Service=ks3bill&Version=v1",
	}

	if input == nil {
		input = &QueryKs3TopDataInput{}
	}

	input.DateType = defaultDateType(input.DateType)

	output = &QueryKs3TopDataOutput{
		Ks3TopDataResult: &Ks3TopDataResult{},
	}
	req = c.newRequest(op, input, output)
	return
}

// QueryKs3TopData TOP用量查询
func (c *BillClient) QueryKs3TopData(input *QueryKs3TopDataInput) (*QueryKs3TopDataOutput, error) {
	req, out := c.QueryKs3TopDataRequest(input)
	err := req.Send()
	return out, err
}

func (c *BillClient) QueryKs3TopDataWithContext(ctx aws.Context, input *QueryKs3TopDataInput) (*QueryKs3TopDataOutput, error) {
	req, out := c.QueryKs3TopDataRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
