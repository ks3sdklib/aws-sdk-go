package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type PutBucketNotificationInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 存储桶事件通知规则。
	BucketNotification *BucketNotification `locationName:"Notification" type:"structure" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataPutBucketNotificationInput `json:"-" xml:"-"`
}

type metadataPutBucketNotificationInput struct {
	SDKShapeTraits bool `type:"structure" payload:"BucketNotification"`
}

type BucketNotification struct {
	// 事件通知规则信息，每个桶最多可同时配置 10 个事件通知规则。
	Notifications []*Notification `locationName:"Notifications" type:"list"`
}

type Notification struct {
	// 事件通知规则名称，单 UID 内唯一，最长 32 字符，必须以小写字母开头，可跟字母、数字或下划线（[a-zA-Z0-9_]{0,31}）；
	// 重复设置会覆盖。
	RuleId *string `locationName:"RuleId" type:"string"`

	// 事件通知内容推送至客户端地址的方式，取值 POST（默认）、PUT。
	Method *string `locationName:"Method" type:"string"`

	// 设置需要触发消息通知的事件类型，单个规则支持选择多个事件类型。
	Events []string `locationName:"Events" type:"list"`

	// 触发事件通知的对象过滤规则，符合前缀（Prefix）、后缀（Suffix）要求的对象才触发；同时设置前后缀需同时满足，均未设置则匹配桶内所有对象。
	// 单条规则最多 5 个触发路径且路径不可重叠，事件类型相同的不同规则前后缀也不可重叠。
	Resources []*NotificationResource `locationName:"Resources" type:"list"`

	// 回调地址信息，单个规则内最多支持 5 个回调地址。
	Destinations []*NotificationDestination `locationName:"Destinations" type:"list"`

	// 导出推送失败列表报告，推送失败的通知内容每天定时投递至指定桶；
	// 事件推送结果通过响应头 x-kss-eventBridge-status 返回（Base64 编码的 Code: Success/Fail）。
	Report *NotificationReport `locationName:"Report" type:"structure"`
}

type NotificationResource struct {
	// 符合规则的对象前缀，长度 0-1024 字节；不填写前后缀时匹配整个桶内所有对象。
	Prefix *string `locationName:"Prefix" type:"string"`

	// 符合规则的对象后缀，长度 0-1024 字节。
	Suffix *string `locationName:"Suffix" type:"string"`
}

type NotificationDestination struct {
	// 回调地址信息的类型，固定取值：EndPoint。
	DestType *string `locationName:"DestType" type:"string"`

	// 回调地址，KS3 以 JSON 格式将事件消息推送至该地址；支持 HTTP/HTTPS 的 IP+端口、域名、带参数地址，
	// 仅支持公网推送，不支持内网推送。
	CallbackUrl *string `locationName:"CallbackUrl" type:"string"`
}

type NotificationReport struct {
	// 推送的报告类型，仅支持导出推送失败的列表报告，固定取值：failed。
	ReportType *string `locationName:"ReportType" type:"string"`

	// 是否导出并投递失败列表报告，固定取值：true。
	Enabled *bool `locationName:"Enabled" type:"boolean"`

	// 推送失败列表报告投递的桶名称。
	Bucket *string `locationName:"Bucket" type:"string"`

	// 推送失败列表报告投递的目录名称，长度 0-1024 字节，不存在时自动创建。
	Prefix *string `locationName:"Prefix" type:"string"`
}

type PutBucketNotificationOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) PutBucketNotificationRequest(input *PutBucketNotificationInput) (req *aws.Request, output *PutBucketNotificationOutput) {
	op := &aws.Operation{
		Name:       "PutBucketNotification",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}?notification",
	}

	if input == nil {
		input = &PutBucketNotificationInput{}
	}

	req = c.newRequest(op, input, output)
	req.ContentType = "application/json"
	output = &PutBucketNotificationOutput{}
	req.Data = output
	return
}

// PutBucketNotification 设置桶事件通知配置。
func (c *S3) PutBucketNotification(input *PutBucketNotificationInput) (*PutBucketNotificationOutput, error) {
	req, out := c.PutBucketNotificationRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutBucketNotificationWithContext(ctx aws.Context, input *PutBucketNotificationInput) (*PutBucketNotificationOutput, error) {
	req, out := c.PutBucketNotificationRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetBucketNotificationInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetBucketNotificationOutput struct {
	// 存储桶事件通知规则。
	BucketNotification *BucketNotification `locationName:"Notification" type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetBucketNotificationOutput `json:"-" xml:"-"`
}

type metadataGetBucketNotificationOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"BucketNotification"`
}

func (c *S3) GetBucketNotificationRequest(input *GetBucketNotificationInput) (req *aws.Request, output *GetBucketNotificationOutput) {
	op := &aws.Operation{
		Name:       "GetBucketNotification",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?notification",
	}

	if input == nil {
		input = &GetBucketNotificationInput{}
	}

	req = c.newRequest(op, input, output)
	req.ContentType = "application/json"
	output = &GetBucketNotificationOutput{
		BucketNotification: &BucketNotification{},
	}
	req.Data = output
	return
}

// GetBucketNotification 获取桶事件通知配置。
func (c *S3) GetBucketNotification(input *GetBucketNotificationInput) (*GetBucketNotificationOutput, error) {
	req, out := c.GetBucketNotificationRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetBucketNotificationWithContext(ctx aws.Context, input *GetBucketNotificationInput) (*GetBucketNotificationOutput, error) {
	req, out := c.GetBucketNotificationRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type DeleteBucketNotificationInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 删除通知规则后是否立即停止推送。false（默认）：继续推送直至全部推完后再删除规则；true：立即停止推送并彻底删除规则。
	TotalDelete *bool `location:"header" locationName:"x-amz-total-delete" type:"boolean"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type DeleteBucketNotificationOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) DeleteBucketNotificationRequest(input *DeleteBucketNotificationInput) (req *aws.Request, output *DeleteBucketNotificationOutput) {
	op := &aws.Operation{
		Name:       "DeleteBucketNotification",
		HTTPMethod: "DELETE",
		HTTPPath:   "/{Bucket}?notification",
	}

	if input == nil {
		input = &DeleteBucketNotificationInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteBucketNotificationOutput{}
	req.Data = output
	return
}

// DeleteBucketNotification 删除桶事件通知配置。
func (c *S3) DeleteBucketNotification(input *DeleteBucketNotificationInput) (*DeleteBucketNotificationOutput, error) {
	req, out := c.DeleteBucketNotificationRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) DeleteBucketNotificationWithContext(ctx aws.Context, input *DeleteBucketNotificationInput) (*DeleteBucketNotificationOutput, error) {
	req, out := c.DeleteBucketNotificationRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
