package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type PutPublicNetworkBlockInput struct {
	// 公网访问控制规则。
	PublicNetworkBlockConfiguration *PublicNetworkBlockConfiguration `locationName:"PublicNetworkBlockConfiguration" type:"structure" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutPublicNetworkBlockInput `json:"-" xml:"-"`
}

type metadataPutPublicNetworkBlockInput struct {
	SDKShapeTraits bool `type:"structure" payload:"PublicNetworkBlockConfiguration"`
}

type PublicNetworkBlockConfiguration struct {
	// 阻止公网访问的类型，取值 All（全部阻止）/ExcludeAuthorization（除有效鉴权外阻止）/ExcludeConsole（控制台除外）。
	BlockType *string `locationName:"BlockType" type:"string" required:"true"`
}

type PutPublicNetworkBlockOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) PutPublicNetworkBlockRequest(input *PutPublicNetworkBlockInput) (req *aws.Request, output *PutPublicNetworkBlockOutput) {
	op := &aws.Operation{
		Name:       "PutPublicNetworkBlock",
		HTTPMethod: "PUT",
		HTTPPath:   "/?PublicNetworkBlock",
	}

	if input == nil {
		input = &PutPublicNetworkBlockInput{}
	}

	req = c.newRequest(op, input, output)
	output = &PutPublicNetworkBlockOutput{}
	req.Data = output
	return
}

// PutPublicNetworkBlock 设置公网访问控制配置。
func (c *S3) PutPublicNetworkBlock(input *PutPublicNetworkBlockInput) (*PutPublicNetworkBlockOutput, error) {
	req, out := c.PutPublicNetworkBlockRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutPublicNetworkBlockWithContext(ctx aws.Context, input *PutPublicNetworkBlockInput) (*PutPublicNetworkBlockOutput, error) {
	req, out := c.PutPublicNetworkBlockRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetPublicNetworkBlockInput struct {
	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetPublicNetworkBlockOutput struct {
	// 公网访问控制规则。
	PublicNetworkBlockConfiguration *PublicNetworkBlockConfiguration `locationName:"PublicNetworkBlockConfiguration" type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetPublicNetworkBlockOutput `json:"-" xml:"-"`
}

type metadataGetPublicNetworkBlockOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"PublicNetworkBlockConfiguration"`
}

func (c *S3) GetPublicNetworkBlockRequest(input *GetPublicNetworkBlockInput) (req *aws.Request, output *GetPublicNetworkBlockOutput) {
	op := &aws.Operation{
		Name:       "GetPublicNetworkBlock",
		HTTPMethod: "GET",
		HTTPPath:   "/?PublicNetworkBlock",
	}

	if input == nil {
		input = &GetPublicNetworkBlockInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetPublicNetworkBlockOutput{}
	req.Data = output
	return
}

// GetPublicNetworkBlock 获取公网访问控制配置。
func (c *S3) GetPublicNetworkBlock(input *GetPublicNetworkBlockInput) (*GetPublicNetworkBlockOutput, error) {
	req, out := c.GetPublicNetworkBlockRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetPublicNetworkBlockWithContext(ctx aws.Context, input *GetPublicNetworkBlockInput) (*GetPublicNetworkBlockOutput, error) {
	req, out := c.GetPublicNetworkBlockRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type DeletePublicNetworkBlockInput struct {
	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type DeletePublicNetworkBlockOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) DeletePublicNetworkBlockRequest(input *DeletePublicNetworkBlockInput) (req *aws.Request, output *DeletePublicNetworkBlockOutput) {
	op := &aws.Operation{
		Name:       "DeletePublicNetworkBlock",
		HTTPMethod: "DELETE",
		HTTPPath:   "/?PublicNetworkBlock",
	}

	if input == nil {
		input = &DeletePublicNetworkBlockInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeletePublicNetworkBlockOutput{}
	req.Data = output
	return
}

// DeletePublicNetworkBlock 删除公网访问控制配置。
func (c *S3) DeletePublicNetworkBlock(input *DeletePublicNetworkBlockInput) (*DeletePublicNetworkBlockOutput, error) {
	req, out := c.DeletePublicNetworkBlockRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) DeletePublicNetworkBlockWithContext(ctx aws.Context, input *DeletePublicNetworkBlockInput) (*DeletePublicNetworkBlockOutput, error) {
	req, out := c.DeletePublicNetworkBlockRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
