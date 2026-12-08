package s3

import (
	"net/url"
	"strings"

	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type PutObjectTaggingInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象的Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 标签配置。
	Tagging *Tagging `locationName:"Tagging" type:"structure"`

	// 请求的内容类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutObjectTaggingInput `json:"-" xml:"-"`
}

type metadataPutObjectTaggingInput struct {
	SDKShapeTraits bool `type:"structure" payload:"Tagging"`
}

type Tag struct {
	// 标签键，最大128字节。
	Key *string `type:"string" required:"true"`

	// 标签值，最大256字节。
	Value *string `type:"string"`

	metadataTag `json:"-" xml:"-"`
}

type metadataTag struct {
	SDKShapeTraits bool `type:"structure"`
}

type Tagging struct {
	// 标签集合，最多 10 个。
	TagSet []*Tag `locationNameList:"Tag" type:"list" required:"true"`

	metadataTagging `json:"-" xml:"-"`
}

func (t *Tagging) ToString() string {
	if t == nil || t.TagSet == nil || len(t.TagSet) == 0 {
		return ""
	}

	var builder strings.Builder
	for i := 0; i < len(t.TagSet); i++ {
		if i > 0 {
			builder.WriteString("&")
		}
		tag := t.TagSet[i]
		encodedKey := url.QueryEscape(aws.ToString(tag.Key))
		encodedValue := url.QueryEscape(aws.ToString(tag.Value))
		builder.WriteString(encodedKey)
		builder.WriteString("=")
		builder.WriteString(encodedValue)
	}

	return builder.String()
}

type metadataTagging struct {
	SDKShapeTraits bool `type:"structure"`
}

type PutObjectTaggingOutput struct {
	metadataPutObjectTaggingOutput `json:"-" xml:"-"`

	// http响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

type metadataPutObjectTaggingOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

// PutObjectTaggingRequest 设置对象标签操作的请求。
func (c *S3) PutObjectTaggingRequest(input *PutObjectTaggingInput) (req *aws.Request, output *PutObjectTaggingOutput) {
	op := &aws.Operation{
		Name:       "PutObjectTagging",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}/{Key+}?tagging",
	}

	if input == nil {
		input = &PutObjectTaggingInput{}
	}
	input.ContentType = aws.String("application/xml")
	req = c.newRequest(op, input, output)
	output = &PutObjectTaggingOutput{}
	req.Data = output
	return
}

// PutObjectTagging 设置对象标签。
func (c *S3) PutObjectTagging(input *PutObjectTaggingInput) (*PutObjectTaggingOutput, error) {
	req, out := c.PutObjectTaggingRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutObjectTaggingWithContext(ctx aws.Context, input *PutObjectTaggingInput) (*PutObjectTaggingOutput, error) {
	req, out := c.PutObjectTaggingRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetObjectTaggingInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象的Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 请求的内容类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataGetObjectTaggingInput `json:"-" xml:"-"`
}

type metadataGetObjectTaggingInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type GetObjectTaggingOutput struct {
	// 标签配置。
	Tagging *Tagging `locationName:"Tagging" type:"structure"`

	metadataGetObjectTaggingOutput `json:"-" xml:"-"`

	// http响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

type metadataGetObjectTaggingOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"Tagging"`
}

// GetObjectTaggingRequest 获取对象标签操作的请求。
func (c *S3) GetObjectTaggingRequest(input *GetObjectTaggingInput) (req *aws.Request, output *GetObjectTaggingOutput) {
	op := &aws.Operation{
		Name:       "GetObjectTagging",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}/{Key+}?tagging",
	}

	if input == nil {
		input = &GetObjectTaggingInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetObjectTaggingOutput{}
	req.Data = output
	return
}

// GetObjectTagging 获取对象标签。
func (c *S3) GetObjectTagging(input *GetObjectTaggingInput) (*GetObjectTaggingOutput, error) {
	req, out := c.GetObjectTaggingRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetObjectTaggingWithContext(ctx aws.Context, input *GetObjectTaggingInput) (*GetObjectTaggingOutput, error) {
	req, out := c.GetObjectTaggingRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type DeleteObjectTaggingInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象的Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 请求的内容类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataDeleteObjectTaggingInput `json:"-" xml:"-"`
}

type metadataDeleteObjectTaggingInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type DeleteObjectTaggingOutput struct {
	metadataDeleteObjectTaggingOutput `json:"-" xml:"-"`

	// http响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

type metadataDeleteObjectTaggingOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

// DeleteObjectTaggingRequest 删除对象标签操作的请求。
func (c *S3) DeleteObjectTaggingRequest(input *DeleteObjectTaggingInput) (req *aws.Request, output *DeleteObjectTaggingOutput) {
	op := &aws.Operation{
		Name:       "DeleteObjectTagging",
		HTTPMethod: "DELETE",
		HTTPPath:   "/{Bucket}/{Key+}?tagging",
	}

	if input == nil {
		input = &DeleteObjectTaggingInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteObjectTaggingOutput{}
	req.Data = output
	return
}

// DeleteObjectTagging 删除对象标签。
func (c *S3) DeleteObjectTagging(input *DeleteObjectTaggingInput) (*DeleteObjectTaggingOutput, error) {
	req, out := c.DeleteObjectTaggingRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) DeleteObjectTaggingWithContext(ctx aws.Context, input *DeleteObjectTaggingInput) (*DeleteObjectTaggingOutput, error) {
	req, out := c.DeleteObjectTaggingRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
