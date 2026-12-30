package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
	"io"
	"time"
)

type CreateMultipartUploadInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 应用于对象的预定义 ACL。
	ACL *string `location:"header" locationName:"x-amz-acl" type:"string"`

	// 指定对象标签，如 TagA=A&TagB=B；Key、Value 需先做 URL 编码，无 "=" 时 Value 视为空字符串。
	Tagging *string `location:"header" locationName:"x-amz-tagging" type:"string"`

	// 指定请求/响应链路上的缓存行为。
	CacheControl *string `location:"header" locationName:"Cache-Control" type:"string"`

	// 指定对象的呈现方式（如内联显示或以附件下载）。
	ContentDisposition *string `location:"header" locationName:"Content-Disposition" type:"string"`

	// 指定对象内容的编码方式，以及为得到 Content-Type 头引用的媒体类型所需的解码机制。
	ContentEncoding *string `location:"header" locationName:"Content-Encoding" type:"string"`

	// 对象内容使用的语言（如 zh-CN）。
	ContentLanguage *string `location:"header" locationName:"Content-Language" type:"string"`

	// 描述对象数据格式的标准 MIME 类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 对象不再可被缓存的时间。
	Expires *time.Time `location:"header" locationName:"Expires" type:"timestamp" timestampFormat:"rfc822"`

	// 授予被授权者对对象的完全控制权限。
	GrantFullControl *string `location:"header" locationName:"x-amz-grant-full-control" type:"string"`

	// 允许被授权者读取对象数据及其元数据。
	GrantRead *string `location:"header" locationName:"x-amz-grant-read" type:"string"`

	// 授予被授权者写入对象的权限。
	GrantWrite *string `location:"header" locationName:"x-amz-grant-write" type:"string"`

	// 随对象一起存储的元数据。
	Metadata map[string]*string `location:"headers" locationName:"x-amz-meta-" type:"map"`

	// 指定加密对象时使用的算法（如 AES256、SM4）。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 使用用户指定的密钥进行服务端加密。
	SSECustomerKey *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key" type:"string"`

	// 加密密钥的 128 位 MD5 摘要（按 RFC 1321 计算）。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// 指定用于对象加密的 KMS 密钥 ID。
	SSEKMSKeyID *string `location:"header" locationName:"x-amz-server-side-encryption-aws-kms-key-id" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	// 对象的存储类型，默认为 STANDARD。
	StorageClass *string `location:"header" locationName:"x-amz-storage-class" type:"string"`

	// 对象的重定向地址，以 /、http:// 或 https:// 开头。
	WebsiteRedirectLocation *string `location:"header" locationName:"x-amz-website-redirect-location" type:"string"`

	// 指定是否禁止覆盖同名对象。
	ForbidOverwrite *bool `location:"header" locationName:"x-amz-forbid-overwrite" type:"boolean"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataCreateMultipartUploadInput `json:"-" xml:"-"`
}

type metadataCreateMultipartUploadInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type CreateMultipartUploadOutput struct {
	// 发起分块上传的目标存储桶名称。
	Bucket *string `locationName:"Bucket" type:"string"`

	// 发起分块上传的对象 Key。
	Key *string `type:"string"`

	// 若请求使用用户自持加密密钥进行服务端加密，响应中将包含此头以确认所用的加密算法。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 若请求使用用户自持加密密钥进行服务端加密，响应中将包含此头，用于对用户自持加密密钥进行往返消息完整性校验。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// 若存在，指定用于该对象的 KMS 主加密密钥 ID。
	SSEKMSKeyID *string `location:"header" locationName:"x-amz-server-side-encryption-aws-kms-key-id" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	// 本次发起的分块上传 ID。
	UploadID *string `locationName:"UploadId" type:"string"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	metadataCreateMultipartUploadOutput `json:"-" xml:"-"`
}

type metadataCreateMultipartUploadOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) CreateMultipartUploadRequest(input *CreateMultipartUploadInput) (req *aws.Request, output *CreateMultipartUploadOutput) {
	op := &aws.Operation{
		Name:       "CreateMultipartUpload",
		HTTPMethod: "POST",
		HTTPPath:   "/{Bucket}/{Key+}?uploads",
	}

	if input == nil {
		input = &CreateMultipartUploadInput{}
	}

	req = c.newRequest(op, input, output)
	output = &CreateMultipartUploadOutput{}
	req.Data = output
	return
}

// CreateMultipartUpload 发起分块上传并返回分块上传 ID。
func (c *S3) CreateMultipartUpload(input *CreateMultipartUploadInput) (*CreateMultipartUploadOutput, error) {
	req, out := c.CreateMultipartUploadRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) CreateMultipartUploadWithContext(ctx aws.Context, input *CreateMultipartUploadInput) (*CreateMultipartUploadOutput, error) {
	req, out := c.CreateMultipartUploadRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type UploadPartInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 对象数据。
	Body io.ReadSeeker `type:"blob"`

	// 正在上传的分块编号。
	PartNumber *int64 `location:"querystring" locationName:"partNumber" type:"integer" required:"true"`

	// 分块所属的分块上传 ID。
	UploadID *string `location:"querystring" locationName:"uploadId" type:"string" required:"true"`

	// 对象大小，单位：字节。
	ContentLength *int64 `location:"header" locationName:"Content-Length" type:"integer"`

	// 指定加密对象时使用的算法（如 AES256、SM4）。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 使用用户指定的密钥进行服务端加密，该密钥必须与初始化分块上传请求中指定的密钥相同。
	SSECustomerKey *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key" type:"string"`

	// 加密密钥的 128 位 MD5 摘要（按 RFC 1321 计算）。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 单分块上传的带宽限制，单位：bit。例如 10 * 1024 * 1024 * 8 表示 10MB/s。
	TrafficLimit *int64 `location:"header" locationName:"x-kss-traffic-limit" type:"integer"`

	ContentMD5 *string `location:"header" locationName:"Content-MD5" type:"string"`

	// 分块的 CRC64 校验值。
	ChecksumCRC64ECMA *string `location:"header" locationName:"x-amz-checksum-crc64ecma" type:"string"`

	// 进度回调函数。
	ProgressFn aws.ProgressFunc `location:"function"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataUploadPartInput `json:"-" xml:"-"`
}

type metadataUploadPartInput struct {
	SDKShapeTraits bool `type:"structure" payload:"Body"`
}

type UploadPartOutput struct {
	// 已上传分块的实体标签（ETag）。
	ETag *string `location:"header" locationName:"ETag" type:"string"`

	// 单个分块的 CRC64 校验值。
	ChecksumCRC64ECMA *string `location:"header" locationName:"x-amz-checksum-crc64ecma" type:"string"`

	// 若请求使用用户自持加密密钥进行服务端加密，响应中将包含此头以确认所用的加密算法。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 若请求使用用户自持加密密钥进行服务端加密，响应中将包含此头，用于对用户自持加密密钥进行往返消息完整性校验。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// 若存在，指定用于该对象的 KMS 主加密密钥 ID。
	SSEKMSKeyID *string `location:"header" locationName:"x-amz-server-side-encryption-aws-kms-key-id" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataUploadPartOutput `json:"-" xml:"-"`
}

type metadataUploadPartOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) UploadPartRequest(input *UploadPartInput) (req *aws.Request, output *UploadPartOutput) {
	op := &aws.Operation{
		Name:       "UploadPart",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}/{Key+}",
	}

	if input == nil {
		input = &UploadPartInput{}
	}

	req = c.newRequest(op, input, output)
	if c.Config.CrcCheckEnabled {
		req.Handlers.CheckCrc64.PushBack(CheckUploadCrc64)
	}
	if input.ProgressFn != nil {
		req.ProgressFn = input.ProgressFn
	}
	output = &UploadPartOutput{}
	req.Data = output
	return
}

// UploadPart 上传分块上传中的某个分块。
func (c *S3) UploadPart(input *UploadPartInput) (*UploadPartOutput, error) {
	req, out := c.UploadPartRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) UploadPartWithContext(ctx aws.Context, input *UploadPartInput) (*UploadPartOutput, error) {
	req, out := c.UploadPartRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type UploadPartCopyInput struct {
	// 目标存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 目标对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 复制源存储桶名称。
	SourceBucket *string `location:"uri" locationName:"sourceBucket" type:"string"`

	// 复制源对象 Key。
	SourceKey *string `location:"uri" locationName:"sourceKey" type:"string"`

	// 源存储桶名称和源对象 Key，以斜杠（/）分隔。必须进行 URL 编码。
	CopySource *string `location:"header" locationName:"x-amz-copy-source" type:"string" required:"true"`

	// 正在拷贝的分块编号。
	PartNumber *int64 `location:"querystring" locationName:"partNumber" type:"integer" required:"true"`

	// 分块所属的分块上传 ID。
	UploadID *string `location:"querystring" locationName:"uploadId" type:"string" required:"true"`

	// 当对象的实体标签（ETag）与指定值匹配时才执行拷贝。
	CopySourceIfMatch *string `location:"header" locationName:"x-amz-copy-source-if-match" type:"string"`

	// 当对象在指定时间之后被修改过时才执行拷贝。
	CopySourceIfModifiedSince *time.Time `location:"header" locationName:"x-amz-copy-source-if-modified-since" type:"timestamp" timestampFormat:"rfc822"`

	// 当对象的实体标签（ETag）与指定值不同时才执行拷贝。
	CopySourceIfNoneMatch *string `location:"header" locationName:"x-amz-copy-source-if-none-match" type:"string"`

	// 当对象在指定时间之后未被修改过时才执行拷贝。
	CopySourceIfUnmodifiedSince *time.Time `location:"header" locationName:"x-amz-copy-source-if-unmodified-since" type:"timestamp" timestampFormat:"rfc822"`

	// 从源对象拷贝的字节范围，格式为 bytes=first-last（从 0 开始的字节偏移），如 bytes=0-9 表示前十个字节；仅当源对象大于 5 GB 时支持。
	CopySourceRange *string `location:"header" locationName:"x-amz-copy-source-range" type:"string"`

	// 指定解密源对象时使用的算法（如 AES256）。
	CopySourceSSECustomerAlgorithm *string `location:"header" locationName:"x-amz-copy-source-server-side-encryption-customer-algorithm" type:"string"`

	// 指定用于解密源对象的用户自持加密密钥。该头中提供的密钥必须与创建源对象时使用的密钥一致。
	CopySourceSSECustomerKey *string `location:"header" locationName:"x-amz-copy-source-server-side-encryption-customer-key" type:"string"`

	// 加密密钥的 128 位 MD5 摘要（按 RFC 1321 计算）。
	CopySourceSSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-copy-source-server-side-encryption-customer-key-MD5" type:"string"`

	// 指定加密对象时使用的算法（如 AES256、SM4）。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 使用用户指定的密钥进行服务端加密，该密钥必须与初始化分块上传请求中指定的密钥相同。
	SSECustomerKey *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key" type:"string"`

	// 加密密钥的 128 位 MD5 摘要（按 RFC 1321 计算）。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataUploadPartCopyInput `json:"-" xml:"-"`
}

type metadataUploadPartCopyInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type CopyPartResult struct {
	// 分块的实体标签（ETag）。
	ETag *string `type:"string"`

	// 分块最后修改时间。
	LastModified *time.Time `type:"timestamp" timestampFormat:"iso8601"`

	// 单个分块的 CRC64 校验值。
	ChecksumCRC64ECMA *string `type:"string"`

	metadataCopyPartResult `json:"-" xml:"-"`
}

type metadataCopyPartResult struct {
	SDKShapeTraits bool `type:"structure"`
}

type UploadPartCopyOutput struct {
	CopyPartResult *CopyPartResult `type:"structure"`

	// 若请求使用用户自持加密密钥进行服务端加密，响应中将包含此头以确认所用的加密算法。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 若请求使用用户自持加密密钥进行服务端加密，响应中将包含此头，用于对用户自持加密密钥进行往返消息完整性校验。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// 若存在，指定用于该对象的 KMS 主加密密钥 ID。
	SSEKMSKeyID *string `location:"header" locationName:"x-amz-server-side-encryption-aws-kms-key-id" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataUploadPartCopyOutput `json:"-" xml:"-"`
}

type metadataUploadPartCopyOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"CopyPartResult"`
}

func (c *S3) UploadPartCopyRequest(input *UploadPartCopyInput) (req *aws.Request, output *UploadPartCopyOutput) {
	op := &aws.Operation{
		Name:       "UploadPartCopy",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}/{Key+}",
	}

	if input == nil {
		input = &UploadPartCopyInput{}
	}

	// 未指定 CopySource 时，由源存储桶和源对象 Key 构建。
	if input.CopySource == nil {
		input.CopySource = aws.String(BuildCopySource(input.SourceBucket, input.SourceKey))
	}
	req = c.newRequest(op, input, output)
	output = &UploadPartCopyOutput{}
	req.Data = output
	return
}

// UploadPartCopy 以现有对象为数据源，通过拷贝数据上传分块。
func (c *S3) UploadPartCopy(input *UploadPartCopyInput) (*UploadPartCopyOutput, error) {
	req, out := c.UploadPartCopyRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) UploadPartCopyWithContext(ctx aws.Context, input *UploadPartCopyInput) (*UploadPartCopyOutput, error) {
	req, out := c.UploadPartCopyRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type CompleteMultipartUploadInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	MultipartUpload *CompletedMultipartUpload `locationName:"CompleteMultipartUpload" type:"structure"`

	// 分块所属的分块上传 ID。
	UploadID *string `location:"querystring" locationName:"uploadId" type:"string" required:"true"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 指定是否禁止覆盖同名对象。
	ForbidOverwrite *bool `location:"header" locationName:"x-amz-forbid-overwrite" type:"boolean"`

	// ETag 列表，多个以逗号分隔；与 KS3 上的 ETag 比较，相同则上传成功，否则返回 412 Precondition Failed，多个 ETag 只要有一个匹配即可。
	IfMatch *string `location:"header" locationName:"If-Match" type:"string"`

	// ETag 列表，多个以逗号分隔；与 KS3 上的 ETag 比较，不同则上传成功，否则返回 412 Precondition Failed，多个 ETag 需与所有 ETag 均不同。
	IfNoneMatch *string `location:"header" locationName:"If-None-Match" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataCompleteMultipartUploadInput `json:"-" xml:"-"`
}

type metadataCompleteMultipartUploadInput struct {
	SDKShapeTraits bool `type:"structure" payload:"MultipartUpload"`
}

type CompletedMultipartUpload struct {
	Parts []*CompletedPart `locationName:"Part" type:"list" flattened:"true"`

	metadataCompletedMultipartUpload `json:"-" xml:"-"`
}

type metadataCompletedMultipartUpload struct {
	SDKShapeTraits bool `type:"structure"`
}

type CompletedPart struct {
	// 上传分块时返回的实体标签（ETag）。
	ETag *string `type:"string"`

	// 标识分块的分块编号。
	PartNumber *int64 `type:"integer"`

	// 单个分块的 CRC64 校验值。
	ChecksumCRC64ECMA *string `type:"string"`

	metadataCompletedPart `json:"-" xml:"-"`
}

type metadataCompletedPart struct {
	SDKShapeTraits bool `type:"structure"`
}

type CompleteMultipartUploadOutput struct {
	// 存储桶名称。
	Bucket *string `type:"string"`

	// 对象的实体标签（ETag）。
	ETag *string `type:"string"`

	// 若配置了对象过期，将包含过期日期（expiry-date）和经过 URL 编码的规则 ID（rule-id）。
	Expiration *string `location:"header" locationName:"x-amz-expiration" type:"string"`

	// 对象 Key。
	Key *string `type:"string"`

	Location *string `type:"string"`

	ChecksumCRC64ECMA *string `type:"string"`

	// 若存在，指定用于该对象的 KMS 主加密密钥 ID。
	SSEKMSKeyID *string `location:"header" locationName:"x-amz-server-side-encryption-aws-kms-key-id" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	// 若请求使用用户自持加密密钥进行服务端加密，响应中将包含此头以确认所用的加密算法。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 若请求使用用户自持加密密钥进行服务端加密，响应中将包含此头，用于对用户自持加密密钥进行往返消息完整性校验。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataCompleteMultipartUploadOutput `json:"-" xml:"-"`
}

type metadataCompleteMultipartUploadOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) CompleteMultipartUploadRequest(input *CompleteMultipartUploadInput) (req *aws.Request, output *CompleteMultipartUploadOutput) {
	op := &aws.Operation{
		Name:       "CompleteMultipartUpload",
		HTTPMethod: "POST",
		HTTPPath:   "/{Bucket}/{Key+}",
	}

	if input == nil {
		input = &CompleteMultipartUploadInput{}
	}

	req = c.newRequest(op, input, output)
	output = &CompleteMultipartUploadOutput{}
	req.Data = output
	return
}

// CompleteMultipartUpload 通过合并已上传的分块完成分块上传。
func (c *S3) CompleteMultipartUpload(input *CompleteMultipartUploadInput) (*CompleteMultipartUploadOutput, error) {
	req, out := c.CompleteMultipartUploadRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) CompleteMultipartUploadWithContext(ctx aws.Context, input *CompleteMultipartUploadInput) (*CompleteMultipartUploadOutput, error) {
	req, out := c.CompleteMultipartUploadRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type ListMultipartUploadsInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 用于对对象 Key 进行分组的字符。
	Delimiter *string `location:"querystring" locationName:"delimiter" type:"string"`

	// 要求 KS3 服务器对响应结果中的对象 Key 进行编码。
	EncodingType *string `location:"querystring" locationName:"encoding-type" type:"string"`

	// 与 upload-id-marker 配合使用，指定从哪个分块上传之后开始列举。
	KeyMarker *string `location:"querystring" locationName:"key-marker" type:"string"`

	// 设置响应体返回的分块上传数量上限，取值范围 1-1000，1000 为单次响应可返回的最大数量。
	MaxUploads *int64 `location:"querystring" locationName:"max-uploads" type:"integer"`

	// 仅列举 Key 以指定前缀开头的进行中的分块上传。
	Prefix *string `location:"querystring" locationName:"prefix" type:"string"`

	// 与 key-marker 配合使用，指定从哪个分块上传之后开始列举；未指定 key-marker 时忽略。
	UploadIDMarker *string `location:"querystring" locationName:"upload-id-marker" type:"string"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataListMultipartUploadsInput `json:"-" xml:"-"`
}

type metadataListMultipartUploadsInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type Initiator struct {
	// 主体的名称。
	DisplayName *string `type:"string"`

	// 创建者的用户 ID。
	ID *string `type:"string"`

	metadataInitiator `json:"-" xml:"-"`
}

type metadataInitiator struct {
	SDKShapeTraits bool `type:"structure"`
}

type MultipartUpload struct {
	// 分块上传的发起时间。
	Initiated *time.Time `type:"timestamp" timestampFormat:"iso8601"`

	// 标识分块上传的发起者。
	Initiator *Initiator `type:"structure"`

	// 发起分块上传的对象 Key。
	Key *string `type:"string"`

	Owner *Owner `type:"structure"`

	// 用于存储对象的存储类型。
	StorageClass *string `type:"string"`

	// 标识分块上传的分块上传 ID。
	UploadID *string `locationName:"UploadId" type:"string"`

	metadataMultipartUpload `json:"-" xml:"-"`
}

type metadataMultipartUpload struct {
	SDKShapeTraits bool `type:"structure"`
}

type ListMultipartUploadsOutput struct {
	// 发起分块上传的目标存储桶名称。
	Bucket *string `type:"string"`

	CommonPrefixes []*CommonPrefix `type:"list" flattened:"true"`

	Delimiter *string `type:"string"`

	// 服务端对响应中的对象 Key 进行编码时使用的编码方式。
	EncodingType *string `type:"string"`

	// 表示返回的分块上传列表是否被截断，当分块上传数量超过允许或 max-uploads 指定的上限时发生截断。
	IsTruncated *bool `type:"boolean"`

	// 列举起始位置所在的 Key。
	KeyMarker *string `type:"string"`

	// 响应中最多可包含的分块上传数量。
	MaxUploads *int64 `type:"integer"`

	// 列表被截断时，指定后续请求中 key-marker 请求参数应使用的值。
	NextKeyMarker *string `type:"string"`

	// 列表被截断时，指定后续请求中 upload-id-marker 请求参数应使用的值。
	NextUploadIDMarker *string `locationName:"NextUploadIdMarker" type:"string"`

	// 请求中指定的前缀，结果仅包含以该前缀开头的 Key。
	Prefix *string `type:"string"`

	// 列举开始位置对应的分块上传 ID。
	UploadIDMarker *string `locationName:"UploadIdMarker" type:"string"`

	Uploads []*MultipartUpload `locationName:"Upload" type:"list" flattened:"true"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataListMultipartUploadsOutput `json:"-" xml:"-"`
}

type metadataListMultipartUploadsOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) ListMultipartUploadsRequest(input *ListMultipartUploadsInput) (req *aws.Request, output *ListMultipartUploadsOutput) {
	op := &aws.Operation{
		Name:       "ListMultipartUploads",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?uploads",
		Paginator: &aws.Paginator{
			InputTokens:     []string{"KeyMarker", "UploadIdMarker"},
			OutputTokens:    []string{"NextKeyMarker", "NextUploadIdMarker"},
			LimitToken:      "MaxUploads",
			TruncationToken: "IsTruncated",
		},
	}

	if input == nil {
		input = &ListMultipartUploadsInput{}
	}

	req = c.newRequest(op, input, output)
	output = &ListMultipartUploadsOutput{}
	req.Data = output
	return
}

// ListMultipartUploads 列举进行中的分块上传。
func (c *S3) ListMultipartUploads(input *ListMultipartUploadsInput) (*ListMultipartUploadsOutput, error) {
	req, out := c.ListMultipartUploadsRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) ListMultipartUploadsWithContext(ctx aws.Context, input *ListMultipartUploadsInput) (*ListMultipartUploadsOutput, error) {
	req, out := c.ListMultipartUploadsRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

func (c *S3) ListMultipartUploadsPages(input *ListMultipartUploadsInput, fn func(p *ListMultipartUploadsOutput, lastPage bool) (shouldContinue bool)) error {
	page, _ := c.ListMultipartUploadsRequest(input)
	return page.EachPage(func(p interface{}, lastPage bool) bool {
		return fn(p.(*ListMultipartUploadsOutput), lastPage)
	})
}

type ListPartsInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 分块所属的分块上传 ID。
	UploadID *string `location:"querystring" locationName:"uploadId" type:"string" required:"true"`

	// 设置返回的分块数量上限。
	MaxParts *int64 `location:"querystring" locationName:"max-parts" type:"integer"`

	// 指定从哪个分块之后开始列举，仅列举分块编号更大的分块。
	PartNumberMarker *int64 `location:"querystring" locationName:"part-number-marker" type:"integer"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataListPartsInput `json:"-" xml:"-"`
}

type metadataListPartsInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type Part struct {
	// 上传分块时返回的实体标签（ETag）。
	ETag *string `type:"string"`

	// 分块的上传时间。
	LastModified *time.Time `type:"timestamp" timestampFormat:"iso8601"`

	// 标识分块的分块编号。
	PartNumber *int64 `type:"integer"`

	// 已上传分块数据的大小。
	Size *int64 `type:"integer"`

	metadataPart `json:"-" xml:"-"`
}

type metadataPart struct {
	SDKShapeTraits bool `type:"structure"`
}

type ListPartsOutput struct {
	// 发起分块上传的目标存储桶名称。
	Bucket *string `type:"string"`

	// 标识分块上传的发起者。
	Initiator *Initiator `type:"structure"`

	// 表示返回的分块列表是否被截断。
	IsTruncated *bool `type:"boolean"`

	// 发起分块上传的对象 Key。
	Key *string `type:"string"`

	// 响应中允许返回的最大分块数量。
	MaxParts *int64 `type:"integer"`

	// 列表被截断时，指定列表中最后一个分块，以及后续请求中 part-number-marker 参数应使用的值。
	NextPartNumberMarker *int64 `type:"integer"`

	Owner *Owner `type:"structure"`

	// 列举起始位置所在的分块编号。
	PartNumberMarker *int64 `type:"integer"`

	Parts []*Part `locationName:"Part" type:"list" flattened:"true"`

	// 用于存储对象的存储类型。
	StorageClass *string `type:"string"`

	// 分块所属的分块上传 ID。
	UploadID *string `locationName:"UploadId" type:"string"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataListPartsOutput `json:"-" xml:"-"`
}

type metadataListPartsOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) ListPartsRequest(input *ListPartsInput) (req *aws.Request, output *ListPartsOutput) {
	op := &aws.Operation{
		Name:       "ListParts",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}/{Key+}",
		Paginator: &aws.Paginator{
			InputTokens:     []string{"PartNumberMarker"},
			OutputTokens:    []string{"NextPartNumberMarker"},
			LimitToken:      "MaxParts",
			TruncationToken: "IsTruncated",
		},
	}

	if input == nil {
		input = &ListPartsInput{}
	}

	req = c.newRequest(op, input, output)
	output = &ListPartsOutput{}
	req.Data = output
	return
}

// ListParts 列举指定分块上传中已上传的分块。
func (c *S3) ListParts(input *ListPartsInput) (*ListPartsOutput, error) {
	req, out := c.ListPartsRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) ListPartsWithContext(ctx aws.Context, input *ListPartsInput) (*ListPartsOutput, error) {
	req, out := c.ListPartsRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

func (c *S3) ListPartsPages(input *ListPartsInput, fn func(p *ListPartsOutput, lastPage bool) (shouldContinue bool)) error {
	page, _ := c.ListPartsRequest(input)
	return page.EachPage(func(p interface{}, lastPage bool) bool {
		return fn(p.(*ListPartsOutput), lastPage)
	})
}

type AbortMultipartUploadInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 标识要中止的分块上传的分块上传 ID。
	UploadID *string `location:"querystring" locationName:"uploadId" type:"string" required:"true"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataAbortMultipartUploadInput `json:"-" xml:"-"`
}

type metadataAbortMultipartUploadInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type AbortMultipartUploadOutput struct {
	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataAbortMultipartUploadOutput `json:"-" xml:"-"`
}

type metadataAbortMultipartUploadOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) AbortMultipartUploadRequest(input *AbortMultipartUploadInput) (req *aws.Request, output *AbortMultipartUploadOutput) {
	op := &aws.Operation{
		Name:       "AbortMultipartUpload",
		HTTPMethod: "DELETE",
		HTTPPath:   "/{Bucket}/{Key+}",
	}

	if input == nil {
		input = &AbortMultipartUploadInput{}
	}

	req = c.newRequest(op, input, output)
	output = &AbortMultipartUploadOutput{}
	req.Data = output
	return
}

// AbortMultipartUpload 中止分块上传。
func (c *S3) AbortMultipartUpload(input *AbortMultipartUploadInput) (*AbortMultipartUploadOutput, error) {
	req, out := c.AbortMultipartUploadRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) AbortMultipartUploadWithContext(ctx aws.Context, input *AbortMultipartUploadInput) (*AbortMultipartUploadOutput, error) {
	req, out := c.AbortMultipartUploadRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
