package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type PutObjectACLInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 预定义 ACL，取值 private/public-read。
	ACL *string `location:"header" locationName:"x-amz-acl" type:"string"`

	// 访问控制策略。
	AccessControlPolicy *AccessControlPolicy `locationName:"AccessControlPolicy" type:"structure"`

	// 授予被授权者对对象的完全控制权限。
	GrantFullControl *string `location:"header" locationName:"x-amz-grant-full-control" type:"string"`

	// 授予被授权者读取对象的权限。
	GrantRead *string `location:"header" locationName:"x-amz-grant-read" type:"string"`

	// 授予被授权者写入对象的权限。
	GrantWrite *string `location:"header" locationName:"x-amz-grant-write" type:"string"`

	// 请求内容类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutObjectACLInput `json:"-" xml:"-"`
}

type metadataPutObjectACLInput struct {
	SDKShapeTraits bool `type:"structure" payload:"AccessControlPolicy"`
}

type PutObjectACLOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataPutObjectACLOutput `json:"-" xml:"-"`
}

type metadataPutObjectACLOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) PutObjectACLRequest(input *PutObjectACLInput) (req *aws.Request, output *PutObjectACLOutput) {
	op := &aws.Operation{
		Name:       "PutObjectAcl",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}/{Key+}?acl",
	}

	if input == nil {
		input = &PutObjectACLInput{}
	}

	req = c.newRequest(op, input, output)
	output = &PutObjectACLOutput{}
	req.Data = output
	return
}

// PutObjectACL 设置对象的访问控制列表（ACL）。
func (c *S3) PutObjectACL(input *PutObjectACLInput) (*PutObjectACLOutput, error) {
	req, out := c.PutObjectACLRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutObjectACLWithContext(ctx aws.Context, input *PutObjectACLInput) (*PutObjectACLOutput, error) {
	req, out := c.PutObjectACLRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetObjectACLInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 请求内容类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataGetObjectACLInput `json:"-" xml:"-"`
}

type metadataGetObjectACLInput struct {
	SDKShapeTraits bool `type:"structure"`
}

type GetObjectACLOutput struct {
	// 授权列表。
	Grants []*Grant `locationName:"AccessControlList" locationNameList:"Grant" type:"list"`

	// 对象拥有者信息。
	Owner *Owner `type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetObjectACLOutput `json:"-" xml:"-"`
}

type metadataGetObjectACLOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) GetObjectACLRequest(input *GetObjectACLInput) (req *aws.Request, output *GetObjectACLOutput) {
	op := &aws.Operation{
		Name:       "GetObjectAcl",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}/{Key+}?acl",
	}

	if input == nil {
		input = &GetObjectACLInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetObjectACLOutput{}
	req.Data = output
	return
}

// GetObjectACL 获取对象的访问控制列表（ACL）。
func (c *S3) GetObjectACL(input *GetObjectACLInput) (*GetObjectACLOutput, error) {
	req, out := c.GetObjectACLRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetObjectACLWithContext(ctx aws.Context, input *GetObjectACLInput) (*GetObjectACLOutput, error) {
	req, out := c.GetObjectACLRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
