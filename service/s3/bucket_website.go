package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

// PutBucketWebsiteInput 设置桶静态网站托管配置的输入参数
type PutBucketWebsiteInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 静态网站托管配置的容器。
	WebsiteConfiguration *WebsiteConfiguration `locationName:"WebsiteConfiguration" type:"structure" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketWebsiteInput `json:"-" xml:"-"`
}

type metadataPutBucketWebsiteInput struct {
	SDKShapeTraits bool `type:"structure" payload:"WebsiteConfiguration"`
}

// WebsiteConfiguration 静态网站托管配置的容器
type WebsiteConfiguration struct {
	// 默认主页配置。
	IndexDocument *IndexDocument `locationName:"IndexDocument" type:"structure"`

	// 默认404页配置。
	ErrorDocument *ErrorDocument `locationName:"ErrorDocument" type:"structure"`

	// 重定向规则列表，最多50条，仅对GET+HEAD请求生效，按顺序匹配命中后不再执行后续规则。
	RoutingRules []*RoutingRule `locationName:"RoutingRules" type:"list" locationNameList:"RoutingRule"`
}

// IndexDocument 默认主页配置
type IndexDocument struct {
	// 默认主页文件名，访问目录请求时(结尾为/)返回该对象，仅支持文件名不可携带斜杠，1~1024字符。
	Suffix *string `locationName:"Suffix" type:"string" required:"true"`

	// 访问子目录时是否跳转到子目录下的默认主页，true跳转到子目录默认主页/false(默认)跳转到根目录默认主页。
	SupportSubDir *bool `locationName:"SupportSubDir" type:"boolean"`
}

// ErrorDocument 默认404页配置
type ErrorDocument struct {
	// 错误页面文件名，GET的Object不存在时返回此页面。
	Key *string `locationName:"Key" type:"string" required:"true"`

	// 返回错误页面时的HTTP状态码，取值200/404(默认)。
	HttpStatus *int64 `locationName:"HttpStatus" type:"integer"`
}

// RoutingRule 重定向规则
type RoutingRule struct {
	// 重定向匹配条件，子节点均不填或均为空表示对所有GET+HEAD请求重定向。
	Condition *Condition `locationName:"Condition" type:"structure"`

	// 重定向规则，必须至少有一个参数带非空Value。
	Redirect *Redirect `locationName:"Redirect" type:"structure" required:"true"`
}

// Condition 重定向匹配条件
type Condition struct {
	// 匹配此对象键前缀时规则生效，与HttpErrorCodeReturnedEquals同时设置时需都匹配。
	KeyPrefixEquals *string `locationName:"KeyPrefixEquals" type:"string"`

	// 匹配的HTTP错误码，仅支持4XX(如403/404)，表示访问对象返回该错误码时规则生效。
	HttpErrorCodeReturnedEquals *int64 `locationName:"HttpErrorCodeReturnedEquals" type:"integer"`
}

// Redirect 重定向规则配置
type Redirect struct {
	// 重定向使用的协议，http/https，默认http。
	Protocol *string `locationName:"Protocol" type:"string"`

	// 重定向的站点名，未配置时继承原请求域名，不支持包含斜杠。
	HostName *string `locationName:"HostName" type:"string"`

	// 跳转返回的状态码，301(默认)/302/307。
	HttpRedirectCode *int64 `locationName:"HttpRedirectCode" type:"integer"`

	// 重定向时将匹配到的KeyPrefixEquals前缀替换为该值，不能与ReplaceKeyWith同时设置；为空表示删除前缀，不设置表示保留原路径。
	ReplaceKeyPrefixWith *string `locationName:"ReplaceKeyPrefixWith" type:"string"`

	// 重定向时将完整对象键替换为该值，支持变量${key}表示原对象名，不能与ReplaceKeyPrefixWith同时设置；为空表示清空路径。
	ReplaceKeyWith *string `locationName:"ReplaceKeyWith" type:"string"`

	// 重定向时是否携带原请求参数，true携带/false(默认)不携带，仅控制重定向逻辑不影响默认首页和404页。
	PassQueryString *bool `locationName:"PassQueryString" type:"boolean"`
}

// PutBucketWebsiteOutput 设置桶静态网站托管配置的输出参数
type PutBucketWebsiteOutput struct {
	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// PutBucketWebsiteRequest 设置桶静态网站托管配置操作的请求。
func (c *S3) PutBucketWebsiteRequest(input *PutBucketWebsiteInput) (req *aws.Request, output *PutBucketWebsiteOutput) {
	op := &aws.Operation{
		Name:       "PutBucketWebsite",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?website",
	}

	if input == nil {
		input = &PutBucketWebsiteInput{}
	}

	req = c.newRequest(op, input, output)
	output = &PutBucketWebsiteOutput{}
	req.Data = output
	return
}

// PutBucketWebsite 设置桶静态网站托管配置。
func (c *S3) PutBucketWebsite(input *PutBucketWebsiteInput) (*PutBucketWebsiteOutput, error) {
	req, out := c.PutBucketWebsiteRequest(input)
	err := req.Send()
	return out, err
}

// PutBucketWebsiteWithContext 设置桶静态网站托管配置，支持传入上下文。
func (c *S3) PutBucketWebsiteWithContext(ctx aws.Context, input *PutBucketWebsiteInput) (*PutBucketWebsiteOutput, error) {
	req, out := c.PutBucketWebsiteRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// GetBucketWebsiteInput 获取桶静态网站托管配置的输入参数
type GetBucketWebsiteInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

// GetBucketWebsiteOutput 获取桶静态网站托管配置的输出参数
type GetBucketWebsiteOutput struct {
	// 静态网站托管配置的容器。
	WebsiteConfiguration *WebsiteConfiguration `locationName:"WebsiteConfiguration" type:"structure"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketWebsiteOutput `json:"-" xml:"-"`
}

type metadataGetBucketWebsiteOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"WebsiteConfiguration"`
}

// GetBucketWebsiteRequest 获取桶静态网站托管配置操作的请求。
func (c *S3) GetBucketWebsiteRequest(input *GetBucketWebsiteInput) (req *aws.Request, output *GetBucketWebsiteOutput) {
	op := &aws.Operation{
		Name:       "GetBucketWebsite",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?website",
	}

	if input == nil {
		input = &GetBucketWebsiteInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetBucketWebsiteOutput{}
	req.Data = output
	return
}

// GetBucketWebsite 获取桶静态网站托管配置。
func (c *S3) GetBucketWebsite(input *GetBucketWebsiteInput) (*GetBucketWebsiteOutput, error) {
	req, out := c.GetBucketWebsiteRequest(input)
	err := req.Send()
	return out, err
}

// GetBucketWebsiteWithContext 获取桶静态网站托管配置，支持传入上下文。
func (c *S3) GetBucketWebsiteWithContext(ctx aws.Context, input *GetBucketWebsiteInput) (*GetBucketWebsiteOutput, error) {
	req, out := c.GetBucketWebsiteRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// DeleteBucketWebsiteInput 删除桶静态网站托管配置的输入参数
type DeleteBucketWebsiteInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

// DeleteBucketWebsiteOutput 删除桶静态网站托管配置的输出参数
type DeleteBucketWebsiteOutput struct {
	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

// DeleteBucketWebsiteRequest 删除桶静态网站托管配置操作的请求。
func (c *S3) DeleteBucketWebsiteRequest(input *DeleteBucketWebsiteInput) (req *aws.Request, output *DeleteBucketWebsiteOutput) {
	op := &aws.Operation{
		Name:       "DeleteBucketWebsite",
		HTTPMethod: "DELETE",
		HTTPPath:   "/{Bucket}?website",
	}

	if input == nil {
		input = &DeleteBucketWebsiteInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteBucketWebsiteOutput{}
	req.Data = output
	return
}

// DeleteBucketWebsite 删除桶静态网站托管配置。
func (c *S3) DeleteBucketWebsite(input *DeleteBucketWebsiteInput) (*DeleteBucketWebsiteOutput, error) {
	req, out := c.DeleteBucketWebsiteRequest(input)
	err := req.Send()
	return out, err
}

// DeleteBucketWebsiteWithContext 删除桶静态网站托管配置，支持传入上下文。
func (c *S3) DeleteBucketWebsiteWithContext(ctx aws.Context, input *DeleteBucketWebsiteInput) (*DeleteBucketWebsiteOutput, error) {
	req, out := c.DeleteBucketWebsiteRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
