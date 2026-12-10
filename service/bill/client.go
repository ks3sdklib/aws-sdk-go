// Package bill 提供 KS3 计量 API 客户端，使用独立的计量 endpoint 与 V4 头签名。
package bill

import (
	"fmt"
	"strings"

	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/internal/apierr"
	"github.com/ks3sdklib/aws-sdk-go/internal/protocol/body"
	"github.com/ks3sdklib/aws-sdk-go/internal/signer/v4"
)

const (
	// DefaultEndpoint 是计量 API 的默认访问域名。
	DefaultEndpoint = "ks3bill.api.ksyun.com"
	// DefaultRegion 是计量 API 的默认区域。
	DefaultRegion = "BEIJING"
)

// BillClient 是 KS3 计量 API 客户端。
type BillClient struct {
	*aws.Service
}

// New 创建计量 API 客户端。
//
// Endpoint 为空时使用 DefaultEndpoint，Region 为空时使用 DefaultRegion；
// 计量接口固定使用 V4 头签名（service name 为 ks3bill）。
func New(config *aws.Config) *BillClient {
	cfg := aws.DefaultConfig.Merge(config)
	if cfg.Endpoint == "" {
		cfg.Endpoint = DefaultEndpoint
	}
	if cfg.Region == "" {
		cfg.Region = DefaultRegion
	}

	service := &aws.Service{
		Config:      cfg,
		ServiceName: "ks3bill",
		APIVersion:  "v1",
	}
	service.Initialize()
	service.SigningName = "ks3bill"
	service.SigningRegion = cfg.Region

	service.Handlers.Sign.PushBack(v4.Sign)
	service.Handlers.Build.PushBack(body.Build)
	service.Handlers.Validate.PushBack(validateBillTime)
	service.Handlers.Unmarshal.PushBack(body.UnmarshalBody)
	service.Handlers.UnmarshalMeta.PushBack(body.UnmarshalMeta)
	service.Handlers.UnmarshalError.PushBack(body.UnmarshalError)

	return &BillClient{service}
}

// newRequest 构造计量请求，统一按 JSON 响应与 ks3bill 请求类型处理。
func (c *BillClient) newRequest(op *aws.Operation, params, data interface{}) *aws.Request {
	req := aws.NewRequest(c.Service, op, params, data)
	req.RequestType = "ks3bill"
	req.ContentType = "application/json"
	return req
}

// normalizeBillTime 将 8 位日期补全为 yyyyMMddHHmm：开始时间补 0000，结束时间补 2359。
// 12 位的值原样返回，其他位数返回非法参数错误。
func normalizeBillTime(t *string, start bool) (*string, error) {
	if t == nil || aws.ToString(t) == "" {
		return t, nil
	}
	paramName := "endTime"
	if start {
		paramName = "startTime"
	}
	s := strings.TrimSpace(aws.ToString(t))
	switch len(s) {
	case 8:
		if start {
			return aws.String(s + "0000"), nil
		}
		return aws.String(s + "2359"), nil
	case 12:
		return aws.String(s), nil
	}
	return t, apierr.New("InvalidParameter",
		fmt.Sprintf("param %s(%s) format error, the valid format is yyyyMMdd or yyyyMMddHHmm", paramName, aws.ToString(t)), nil)
}

// validateBillTime 在请求构建前补全并校验 StartTime/EndTime 位数。
func validateBillTime(r *aws.Request) {
	var start, end **string
	switch in := r.Params.(type) {
	case *QueryKs3DataInput:
		start, end = &in.StartTime, &in.EndTime
	case *QueryBucketRankInput:
		start, end = &in.StartTime, &in.EndTime
	case *QueryKs3CapacityInput:
		start, end = &in.StartTime, &in.EndTime
	case *QueryKs3TopDataInput:
		start, end = &in.StartTime, &in.EndTime
	default:
		return
	}
	s, err := normalizeBillTime(*start, true)
	if err != nil {
		r.Error = err
		return
	}
	*start = s
	e, err := normalizeBillTime(*end, false)
	if err != nil {
		r.Error = err
		return
	}
	*end = e
}

// defaultDateType 时间粒度为空时默认按天（Day）。
func defaultDateType(t *string) *string {
	if t == nil || aws.ToString(t) == "" {
		return aws.String("Day")
	}
	return t
}
