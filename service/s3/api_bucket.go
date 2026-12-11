package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/aws/awserr"
	"io"
	"regexp"
	"time"
)

type CreateBucketInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 预定义 ACL，取值 private/public-read/public-read-write。
	ACL *string `location:"header" locationName:"x-amz-acl" type:"string"`

	// 项目 ID。
	ProjectId *string `location:"uri" locationName:"ProjectId" type:"string"`

	// 桶配置。
	CreateBucketConfiguration *CreateBucketConfiguration `locationName:"CreateBucketConfiguration" type:"structure" xmlURI:"http://s3.amazonaws.com/doc/2006-03-01/"`

	// 授予被授权者对桶的完全控制权限。
	GrantFullControl *string `location:"header" locationName:"x-amz-grant-full-control" type:"string"`

	// 授予被授权者列举桶内对象的权限。
	GrantRead *string `location:"header" locationName:"x-amz-grant-read" type:"string"`

	// 授予被授权者创建、覆盖、删除桶内对象的权限。
	GrantWrite *string `location:"header" locationName:"x-amz-grant-write" type:"string"`

	// 请求内容类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 桶类型，取值 NORMAL/IA/ARCHIVE/COLD_ARCHIVE。
	BucketType *string `location:"header" locationName:"x-amz-bucket-type" type:"string"`

	// 桶访问类型，取值 NORMAL/FREQUENTLIST。
	BucketVisitType *string `location:"header" locationName:"x-amz-bucket-visit-type" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	MetadataCreateBucketInput `json:"-" xml:"-"`
}

type MetadataCreateBucketInput struct {
	SDKShapeTraits bool `type:"structure" payload:"CreateBucketConfiguration"`
}

// CreateBucketConfiguration 创建桶时的配置。
type CreateBucketConfiguration struct {
	// 桶所在区域，如 BEIJING，不指定时默认与请求域名所在区域一致。
	LocationConstraint *string `type:"string"`

	// 桶的数据冗余类型，默认 LRS。
	// 取值：LRS（本地冗余）、ZRS（同城冗余）。
	DataRedundancyType *string `type:"string"`

	metadataCreateBucketConfiguration `json:"-" xml:"-"`
}

type metadataCreateBucketConfiguration struct {
	SDKShapeTraits bool `type:"structure"`
}

type CreateBucketOutput struct {
	// 桶的 Location 响应头。
	Location *string `location:"header" locationName:"Location" type:"string"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataCreateBucketOutput `json:"-" xml:"-"`
}

type metadataCreateBucketOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) CreateBucketRequest(input *CreateBucketInput) (req *aws.Request, output *CreateBucketOutput) {
	var op *aws.Operation
	if input.ProjectId == nil {
		op = &aws.Operation{
			Name:       "CreateBucket",
			HTTPMethod: "PUT",
			HTTPPath:   "/{Bucket}",
		}
	} else {
		op = &aws.Operation{
			Name:       "CreateBucket",
			HTTPMethod: "PUT",
			HTTPPath:   "/{Bucket}?projectId=" + *input.ProjectId,
		}
	}

	if input == nil {
		input = &CreateBucketInput{}
	}

	req = c.newRequest(op, input, output)
	output = &CreateBucketOutput{}
	req.Data = output
	return
}

// CreateBucket 创建桶。
func (c *S3) CreateBucket(input *CreateBucketInput) (*CreateBucketOutput, error) {
	req, out := c.CreateBucketRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) CreateBucketWithContext(ctx aws.Context, input *CreateBucketInput) (*CreateBucketOutput, error) {
	req, out := c.CreateBucketRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetBucketLocationInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 请求内容类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataGetBucketLocationInput `json:"-" xml:"-"`
}

type metadataGetBucketLocationInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type GetBucketLocationOutput struct {
	// 桶所在区域，如 BEIJING。
	LocationConstraint *string `type:"string"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketLocationOutput `json:"-" xml:"-"`
}

type metadataGetBucketLocationOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

var reBucketLocation = regexp.MustCompile(`>([^<>]+)<\/LocationConstraint`)

// buildGetBucketLocation 解析 GetBucketLocation 响应体中的 LocationConstraint 元素。
func buildGetBucketLocation(r *aws.Request) {
	if r.DataFilled() {
		out := r.Data.(*GetBucketLocationOutput)
		b, err := io.ReadAll(r.HTTPResponse.Body)
		if err != nil {
			r.Error = awserr.New("Unmarshal",
				"failed reading response body", err)
			return
		}
		match := reBucketLocation.FindSubmatch(b)
		if len(match) > 1 {
			loc := string(match[1])
			out.LocationConstraint = aws.String(loc)
		}
	}
}

func (c *S3) GetBucketLocationRequest(input *GetBucketLocationInput) (req *aws.Request, output *GetBucketLocationOutput) {
	op := &aws.Operation{
		Name:       "GetBucketLocation",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?location",
	}

	if input == nil {
		input = &GetBucketLocationInput{}
	}

	req = c.newRequest(op, input, output)
	req.Handlers.Unmarshal.PushFront(buildGetBucketLocation)
	output = &GetBucketLocationOutput{}
	req.Data = output
	return
}

// GetBucketLocation 返回桶所在地域。
func (c *S3) GetBucketLocation(input *GetBucketLocationInput) (*GetBucketLocationOutput, error) {
	req, out := c.GetBucketLocationRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketLocationWithContext(ctx aws.Context, input *GetBucketLocationInput) (*GetBucketLocationOutput, error) {
	req, out := c.GetBucketLocationRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type HeadBucketInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 请求内容类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataHeadBucketInput `json:"-" xml:"-"`
}

type metadataHeadBucketInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type HeadBucketOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataHeadBucketOutput `json:"-" xml:"-"`
}

type metadataHeadBucketOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) HeadBucketRequest(input *HeadBucketInput) (req *aws.Request, output *HeadBucketOutput) {
	op := &aws.Operation{
		Name:       "HeadBucket",
		HTTPMethod: "HEAD",
		HTTPPath:   "/{Bucket}",
	}

	if input == nil {
		input = &HeadBucketInput{}
	}

	req = c.newRequest(op, input, output)
	output = &HeadBucketOutput{}
	req.Data = output
	return
}

// HeadBucket 判断桶是否存在以及是否有访问权限。
func (c *S3) HeadBucket(input *HeadBucketInput) (*HeadBucketOutput, error) {
	req, out := c.HeadBucketRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) HeadBucketWithContext(ctx aws.Context, input *HeadBucketInput) (*HeadBucketOutput, error) {
	req, out := c.HeadBucketRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// HeadBucketExist 检查桶是否存在。
func (c *S3) HeadBucketExist(bucket string) (bool, error) {
	var err error
	req, _ := c.HeadBucketRequest(&HeadBucketInput{
		Bucket: aws.String(bucket),
	})
	err = req.Send()
	if err == nil && req.HTTPResponse.StatusCode == 200 {
		return true, nil
	}
	return false, err
}

func (c *S3) HeadBucketExistWithContext(ctx aws.Context, bucket string) (bool, error) {
	var err error
	req, _ := c.HeadBucketRequest(&HeadBucketInput{
		Bucket: aws.String(bucket),
	})
	req.SetContext(ctx)
	err = req.Send()
	if err == nil && req.HTTPResponse.StatusCode == 200 {
		return true, nil
	}
	return false, err
}

type ListObjectsInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对对象 Key 进行分组的字符。
	Delimiter *string `location:"querystring" locationName:"delimiter" type:"string"`

	// 对返回内容进行编码的编码类型，可选值：url。
	EncodingType *string `location:"querystring" locationName:"encoding-type" type:"string"`

	// 指定从哪个对象 Key 开始列举。
	Marker *string `location:"querystring" locationName:"marker" type:"string"`

	// 单次返回的最大 Key 数量。
	MaxKeys *int64 `location:"querystring" locationName:"max-keys" type:"integer"`

	// 限定返回以该前缀开头的 Key。
	Prefix *string `location:"querystring" locationName:"prefix" type:"string"`

	// 请求内容类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataListObjectsInput `json:"-" xml:"-"`
}

type metadataListObjectsInput struct {
	SDKShapeTraits bool `type:"structure"`
}

// Object 对象元数据。
type Object struct {
	// 对象的实体标签（ETag），上传对象时生成，用于标识对象内容。
	ETag *string `type:"string"`

	// 对象 Key。
	Key *string `type:"string"`

	// 对象最后被修改的时间。
	LastModified *time.Time `type:"timestamp" timestampFormat:"iso8601"`

	// 最后访问时间。
	LastAccess *time.Time `type:"timestamp" timestampFormat:"iso8601"`

	// 对象所有者信息。
	Owner *Owner `type:"structure"`

	// 对象大小，单位：字节。
	Size *int64 `type:"integer"`

	// 对象的存储类型。
	StorageClass *string `type:"string"`

	// 对象的冗余类型。
	Redundancy *string `type:"string"`

	// 对象类型，取值 Normal（普通对象）、Multipart（分片上传合并的对象）。
	Type *string `type:"string"`

	metadataObject `json:"-" xml:"-"`
}

type metadataObject struct {
	SDKShapeTraits bool `type:"structure"`
}

// CommonPrefix 公共前缀。
type CommonPrefix struct {
	// 公共前缀。
	Prefix *string `type:"string"`

	metadataCommonPrefix `json:"-" xml:"-"`
}

type metadataCommonPrefix struct {
	SDKShapeTraits bool `type:"structure"`
}

type ListObjectsOutput struct {
	// 分组后的公共前缀列表。
	CommonPrefixes []*CommonPrefix `type:"list" flattened:"true"`

	// 返回的对象元数据列表。
	Contents []*Object `type:"list" flattened:"true"`

	// 对对象 Key 进行分组的字符。
	Delimiter *string `type:"string"`

	// 响应结果的编码类型。
	EncodingType *string `type:"string"`

	// 返回结果是否被截断：true 表示未全部返回，false 表示已全部返回。
	IsTruncated *bool `type:"boolean"`

	// 起始 Key。
	Marker *string `type:"string"`

	// 返回的最大 Key 数量。
	MaxKeys *int64 `type:"integer"`

	// 存储桶名称。
	Name *string `type:"string"`

	// 下一页的起始 Key，仅在结果被截断且指定了 delimiter 时返回。
	NextMarker *string `type:"string"`

	// 对象 Key 前缀。
	Prefix *string `type:"string"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataListObjectsOutput `json:"-" xml:"-"`
}

type metadataListObjectsOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) ListObjectsRequest(input *ListObjectsInput) (req *aws.Request, output *ListObjectsOutput) {
	op := &aws.Operation{
		Name:       "ListObjects",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}",
		Paginator: &aws.Paginator{
			InputTokens:     []string{"Marker"},
			OutputTokens:    []string{"NextMarker || Contents[-1].Key"},
			LimitToken:      "MaxKeys",
			TruncationToken: "IsTruncated",
		},
	}

	if input == nil {
		input = &ListObjectsInput{}
	}

	req = c.newRequest(op, input, output)
	output = &ListObjectsOutput{}
	req.Data = output
	return
}

// ListObjects 列举桶中的对象，单次最多 1000 个，支持按条件筛选返回子集。
func (c *S3) ListObjects(input *ListObjectsInput) (*ListObjectsOutput, error) {
	req, out := c.ListObjectsRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) ListObjectsWithContext(ctx aws.Context, input *ListObjectsInput) (*ListObjectsOutput, error) {
	req, out := c.ListObjectsRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// ListObjectsPages 分页列举对象，每页回调一次。
func (c *S3) ListObjectsPages(input *ListObjectsInput, fn func(p *ListObjectsOutput, lastPage bool) (shouldContinue bool)) error {
	page, _ := c.ListObjectsRequest(input)
	return page.EachPage(func(p interface{}, lastPage bool) bool {
		return fn(p.(*ListObjectsOutput), lastPage)
	})
}

type ListObjectsV2Input struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 分页令牌，取值为上次响应返回的 NextContinuationToken，并非真实对象 Key。
	ContinuationToken *string `location:"querystring" locationName:"continuation-token" type:"string"`

	// 对对象 Key 进行分组的字符，相邻两个该字符之间的对象 Key 归为一组 CommonPrefixes。
	Delimiter *string `location:"querystring" locationName:"delimiter" type:"string"`

	// 对返回的内容进行编码的编码类型。可选值：url。
	EncodingType *string `location:"querystring" locationName:"encoding-type" type:"string"`

	// 指定响应结果中是否包含所有者信息。true 表示包含，false 表示不包含。
	FetchOwner *bool `location:"querystring" locationName:"fetch-owner" type:"boolean"`

	// 指定返回对象的最大个数。取值范围：[1,1000]，默认值：1000。
	MaxKeys *int64 `location:"querystring" locationName:"max-keys" type:"integer"`

	// 指定返回对象 Key 的前缀。
	Prefix *string `location:"querystring" locationName:"prefix" type:"string"`

	// 从指定对象之后开始列举，返回结果不包含该 Key。
	StartAfter *string `location:"querystring" locationName:"start-after" type:"string"`

	// 请求的内容类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataListObjectsV2Input `json:"-" xml:"-"`
}

type metadataListObjectsV2Input struct {
	SDKShapeTraits bool `type:"structure"`
}

type ListObjectsV2Output struct {
	// 指定 delimiter 时返回，包含 prefix 与下一个 delimiter 之间的对象 Key。
	CommonPrefixes []*CommonPrefix `type:"list" flattened:"true"`

	// 对象的元数据信息列表。
	Contents []*Object `type:"list" flattened:"true"`

	// 请求指定 continuation-token 时原样返回。
	ContinuationToken *string `type:"string"`

	// 对对象 Key 进行分组的字符。
	Delimiter *string `type:"string"`

	// 响应结果的编码类型。指定后，Delimiter、Key、Prefix、StartAfter 会被编码。
	EncodingType *string `type:"string"`

	// 返回结果是否被截断：true 表示未全部返回，false 表示已全部返回。
	IsTruncated *bool `type:"boolean"`

	// 返回的对象个数。KeyCount 小于等于 MaxKeys；指定 delimiter 时，为 Key 与 CommonPrefixes 之和。
	KeyCount *int64 `type:"integer"`

	// 响应体中返回的记录数的最大值。
	MaxKeys *int64 `type:"integer"`

	// 存储桶名称。
	Name *string `type:"string"`

	// 结果被截断时返回，作为下一次请求的 ContinuationToken 以继续列举。
	NextContinuationToken *string `type:"string"`

	// 指定的对象 Key 前缀。
	Prefix *string `type:"string"`

	// 请求指定 start-after 时原样返回。
	StartAfter *string `type:"string"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataListObjectsV2Output `json:"-" xml:"-"`
}

type metadataListObjectsV2Output struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) ListObjectsV2Request(input *ListObjectsV2Input) (req *aws.Request, output *ListObjectsV2Output) {
	op := &aws.Operation{
		Name:       "ListObjectsV2",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?list-type=2",
		Paginator: &aws.Paginator{
			InputTokens:     []string{"ContinuationToken"},
			OutputTokens:    []string{"NextContinuationToken"},
			LimitToken:      "MaxKeys",
			TruncationToken: "IsTruncated",
		},
	}

	if input == nil {
		input = &ListObjectsV2Input{}
	}

	req = c.newRequest(op, input, output)
	output = &ListObjectsV2Output{}
	req.Data = output
	return
}

// ListObjectsV2 列举桶中的对象，单次最多 1000 个。
func (c *S3) ListObjectsV2(input *ListObjectsV2Input) (*ListObjectsV2Output, error) {
	req, out := c.ListObjectsV2Request(input)
	err := req.Send()
	return out, err
}

func (c *S3) ListObjectsV2WithContext(ctx aws.Context, input *ListObjectsV2Input) (*ListObjectsV2Output, error) {
	req, out := c.ListObjectsV2Request(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// ListObjectsV2Pages 列出存储桶中的对象，支持分页回调。
func (c *S3) ListObjectsV2Pages(input *ListObjectsV2Input, fn func(p *ListObjectsV2Output, lastPage bool) (shouldContinue bool)) error {
	page, _ := c.ListObjectsV2Request(input)
	return page.EachPage(func(p interface{}, lastPage bool) bool {
		return fn(p.(*ListObjectsV2Output), lastPage)
	})
}

type DeleteBucketInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 请求内容类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataDeleteBucketInput `json:"-" xml:"-"`
}

type metadataDeleteBucketInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type DeleteBucketOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataDeleteBucketOutput `json:"-" xml:"-"`
}

type metadataDeleteBucketOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) DeleteBucketRequest(input *DeleteBucketInput) (req *aws.Request, output *DeleteBucketOutput) {
	op := &aws.Operation{
		Name:       "DeleteBucket",
		HTTPMethod: "DELETE",
		HTTPPath:   "/{Bucket}",
	}

	if input == nil {
		input = &DeleteBucketInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteBucketOutput{}
	req.Data = output
	return
}

// DeleteBucket 删除桶。
func (c *S3) DeleteBucket(input *DeleteBucketInput) (*DeleteBucketOutput, error) {
	req, out := c.DeleteBucketRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) DeleteBucketWithContext(ctx aws.Context, input *DeleteBucketInput) (*DeleteBucketOutput, error) {
	req, out := c.DeleteBucketRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
