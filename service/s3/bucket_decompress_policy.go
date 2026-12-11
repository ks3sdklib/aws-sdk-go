package s3

import "github.com/ks3sdklib/aws-sdk-go/aws"

type PutBucketDecompressPolicyInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 在线解压策略配置。
	BucketDecompressPolicy *BucketDecompressPolicy `locationName:"BucketDecompressPolicy" type:"structure"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketDecompressPolicyInput `json:"-" xml:"-"`
}

type metadataPutBucketDecompressPolicyInput struct {
	SDKShapeTraits bool `type:"structure" payload:"BucketDecompressPolicy"`
}

// BucketDecompressPolicy 在线解压策略配置。
type BucketDecompressPolicy struct {
	// 解压策略规则列表。
	Rules []*DecompressPolicyRule `json:"rules,omitempty" type:"list" locationName:"rules" required:"true"`
}

type DecompressPolicyRule struct {
	// 解压策略名称，桶配置的解压规则的唯一标识。
	// 长度为 1~256 个字符，只能由大写或小写的英文字母、数字、下划线（_）和连字符（-）组成。
	Id *string `json:"id,omitempty" type:"string" locationName:"id" required:"true"`

	// 在线解压触发事件，取值 ObjectCreated:*（所有创建对象操作）、ObjectCreated:Put/Post/Copy（Put/Post 上传、Copy 复制压缩包）、
	// ObjectCreated:CompleteMultipartUpload（合并分块上传压缩包）。
	Events *string `json:"events,omitempty" type:"string" locationName:"events" required:"true"`

	// 匹配规则前缀（符合前缀的压缩包），不指定时匹配上传的所有压缩包。
	Prefix *string `json:"prefix,omitempty" type:"string" locationName:"prefix"`

	// 匹配规则后缀，默认 .zip，可选 .zip、.rar、.tar、.7z、.gz，多个用逗号分隔。
	Suffix []*string `json:"suffix,omitempty" type:"list" locationName:"suffix" required:"true"`

	// 解压后同名文件的处理方式，取值 0（默认，不覆盖跳过）、1（覆盖并删除桶内已有同名对象）。
	Overwrite *int64 `json:"overwrite,omitempty" type:"integer" locationName:"overwrite" required:"true"`

	// 解压文件的 ACL 类型，默认 private，可选 private、public-read。
	Acl *string `json:"acl,omitempty" type:"string" locationName:"acl"`

	// 解压文件的存储类型，默认 STANDARD，可选 STANDARD、STANDARD_IA、ARCHIVE 等。
	StorageClass *string `json:"storage_class,omitempty" type:"string" locationName:"storage_class"`

	// 解压文件的 KS3 托管密钥服务端加密算法（SSE-S3），默认与桶的加密算法一致，可选 AES256、SM4。
	ServerSideEncryption *string `json:"server_side_encryption,omitempty" type:"string" locationName:"server_side_encryption"`

	// 任务回调地址。
	Callback *string `json:"callback,omitempty" type:"string" locationName:"callback"`

	// 任务回调格式，JSON 格式（若设置了回调地址，此项必填）。
	CallbackFormat *string `json:"callback_format,omitempty" type:"string" locationName:"callback_format"`

	// 解压后在目标桶的输出文件前缀，非空时必须以 / 结尾，默认保存在桶根路径下。
	PathPrefix *string `json:"path_prefix,omitempty" type:"string" locationName:"path_prefix"`

	// 解压后文件路径的压缩包名称处理方式，取值 0（默认，保留压缩文件路径去后缀）、1（直接解压到目标目录）、
	// 2（保留压缩文件名不带后缀）。
	PathPrefixReplaced *int64 `json:"path_prefix_replaced,omitempty" type:"integer" locationName:"path_prefix_replaced"`

	// 文件解压策略类型。固定值：decompress。
	PolicyType *string `json:"policy_type,omitempty" type:"string" locationName:"policy_type" required:"true"`
}

type PutBucketDecompressPolicyOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) PutBucketDecompressPolicyRequest(input *PutBucketDecompressPolicyInput) (req *aws.Request, output *PutBucketDecompressPolicyOutput) {
	op := &aws.Operation{
		Name:       "PutBucketDecompressPolicy",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?decompresspolicy",
	}

	if input == nil {
		input = &PutBucketDecompressPolicyInput{}
	}

	req = c.newRequest(op, input, output)
	req.ContentType = "application/json"
	output = &PutBucketDecompressPolicyOutput{}
	req.Data = output
	return
}

// PutBucketDecompressPolicy 设置桶在线解压策略。
func (c *S3) PutBucketDecompressPolicy(input *PutBucketDecompressPolicyInput) (*PutBucketDecompressPolicyOutput, error) {
	req, out := c.PutBucketDecompressPolicyRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutBucketDecompressPolicyWithContext(ctx aws.Context, input *PutBucketDecompressPolicyInput) (*PutBucketDecompressPolicyOutput, error) {
	req, out := c.PutBucketDecompressPolicyRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetBucketDecompressPolicyInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetBucketDecompressPolicyOutput struct {
	// 在线解压策略配置。
	BucketDecompressPolicy *BucketDecompressPolicy `locationName:"BucketDecompressPolicy" type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketDecompressPolicyOutput `json:"-" xml:"-"`
}

type metadataGetBucketDecompressPolicyOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"BucketDecompressPolicy"`
}

func (c *S3) GetBucketDecompressPolicyRequest(input *GetBucketDecompressPolicyInput) (req *aws.Request, output *GetBucketDecompressPolicyOutput) {
	op := &aws.Operation{
		Name:       "GetBucketDecompressPolicy",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?decompresspolicy",
	}

	if input == nil {
		input = &GetBucketDecompressPolicyInput{}
	}

	req = c.newRequest(op, input, output)
	req.ContentType = "application/json"
	output = &GetBucketDecompressPolicyOutput{
		BucketDecompressPolicy: &BucketDecompressPolicy{},
	}
	req.Data = output
	return
}

// GetBucketDecompressPolicy 获取桶在线解压策略。
func (c *S3) GetBucketDecompressPolicy(input *GetBucketDecompressPolicyInput) (*GetBucketDecompressPolicyOutput, error) {
	req, out := c.GetBucketDecompressPolicyRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketDecompressPolicyWithContext(ctx aws.Context, input *GetBucketDecompressPolicyInput) (*GetBucketDecompressPolicyOutput, error) {
	req, out := c.GetBucketDecompressPolicyRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type DeleteBucketDecompressPolicyInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type DeleteBucketDecompressPolicyOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) DeleteBucketDecompressPolicyRequest(input *DeleteBucketDecompressPolicyInput) (req *aws.Request, output *DeleteBucketDecompressPolicyOutput) {
	op := &aws.Operation{
		Name:       "DeleteBucketDecompressPolicy",
		HTTPMethod: "DELETE",
		HTTPPath:   "/{Bucket}?decompresspolicy",
	}

	if input == nil {
		input = &DeleteBucketDecompressPolicyInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteBucketDecompressPolicyOutput{}
	req.Data = output
	return
}

// DeleteBucketDecompressPolicy 删除桶在线解压策略。
func (c *S3) DeleteBucketDecompressPolicy(input *DeleteBucketDecompressPolicyInput) (*DeleteBucketDecompressPolicyOutput, error) {
	req, out := c.DeleteBucketDecompressPolicyRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) DeleteBucketDecompressPolicyWithContext(ctx aws.Context, input *DeleteBucketDecompressPolicyInput) (*DeleteBucketDecompressPolicyOutput, error) {
	req, out := c.DeleteBucketDecompressPolicyRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
