package s3

import "github.com/ks3sdklib/aws-sdk-go/aws"

// PutBucketDecompressPolicyRequest 设置桶在线解压策略操作的请求。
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

type PutBucketDecompressPolicyInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 在线解压策略配置的容器。
	BucketDecompressPolicy *BucketDecompressPolicy `locationName:"BucketDecompressPolicy" type:"structure"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketDecompressPolicyInput `json:"-" xml:"-"`
}

type metadataPutBucketDecompressPolicyInput struct {
	SDKShapeTraits bool `type:"structure" payload:"BucketDecompressPolicy"`
}

// BucketDecompressPolicy 在线解压策略配置的容器
type BucketDecompressPolicy struct {
	// 解压策略规则列表。
	Rules []*DecompressPolicyRule `json:"rules,omitempty" type:"list" locationName:"rules" required:"true"`
}

type DecompressPolicyRule struct {
	// 解压策略名称，桶配置的解压规则的唯一标识。
	// 长度为1~256个字符，只能由大写或小写的英文字母、数字、下划线（_）和连字符（-）组成。
	Id *string `json:"id,omitempty" type:"string" locationName:"id" required:"true"`

	// 在线解压触发事件，目前支持如下操作：
	// "ObjectCreated:*"：表示所有创建对象的操作，包含Put、Post、Copy对象以及合并分段任务；
	// "ObjectCreated:Put"：使用Put方法上传压缩包；
	// "ObjectCreated:Post"：使用Post方法上传压缩包；
	// "ObjectCreated:Copy"：使用Copy方法复制压缩包；
	// "ObjectCreated:CompleteMultipartUpload"：使用合并分块上传压缩包。
	Events *string `json:"events,omitempty" type:"string" locationName:"events" required:"true"`

	// 匹配规则前缀（符合前缀的压缩包）。
	// 若不指定前缀会默认匹配上传的所有压缩包。
	Prefix *string `json:"prefix,omitempty" type:"string" locationName:"prefix"`

	// 匹配规则后缀。
	// 默认为.zip格式，可选值如下：.zip、.rar、.tar、.7zip、.gz，多个压缩格式可用逗号隔开。
	Suffix []*string `json:"suffix,omitempty" type:"list" locationName:"suffix" required:"true"`

	// 解压后同名文件的处理方式，默认不覆盖。参数取值如下：
	// 0（默认值）：不覆盖跳过，保留桶内已有对象，跳过同名对象，不进行解压；
	// 1：覆盖，保留解压出的对象，删除桶内已有同名对象。
	Overwrite *int64 `json:"overwrite,omitempty" type:"integer" locationName:"overwrite" required:"true"`

	// 设置解压文件的ACL类型，不传该参数表示默认为私密，与现状一致。
	// 取值：private、public-read
	Acl *string `json:"acl,omitempty" type:"string" locationName:"acl"`

	// 设置解压文件的存储类型，不传该参数时默认为标准存储类型，维持现状。
	// 取值：STANDARD、STANDARD_IA、ARCHIVE 等。
	StorageClass *string `json:"storage_class,omitempty" type:"string" locationName:"storage_class"`

	// 设置KS3托管秘钥服务端加密算法(SSE-S3)，不传该参数时默认与桶的加密算法一致。
	// 取值：AES256、SM4
	ServerSideEncryption *string `json:"server_side_encryption,omitempty" type:"string" locationName:"server_side_encryption"`

	// 任务回调的地址，URL地址。
	Callback *string `json:"callback,omitempty" type:"string" locationName:"callback"`

	// 任务回调格式，JSON格式（若设置了回调地址，此项必填）。
	CallbackFormat *string `json:"callback_format,omitempty" type:"string" locationName:"callback_format"`

	// 指定解压后在目标桶的输出文件的前缀，不为空时必须以"/"结尾。
	// 不填则默认保存在存储桶根路径下。
	PathPrefix *string `json:"path_prefix,omitempty" type:"string" locationName:"path_prefix"`

	// 指定解压后的文件路径是否需要压缩包名称，参数取值如下：
	// 0（默认值）：保留压缩文件路径（去掉后缀）
	// 1：直接解压到目标目录中（不做改动）
	// 2：保留压缩文件名（不带后缀）
	PathPrefixReplaced *int64 `json:"path_prefix_replaced,omitempty" type:"integer" locationName:"path_prefix_replaced"`

	// 文件解压策略类型。固定值：decompress。
	PolicyType *string `json:"policy_type,omitempty" type:"string" locationName:"policy_type" required:"true"`
}

type PutBucketDecompressPolicyOutput struct {
	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// GetBucketDecompressPolicyRequest 获取桶在线解压策略操作的请求。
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

type GetBucketDecompressPolicyInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetBucketDecompressPolicyOutput struct {
	// 在线解压策略配置的容器。
	BucketDecompressPolicy *BucketDecompressPolicy `locationName:"BucketDecompressPolicy" type:"structure"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketDecompressPolicyOutput `json:"-" xml:"-"`
}

type metadataGetBucketDecompressPolicyOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"BucketDecompressPolicy"`
}

// DeleteBucketDecompressPolicyRequest 删除桶在线解压策略操作的请求。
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

type DeleteBucketDecompressPolicyInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}
type DeleteBucketDecompressPolicyOutput struct {
	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}
