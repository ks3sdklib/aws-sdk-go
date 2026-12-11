package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
	"io"
	"net/url"
	"time"
)

type PutObjectInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 对象数据。
	Body io.ReadSeeker `type:"blob"`

	// 应用于对象的预定义 ACL。
	ACL *string `location:"header" locationName:"x-amz-acl" type:"string"`

	// 指定请求/响应链路上的缓存行为。
	CacheControl *string `location:"header" locationName:"Cache-Control" type:"string"`

	// 指定对象的呈现方式（如内联显示或以附件下载）。
	ContentDisposition *string `location:"header" locationName:"Content-Disposition" type:"string"`

	// 指定对象内容的编码方式（如 gzip），客户端需据此解码以还原媒体类型。
	ContentEncoding *string `location:"header" locationName:"Content-Encoding" type:"string"`

	// 对象内容使用的语言（如 zh-CN）。
	ContentLanguage *string `location:"header" locationName:"Content-Language" type:"string"`

	// 对象大小，单位：字节。
	ContentLength *int64 `location:"header" locationName:"Content-Length" type:"integer"`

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

	// 指定对象标签，如 TagA=A&TagB=B；Key、Value 需先做 URL 编码，无 "=" 时 Value 视为空字符串。
	Tagging *string `location:"header" locationName:"x-amz-tagging" type:"string"`

	// 指定是否禁止覆盖同名对象。
	ForbidOverwrite *bool `location:"header" locationName:"x-amz-forbid-overwrite" type:"boolean"`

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

	ContentMaxLength *int64 `location:"header" locationName:"x-amz-content-maxlength" type:"integer"`

	CallbackUrl *string `location:"header" locationName:"x-kss-callbackurl" type:"string"`

	CallbackBody *string `location:"header" locationName:"x-kss-callbackbody" type:"string"`

	// 单次请求的带宽限制，单位：bit。例如 10 * 1024 * 1024 * 8 表示 10MB/s。
	TrafficLimit *int64 `location:"header" locationName:"x-kss-traffic-limit" type:"integer"`

	ContentMD5 *string `location:"header" locationName:"Content-MD5" type:"string"`

	// 对象的 CRC64 校验值。
	ChecksumCRC64ECMA *string `location:"header" locationName:"x-amz-checksum-crc64ecma" type:"string"`

	// ETag 列表，多个以逗号分隔；与 KS3 上的 ETag 匹配（任一匹配即可）才上传成功，否则返回 412 Precondition Failed。
	IfMatch *string `location:"header" locationName:"If-Match" type:"string"`

	// ETag 列表，多个以逗号分隔；与 KS3 上的 ETag 均不同才上传成功，否则返回 412 Precondition Failed。
	IfNoneMatch *string `location:"header" locationName:"If-None-Match" type:"string"`

	// 进度回调函数。
	ProgressFn aws.ProgressFunc `location:"function"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutObjectInput `json:"-" xml:"-"`
}

type metadataPutObjectInput struct {
	SDKShapeTraits bool `type:"structure" payload:"Body"`
}

type PutObjectOutput struct {
	// 已上传对象的实体标签（ETag）。
	ETag *string `location:"header" locationName:"ETag" type:"string"`

	// 若配置了对象过期，将包含过期时间（expiry-date）和规则 ID（rule-id）。rule-id 的值经过 URL 编码。
	Expiration *string `location:"header" locationName:"x-amz-expiration" type:"string"`

	// 若请求了使用客户提供加密密钥的服务端加密，响应将包含此头，用以确认所使用的加密算法。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 若请求了使用客户提供加密密钥的服务端加密，响应将包含此头，用于对客户提供的加密密钥进行往返消息完整性校验。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// 若存在，指定用于该对象的 KMS 主加密密钥 ID。
	SSEKMSKeyID *string `location:"header" locationName:"x-amz-server-side-encryption-aws-kms-key-id" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	NewFileName *string `location:"header" locationName:"newfilename" type:"string"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataPutObjectOutput `json:"-" xml:"-"`
}

type metadataPutObjectOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) PutObjectRequest(input *PutObjectInput) (req *aws.Request, output *PutObjectOutput) {
	op := &aws.Operation{
		Name:       "PutObject",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}/{Key+}",
	}

	if input == nil {
		input = &PutObjectInput{}
	}

	req = c.newRequest(op, input, output)
	if c.Config.CrcCheckEnabled {
		req.Handlers.CheckCrc64.PushBack(CheckUploadCrc64)
	}
	if input.ProgressFn != nil {
		req.ProgressFn = input.ProgressFn
	}
	output = &PutObjectOutput{}
	req.Data = output
	return
}

// PutObject 向桶中添加对象。
func (c *S3) PutObject(input *PutObjectInput) (*PutObjectOutput, error) {
	req, out := c.PutObjectRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutObjectWithContext(ctx aws.Context, input *PutObjectInput) (*PutObjectOutput, error) {
	req, out := c.PutObjectRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type PutReaderInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 对象数据。
	Body io.Reader `type:"blob"`

	// 应用于对象的预定义 ACL。
	ACL *string `location:"header" locationName:"x-amz-acl" type:"string"`

	// 指定请求/响应链路上的缓存行为。
	CacheControl *string `location:"header" locationName:"Cache-Control" type:"string"`

	// 指定对象的呈现方式（如内联显示或以附件下载）。
	ContentDisposition *string `location:"header" locationName:"Content-Disposition" type:"string"`

	// 指定对象内容的编码方式（如 gzip），客户端需据此解码以还原媒体类型。
	ContentEncoding *string `location:"header" locationName:"Content-Encoding" type:"string"`

	// 对象内容使用的语言（如 zh-CN）。
	ContentLanguage *string `location:"header" locationName:"Content-Language" type:"string"`

	// 对象大小，单位：字节。
	ContentLength *int64 `location:"header" locationName:"Content-Length" type:"integer"`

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

	// 指定对象标签，如 TagA=A&TagB=B；Key、Value 需先做 URL 编码，无 "=" 时 Value 视为空字符串。
	Tagging *string `location:"header" locationName:"x-amz-tagging" type:"string"`

	// 指定是否禁止覆盖同名对象。
	ForbidOverwrite *bool `location:"header" locationName:"x-amz-forbid-overwrite" type:"boolean"`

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

	ContentMaxLength *int64 `location:"header" locationName:"x-amz-content-maxlength" type:"integer"`

	CallbackUrl *string `location:"header" locationName:"x-kss-callbackurl" type:"string"`

	CallbackBody *string `location:"header" locationName:"x-kss-callbackbody" type:"string"`

	// 单次请求的带宽限制，单位：bit。例如 10 * 1024 * 1024 * 8 表示 10MB/s。
	TrafficLimit *int64 `location:"header" locationName:"x-kss-traffic-limit" type:"integer"`

	ContentMD5 *string `location:"header" locationName:"Content-MD5" type:"string"`

	// 进度回调函数。
	ProgressFn aws.ProgressFunc `location:"function"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutObjectInput `json:"-" xml:"-"`
}

func (c *S3) PutReaderRequest(input *PutReaderInput) (req *aws.Request, output *PutObjectOutput) {
	op := &aws.Operation{
		Name:       "PutObject",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}/{Key+}",
	}

	if input == nil {
		input = &PutReaderInput{}
	}
	input.Body = &Body{io.NopCloser(input.Body)}

	req = c.newRequest(op, input, output)
	if c.Config.CrcCheckEnabled {
		req.Handlers.CheckCrc64.PushBack(CheckUploadCrc64)
	}
	if input.ProgressFn != nil {
		req.ProgressFn = input.ProgressFn
	}
	output = &PutObjectOutput{}
	req.Data = output
	return
}

// PutReader 向桶中添加对象。
func (c *S3) PutReader(input *PutReaderInput) (*PutObjectOutput, error) {
	req, out := c.PutReaderRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutReaderWithContext(ctx aws.Context, input *PutReaderInput) (*PutObjectOutput, error) {
	req, out := c.PutReaderRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type AppendObjectInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// AppendObject 操作的起始位置；操作成功后响应头 x-amz-next-append-position 返回下一次操作的起始位置。
	Position *int64 `location:"querystring" locationName:"position" type:"integer" required:"true"`

	// 请求体数据。
	Body io.Reader `type:"blob"`

	// 应用于对象的预定义 ACL。
	ACL *string `location:"header" locationName:"x-amz-acl" type:"string"`

	// 指定请求/响应链路上的缓存行为。
	CacheControl *string `location:"header" locationName:"Cache-Control" type:"string"`

	// 指定对象的呈现方式（如内联显示或以附件下载）。
	ContentDisposition *string `location:"header" locationName:"Content-Disposition" type:"string"`

	// 指定对象内容的编码方式（如 gzip），客户端需据此解码以还原媒体类型。
	ContentEncoding *string `location:"header" locationName:"Content-Encoding" type:"string"`

	// 对象大小，单位：字节。
	ContentLength *int64 `location:"header" locationName:"Content-Length" type:"integer"`

	// 计算消息内容（不含请求头）的 MD5 值。
	ContentMD5 *string `location:"header" locationName:"Content-MD5" type:"string"`

	// 描述对象数据格式的标准 MIME 类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 取值 100-continue 时，客户端在收到服务端确认后才发送请求体，若请求头被拒绝则不发送。
	Expect *string `location:"header" locationName:"Expect" type:"string"`

	// 对象不再可被缓存的时间。
	Expires *time.Time `location:"header" locationName:"Expires" type:"timestamp" timestampFormat:"rfc822"`

	// 随对象一起存储的元数据。
	Metadata map[string]*string `location:"headers" locationName:"x-amz-meta-" type:"map"`

	// 对象的存储类型，默认为 STANDARD。
	StorageClass *string `location:"header" locationName:"x-amz-storage-class" type:"string"`

	// 设置单次追加内容允许的最大大小。
	ContentMaxLength *int64 `location:"header" locationName:"x-amz-content-maxlength" type:"integer"`

	// 指定对象标签，如 TagA=A&TagB=B；Key、Value 需先做 URL 编码，无 "=" 时 Value 视为空字符串。
	Tagging *string `location:"header" locationName:"x-amz-tagging" type:"string"`

	// 允许被授权者读取对象数据及其元数据。
	GrantRead *string `location:"header" locationName:"x-amz-grant-read" type:"string"`

	// 授予被授权者对对象的完全控制权限。
	GrantFullControl *string `location:"header" locationName:"x-amz-grant-full-control" type:"string"`

	// 授予被授权者写入对象的权限。
	GrantWrite *string `location:"header" locationName:"x-amz-grant-write" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	// 指定加密对象时使用的算法（如 AES256、SM4）。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 使用用户指定的密钥进行服务端加密。
	SSECustomerKey *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key" type:"string"`

	// 加密密钥的 128 位 MD5 摘要（按 RFC 1321 计算）。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// 进度回调函数。
	ProgressFn aws.ProgressFunc `location:"function"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataAppendObjectInput `json:"-" xml:"-"`
}

type metadataAppendObjectInput struct {
	SDKShapeTraits bool `type:"structure" payload:"Body"`
}

type AppendObjectOutput struct {
	// 已上传对象的实体标签（ETag）。
	ETag *string `location:"header" locationName:"ETag" type:"string"`

	// 下次请求应提供的起始位置，即当前对象的大小。
	NextAppendPosition *int64 `location:"header" locationName:"x-amz-next-append-position" type:"integer"`

	// 对象类型。
	ObjectType *string `location:"header" locationName:"x-amz-object-type" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	// 若请求了使用客户提供加密密钥的服务端加密，响应将包含此头，用以确认所使用的加密算法。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 若请求了使用客户提供加密密钥的服务端加密，响应将包含此头，用于对客户提供的加密密钥进行往返消息完整性校验。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataAppendObjectOutput `json:"-" xml:"-"`
}

type metadataAppendObjectOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) AppendObjectRequest(input *AppendObjectInput) (req *aws.Request, output *AppendObjectOutput) {
	op := &aws.Operation{
		Name:       "AppendObject",
		HTTPMethod: "POST",
		HTTPPath:   "/{Bucket}/{Key+}?append",
	}

	if input == nil {
		input = &AppendObjectInput{}
	}

	req = c.newRequest(op, input, output)

	if input.ProgressFn != nil {
		req.ProgressFn = input.ProgressFn
	}

	output = &AppendObjectOutput{}
	req.Data = output
	return
}

// AppendObject 用于向可追加对象追加数据。
func (c *S3) AppendObject(input *AppendObjectInput) (*AppendObjectOutput, error) {
	req, out := c.AppendObjectRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) AppendObjectWithContext(ctx aws.Context, input *AppendObjectInput) (*AppendObjectOutput, error) {
	req, out := c.AppendObjectRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type CopyObjectInput struct {
	// 目标存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 目标对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 复制源存储桶名称。
	SourceBucket *string `location:"uri" locationName:"sourceBucket" type:"string"`

	// 复制源对象 Key。
	SourceKey *string `location:"uri" locationName:"sourceKey" type:"string"`

	// 源桶名称和源对象 Key，以斜杠（/）分隔，必须进行 URL 编码。
	CopySource *string `location:"header" locationName:"x-amz-copy-source" type:"string" required:"true"`

	// 应用于对象的预定义 ACL。
	ACL *string `location:"header" locationName:"x-amz-acl" type:"string"`

	// 指定请求/响应链路上的缓存行为。
	CacheControl *string `location:"header" locationName:"Cache-Control" type:"string"`

	// 指定对象的呈现方式（如内联显示或以附件下载）。
	ContentDisposition *string `location:"header" locationName:"Content-Disposition" type:"string"`

	// 指定对象内容的编码方式（如 gzip），客户端需据此解码以还原媒体类型。
	ContentEncoding *string `location:"header" locationName:"Content-Encoding" type:"string"`

	// 对象内容使用的语言（如 zh-CN）。
	ContentLanguage *string `location:"header" locationName:"Content-Language" type:"string"`

	// 描述对象数据格式的标准 MIME 类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 仅当对象的实体标签（ETag）与指定值匹配时才执行复制。
	CopySourceIfMatch *string `location:"header" locationName:"x-amz-copy-source-if-match" type:"string"`

	// 仅当对象在指定时间之后被修改过时才执行复制。
	CopySourceIfModifiedSince *time.Time `location:"header" locationName:"x-amz-copy-source-if-modified-since" type:"timestamp" timestampFormat:"rfc822"`

	// 仅当对象的实体标签（ETag）与指定值不同时才执行复制。
	CopySourceIfNoneMatch *string `location:"header" locationName:"x-amz-copy-source-if-none-match" type:"string"`

	// 仅当对象在指定时间之后未被修改过时才执行复制。
	CopySourceIfUnmodifiedSince *time.Time `location:"header" locationName:"x-amz-copy-source-if-unmodified-since" type:"timestamp" timestampFormat:"rfc822"`

	// 指定解密源对象时使用的算法（如 AES256）。
	CopySourceSSECustomerAlgorithm *string `location:"header" locationName:"x-amz-copy-source-server-side-encryption-customer-algorithm" type:"string"`

	// 客户提供的、用于解密源对象的加密密钥，必须与创建源对象时使用的密钥一致。
	CopySourceSSECustomerKey *string `location:"header" locationName:"x-amz-copy-source-server-side-encryption-customer-key" type:"string"`

	// 加密密钥的 128 位 MD5 摘要（按 RFC 1321 计算）。
	CopySourceSSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-copy-source-server-side-encryption-customer-key-MD5" type:"string"`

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

	// 指定元数据是从源对象复制，还是使用请求中提供的元数据替换。
	MetadataDirective *string `location:"header" locationName:"x-amz-metadata-directive" type:"string"`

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

	// 指定对象标签，如 TagA=A&TagB=B；Key、Value 需先做 URL 编码，无 "=" 时 Value 视为空字符串。
	Tagging *string `location:"header" locationName:"x-amz-tagging" type:"string"`

	// 指定如何设置目标对象的标签，取值 COPY（默认，将源对象的标签复制到目标对象）、REPLACE（忽略源对象标签，使用请求中指定的标签）。
	TaggingDirective *string `location:"header" locationName:"x-amz-tagging-directive" type:"string"`

	// 指定是否禁止覆盖同名对象。
	ForbidOverwrite *bool `location:"header" locationName:"x-amz-forbid-overwrite" type:"boolean"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataCopyObjectInput `json:"-" xml:"-"`
}

type metadataCopyObjectInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type CopyObjectResult struct {
	ETag *string `type:"string"`

	LastModified *time.Time `type:"timestamp" timestampFormat:"iso8601"`

	// 新对象的 CRC64 校验值。
	ChecksumCRC64ECMA *string `type:"string"`

	metadataCopyObjectResult `json:"-" xml:"-"`
}

type metadataCopyObjectResult struct {
	SDKShapeTraits bool `type:"structure"`
}

type CopyObjectOutput struct {
	CopyObjectResult *CopyObjectResult `type:"structure"`

	// 若配置了对象过期，响应将包含此头。
	Expiration *string `location:"header" locationName:"x-amz-expiration" type:"string"`

	// 若请求了使用客户提供加密密钥的服务端加密，响应将包含此头，用以确认所使用的加密算法。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 若请求了使用客户提供加密密钥的服务端加密，响应将包含此头，用于对客户提供的加密密钥进行往返消息完整性校验。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// 若存在，指定用于该对象的 KMS 主加密密钥 ID。
	SSEKMSKeyID *string `location:"header" locationName:"x-amz-server-side-encryption-aws-kms-key-id" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataCopyObjectOutput `json:"-" xml:"-"`
}

type metadataCopyObjectOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"CopyObjectResult"`
}

func (c *S3) CopyObjectRequest(input *CopyObjectInput) (req *aws.Request, output *CopyObjectOutput) {
	op := &aws.Operation{
		Name:       "CopyObject",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}/{Key+}",
	}

	if input == nil {
		input = &CopyObjectInput{}
	}

	// 未指定 CopySource 时，由源存储桶和源对象 Key 构建。
	if input.CopySource == nil {
		input.CopySource = aws.String(BuildCopySource(input.SourceBucket, input.SourceKey))
	}
	req = c.newRequest(op, input, output)
	output = &CopyObjectOutput{}
	req.Data = output
	return
}

// CopyObject 复制 KS3 中已存在的对象。
func (c *S3) CopyObject(input *CopyObjectInput) (*CopyObjectOutput, error) {
	req, out := c.CopyObjectRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) CopyObjectWithContext(ctx aws.Context, input *CopyObjectInput) (*CopyObjectOutput, error) {
	req, out := c.CopyObjectRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type FetchObjectInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 需要拉取到 KS3 的第三方 URL 地址，需进行 URL 编码。
	SourceUrl *string `location:"header" locationName:"x-kss-sourceurl" type:"string" required:"true"`

	// 应用于对象的预定义 ACL。
	ACL *string `location:"header" locationName:"x-amz-acl" type:"string"`

	// 指定请求/响应链路上的缓存行为。
	CacheControl *string `location:"header" locationName:"Cache-Control" type:"string"`

	// 指定对象的呈现方式（如内联显示或以附件下载）。
	ContentDisposition *string `location:"header" locationName:"Content-Disposition" type:"string"`

	// 指定对象内容的编码方式（如 gzip），客户端需据此解码以还原媒体类型。
	ContentEncoding *string `location:"header" locationName:"Content-Encoding" type:"string"`

	// 对象内容使用的语言（如 zh-CN）。
	ContentLanguage *string `location:"header" locationName:"Content-Language" type:"string"`

	// 描述对象数据格式的标准 MIME 类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	CallbackUrl *string `location:"header" locationName:"x-kss-callbackurl" type:"string"`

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

	// 指定元数据是从源对象复制，还是使用请求中提供的元数据替换。
	MetadataDirective *string `location:"header" locationName:"x-amz-metadata-directive" type:"string"`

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

	// 指定对象标签，如 TagA=A&TagB=B；Key、Value 需先做 URL 编码，无 "=" 时 Value 视为空字符串。
	Tagging *string `location:"header" locationName:"x-amz-tagging" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataFetchObjectInput `json:"-" xml:"-"`
}

type metadataFetchObjectInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type FetchObjectOutput struct {
	// 若配置了对象过期，响应将包含此头。
	Expiration *string `location:"header" locationName:"x-amz-expiration" type:"string"`

	// 若请求了使用客户提供加密密钥的服务端加密，响应将包含此头，用以确认所使用的加密算法。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 若请求了使用客户提供加密密钥的服务端加密，响应将包含此头，用于对客户提供的加密密钥进行往返消息完整性校验。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// 若存在，指定用于该对象的 KMS 主加密密钥 ID。
	SSEKMSKeyID *string `location:"header" locationName:"x-amz-server-side-encryption-aws-kms-key-id" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataFetchObjectOutput `json:"-" xml:"-"`
}

type metadataFetchObjectOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) FetchObjectRequest(input *FetchObjectInput) (req *aws.Request, output *FetchObjectOutput) {
	op := &aws.Operation{
		Name:       "FetchObject",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}/{Key+}?fetch",
	}

	if input == nil {
		input = &FetchObjectInput{}
	}

	if input.SourceUrl != nil {
		input.SourceUrl = aws.String(url.QueryEscape(*input.SourceUrl))
	}
	req = c.newRequest(op, input, output)
	output = &FetchObjectOutput{}
	req.Data = output
	return
}

func (c *S3) FetchObject(input *FetchObjectInput) (*FetchObjectOutput, error) {
	req, out := c.FetchObjectRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) FetchObjectWithContext(ctx aws.Context, input *FetchObjectInput) (*FetchObjectOutput, error) {
	req, out := c.FetchObjectRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type RestoreObjectInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 解冻请求信息。
	RestoreRequest *RestoreRequest `locationName:"RestoreRequest" type:"structure"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataRestoreObjectInput `json:"-" xml:"-"`
}

type metadataRestoreObjectInput struct {
	SDKShapeTraits bool `type:"structure" payload:"RestoreRequest"`
}

type RestoreRequest struct {
	// 设置归档、冷归档类型对象的解冻天数。
	// 取值范围：归档类型可选 1~7 天，冷归档类型可选 1~365 天。
	Days *int64 `type:"integer"`

	// 冷归档解冻优先级。仅在解冻冷归档类型对象时有效，解冻归档类型文件无需该参数。
	JobParameters *JobParameters `type:"structure"`
}

type JobParameters struct {
	// 解冻优先级，取值 Expedited（1 小时内完成）、Standard（2~5 小时）、Bulk（5~12 小时）。
	Tier *string `type:"string"`
}

type RestoreObjectOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) RestoreObjectRequest(input *RestoreObjectInput) (req *aws.Request, output *RestoreObjectOutput) {
	op := &aws.Operation{
		Name:       "RestoreObject",
		HTTPMethod: "POST",
		HTTPPath:   "/{Bucket}/{Key+}?restore",
	}

	if input == nil {
		input = &RestoreObjectInput{}
	}

	req = c.newRequest(op, input, output)
	output = &RestoreObjectOutput{}
	req.Data = output
	return
}

func (c *S3) RestoreObject(input *RestoreObjectInput) (*RestoreObjectOutput, error) {
	req, out := c.RestoreObjectRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) RestoreObjectWithContext(ctx aws.Context, input *RestoreObjectInput) (*RestoreObjectOutput, error) {
	req, out := c.RestoreObjectRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetObjectInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 仅当对象的实体标签（ETag）与指定值相同时才返回对象，否则返回 412（前置条件失败）。
	IfMatch *string `location:"header" locationName:"If-Match" type:"string"`

	// 仅当对象在指定时间之后被修改过时才返回对象，否则返回 304（未修改）。
	IfModifiedSince *time.Time `location:"header" locationName:"If-Modified-Since" type:"timestamp" timestampFormat:"rfc822"`

	// 仅当对象的实体标签（ETag）与指定值不同时才返回对象，否则返回 304（未修改）。
	IfNoneMatch *string `location:"header" locationName:"If-None-Match" type:"string"`

	// 仅当对象在指定时间之后未被修改过时才返回对象，否则返回 412（前置条件失败）。
	IfUnmodifiedSince *time.Time `location:"header" locationName:"If-Unmodified-Since" type:"timestamp" timestampFormat:"rfc822"`

	// 下载对象指定范围字节的内容。
	Range *string `location:"header" locationName:"Range" type:"string"`

	// 设置响应的 Cache-Control 头。
	ResponseCacheControl *string `location:"querystring" locationName:"response-cache-control" type:"string"`

	// 设置响应的 Content-Disposition 头。
	ResponseContentDisposition *string `location:"querystring" locationName:"response-content-disposition" type:"string"`

	// 设置响应的 Content-Encoding 头。
	ResponseContentEncoding *string `location:"querystring" locationName:"response-content-encoding" type:"string"`

	// 设置响应的 Content-Language 头。
	ResponseContentLanguage *string `location:"querystring" locationName:"response-content-language" type:"string"`

	// 设置响应的 Content-Type 头。
	ResponseContentType *string `location:"querystring" locationName:"response-content-type" type:"string"`

	// 设置响应的 Expires 头。
	ResponseExpires *time.Time `location:"querystring" locationName:"response-expires" type:"timestamp" timestampFormat:"iso8601"`

	// 指定客户端的编码类型，取值 gzip、br、deflate；KS3 根据对象的 Content-Type 和大小（不小于 1 KB）决定是否返回 gzip 压缩数据。
	AcceptEncoding *string `location:"header" locationName:"Accept-Encoding" type:"string"`

	// 指定加密对象时使用的算法（如 AES256、SM4）。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 使用用户指定的密钥进行服务端加密。
	SSECustomerKey *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key" type:"string"`

	// 加密密钥的 128 位 MD5 摘要（按 RFC 1321 计算）。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// 数据处理参数，通过 x-kss-process 指定，可用于图片处理或视频处理。
	// 图片处理如 image/resize,w_200,h_200；视频处理如 video/snapshot,t_7000,w_800 或 video/info。
	Process *string `location:"querystring" locationName:"x-kss-process" type:"string"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 单次请求的带宽限制，单位：bit。例如 10 * 1024 * 1024 * 8 表示 10MB/s。
	TrafficLimit *int64 `location:"header" locationName:"x-kss-traffic-limit" type:"integer"`

	// 进度回调函数。
	ProgressFn aws.ProgressFunc `location:"function"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataGetObjectInput `json:"-" xml:"-"`
}

type metadataGetObjectInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type GetObjectOutput struct {
	AcceptRanges *string `location:"header" locationName:"accept-ranges" type:"string"`

	// 对象数据。
	Body io.ReadCloser `type:"blob"`

	// 指定请求/响应链路上的缓存行为。
	CacheControl *string `location:"header" locationName:"Cache-Control" type:"string"`

	// 指定对象的呈现方式（如内联显示或以附件下载）。
	ContentDisposition *string `location:"header" locationName:"Content-Disposition" type:"string"`

	// 指定对象内容的编码方式（如 gzip），客户端需据此解码以还原媒体类型。
	ContentEncoding *string `location:"header" locationName:"Content-Encoding" type:"string"`

	// 对象内容使用的语言（如 zh-CN）。
	ContentLanguage *string `location:"header" locationName:"Content-Language" type:"string"`

	// 对象大小，单位：字节。
	ContentLength *int64 `location:"header" locationName:"Content-Length" type:"integer"`

	// 响应中返回的对象内容范围。
	ContentRange *string `location:"header" locationName:"Content-Range" type:"string"`

	// 描述对象数据格式的标准 MIME 类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 实体标签（ETag）是服务端为资源特定版本生成的标识。
	ETag *string `location:"header" locationName:"ETag" type:"string"`

	// 若配置了对象过期，响应将包含过期时间（expiry-date）和规则 ID（rule-id），rule-id 的值经过 URL 编码。
	Expiration *string `location:"header" locationName:"x-amz-expiration" type:"string"`

	// 对象不再可被缓存的时间。
	Expires *time.Time `location:"header" locationName:"Expires" type:"timestamp" timestampFormat:"rfc822"`

	// 对象的最后修改时间。
	LastModified *time.Time `location:"header" locationName:"Last-Modified" type:"timestamp" timestampFormat:"rfc822"`

	// 未通过 x-amz-meta 头返回的元数据条目数。当元数据值不是合法的 HTTP 头内容时，该条目不会被返回。
	MissingMeta *int64 `location:"header" locationName:"x-amz-missing-meta" type:"integer"`

	ReplicationStatus *string `location:"header" locationName:"x-amz-replication-status" type:"string"`

	// 提供对象解冻操作及解冻副本过期时间的信息。
	Restore *string `location:"header" locationName:"x-amz-restore" type:"string"`

	// 若请求了使用客户提供加密密钥的服务端加密，响应将包含此头，用以确认所使用的加密算法。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 若请求了使用客户提供加密密钥的服务端加密，响应将包含此头，用于对客户提供的加密密钥进行往返消息完整性校验。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// 若存在，指定用于该对象的 KMS 主加密密钥 ID。
	SSEKMSKeyID *string `location:"header" locationName:"x-amz-server-side-encryption-aws-kms-key-id" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	// 对象的重定向地址，以 /、http:// 或 https:// 开头。
	WebsiteRedirectLocation *string `location:"header" locationName:"x-amz-website-redirect-location" type:"string"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetObjectOutput `json:"-" xml:"-"`
}

type metadataGetObjectOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"Body"`
}

func (c *S3) GetObjectRequest(input *GetObjectInput) (req *aws.Request, output *GetObjectOutput) {
	op := &aws.Operation{
		Name:       "GetObject",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}/{Key+}",
	}

	if input == nil {
		input = &GetObjectInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetObjectOutput{}
	req.Data = output
	return
}

// GetObject 从 KS3 检索对象。
func (c *S3) GetObject(input *GetObjectInput) (*GetObjectOutput, error) {
	req, out := c.GetObjectRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetObjectWithContext(ctx aws.Context, input *GetObjectInput) (*GetObjectOutput, error) {
	req, out := c.GetObjectRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type HeadObjectInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 仅当对象的实体标签（ETag）与指定值相同时才返回对象，否则返回 412（前置条件失败）。
	IfMatch *string `location:"header" locationName:"If-Match" type:"string"`

	// 仅当对象在指定时间之后被修改过时才返回对象，否则返回 304（未修改）。
	IfModifiedSince *time.Time `location:"header" locationName:"If-Modified-Since" type:"timestamp" timestampFormat:"rfc822"`

	// 仅当对象的实体标签（ETag）与指定值不同时才返回对象，否则返回 304（未修改）。
	IfNoneMatch *string `location:"header" locationName:"If-None-Match" type:"string"`

	// 仅当对象在指定时间之后未被修改过时才返回对象，否则返回 412（前置条件失败）。
	IfUnmodifiedSince *time.Time `location:"header" locationName:"If-Unmodified-Since" type:"timestamp" timestampFormat:"rfc822"`

	// 下载对象指定范围字节的内容。
	Range *string `location:"header" locationName:"Range" type:"string"`

	// 指定加密对象时使用的算法（如 AES256、SM4）。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 使用用户指定的密钥进行服务端加密。
	SSECustomerKey *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key" type:"string"`

	// 加密密钥的 128 位 MD5 摘要（按 RFC 1321 计算）。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataHeadObjectInput `json:"-" xml:"-"`
}

type metadataHeadObjectInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type HeadObjectOutput struct {
	AcceptRanges *string `location:"header" locationName:"accept-ranges" type:"string"`

	// 指定请求/响应链路上的缓存行为。
	CacheControl *string `location:"header" locationName:"Cache-Control" type:"string"`

	// 指定对象的呈现方式（如内联显示或以附件下载）。
	ContentDisposition *string `location:"header" locationName:"Content-Disposition" type:"string"`

	// 指定对象内容的编码方式（如 gzip），客户端需据此解码以还原媒体类型。
	ContentEncoding *string `location:"header" locationName:"Content-Encoding" type:"string"`

	// 对象内容使用的语言（如 zh-CN）。
	ContentLanguage *string `location:"header" locationName:"Content-Language" type:"string"`

	// 对象大小，单位：字节。
	ContentLength *int64 `location:"header" locationName:"Content-Length" type:"integer"`

	// 描述对象数据格式的标准 MIME 类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 实体标签（ETag）是服务端为资源特定版本生成的标识。
	ETag *string `location:"header" locationName:"ETag" type:"string"`

	// 若配置了对象过期，响应将包含过期时间（expiry-date）和规则 ID（rule-id），rule-id 的值经过 URL 编码。
	Expiration *string `location:"header" locationName:"x-amz-expiration" type:"string"`

	// 对象不再可被缓存的时间。
	Expires *time.Time `location:"header" locationName:"Expires" type:"timestamp" timestampFormat:"rfc822"`

	// 对象的最后修改时间。
	LastModified *time.Time `location:"header" locationName:"Last-Modified" type:"timestamp" timestampFormat:"rfc822"`

	// 最后访问时间。
	LastAccess *time.Time `location:"header" locationName:"Last-Access" type:"timestamp" timestampFormat:"rfc822"`

	// 未通过 x-amz-meta 头返回的元数据条目数。当元数据值不是合法的 HTTP 头内容时，该条目不会被返回。
	MissingMeta *int64 `location:"header" locationName:"x-amz-missing-meta" type:"integer"`

	ReplicationStatus *string `location:"header" locationName:"x-amz-replication-status" type:"string"`

	// 提供对象解冻操作及解冻副本过期时间的信息。
	Restore *string `location:"header" locationName:"x-amz-restore" type:"string"`

	// 若请求了使用客户提供加密密钥的服务端加密，响应将包含此头，用以确认所使用的加密算法。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 若请求了使用客户提供加密密钥的服务端加密，响应将包含此头，用于对客户提供的加密密钥进行往返消息完整性校验。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// 若存在，指定用于该对象的 KMS 主加密密钥 ID。
	SSEKMSKeyID *string `location:"header" locationName:"x-amz-server-side-encryption-aws-kms-key-id" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	// 对象的重定向地址，以 /、http:// 或 https:// 开头。
	WebsiteRedirectLocation *string `location:"header" locationName:"x-amz-website-redirect-location" type:"string"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataHeadObjectOutput `json:"-" xml:"-"`
}

type metadataHeadObjectOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) HeadObjectRequest(input *HeadObjectInput) (req *aws.Request, output *HeadObjectOutput) {
	op := &aws.Operation{
		Name:       "HeadObject",
		HTTPMethod: "HEAD",
		HTTPPath:   "/{Bucket}/{Key+}",
	}

	if input == nil {
		input = &HeadObjectInput{}
	}

	req = c.newRequest(op, input, output)
	output = &HeadObjectOutput{}
	req.Data = output
	return
}

// HeadObject 获取对象的元数据。
func (c *S3) HeadObject(input *HeadObjectInput) (*HeadObjectOutput, error) {
	req, out := c.HeadObjectRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) HeadObjectWithContext(ctx aws.Context, input *HeadObjectInput) (*HeadObjectOutput, error) {
	req, out := c.HeadObjectRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type DeleteObjectInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 认证设备序列号、一个空格以及认证设备上显示的值的拼接。
	MFA *string `location:"header" locationName:"x-amz-mfa" type:"string"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// ETag 列表，多个以逗号分隔；与 KS3 上的 ETag 匹配（任一匹配即可）才删除成功，否则返回 412 Precondition Failed。
	IfMatch *string `location:"header" locationName:"If-Match" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataDeleteObjectInput `json:"-" xml:"-"`
}

type metadataDeleteObjectInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type DeleteObjectOutput struct {
	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataDeleteObjectOutput `json:"-" xml:"-"`
}

type metadataDeleteObjectOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) DeleteObjectRequest(input *DeleteObjectInput) (req *aws.Request, output *DeleteObjectOutput) {
	op := &aws.Operation{
		Name:       "DeleteObject",
		HTTPMethod: "DELETE",
		HTTPPath:   "/{Bucket}/{Key+}",
	}

	if input == nil {
		input = &DeleteObjectInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteObjectOutput{}
	req.Data = output
	return
}

// DeleteObject 删除单个对象。
func (c *S3) DeleteObject(input *DeleteObjectInput) (*DeleteObjectOutput, error) {
	req, out := c.DeleteObjectRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) DeleteObjectWithContext(ctx aws.Context, input *DeleteObjectInput) (*DeleteObjectOutput, error) {
	req, out := c.DeleteObjectRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
