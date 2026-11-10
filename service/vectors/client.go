// Package vectors 提供 KS3 向量桶服务客户端。
package vectors

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/internal/protocol/rest"
	"github.com/ks3sdklib/aws-sdk-go/internal/signer/v4"
)

// VectorsClient 是 KS3 向量桶服务客户端。
type VectorsClient struct {
	*aws.Service
}

// New 返回一个新的向量桶客户端。
func New(config *aws.Config) *VectorsClient {
	service := &aws.Service{
		Config:      aws.DefaultConfig.Merge(config),
		ServiceName: "s3vectors",
	}
	service.Initialize()

	service.Handlers.Sign.PushBack(v4.Sign)

	service.Handlers.Build.PushBack(rest.Build)
	service.Handlers.Build.PushBack(buildJSONBody)

	service.Handlers.UnmarshalMeta.PushBack(rest.UnmarshalMeta)
	service.Handlers.Unmarshal.PushBack(unmarshalJSONBody)
	service.Handlers.UnmarshalError.PushBack(unmarshalJSONError)

	return &VectorsClient{service}
}

// newRequest 构造向量桶请求。
func (c *VectorsClient) newRequest(op *aws.Operation, params, data interface{}) *aws.Request {
	return aws.NewRequest(c.Service, op, params, data)
}
