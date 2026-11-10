package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

// ProcessObjectInput 同步持久化处理（如图片或视频处理结果另存）的输入参数
type ProcessObjectInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象的Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 数据处理参数，可用于图片或视频处理。
	// 视频处理如 video/snapshot,t_10000,f_png,w_800,h_600|sys/saveas,b_<base64>,o_<base64>。
	Process *string `type:"string"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataProcessObjectInput `json:"-" xml:"-"`
}

type metadataProcessObjectInput struct {
	SDKShapeTraits bool `type:"structure"`
}

// ProcessObjectOutput 同步持久化处理的输出参数
type ProcessObjectOutput struct {
	// 持久化处理结果。
	ProcessObjectResult *ProcessObjectResult `locationName:"ProcessObjectResult" type:"structure"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataProcessObjectOutput `json:"-" xml:"-"`
}

type metadataProcessObjectOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"ProcessObjectResult"`
}

// ProcessObjectResult 持久化处理结果
type ProcessObjectResult struct {
	// 处理后文件大小。
	FileSize *int64 `locationName:"fileSize" type:"integer"`

	// 处理状态。
	Status *string `locationName:"status" type:"string"`

	// 目标存储桶名称。
	Bucket *string `locationName:"bucket" type:"string"`

	// 目标对象Key。
	Object *string `locationName:"object" type:"string"`

	// 转换成功的对象列表。
	SucceededItems []*string `locationName:"succeededItems" type:"list"`

	// 转换失败的对象列表。
	Errors []*ProcessObjectError `locationName:"errors" type:"list"`
}

// ProcessObjectError 转换失败的对象信息
type ProcessObjectError struct {
	// 对象Key。
	Key *string `locationName:"key" type:"string"`

	// 错误码。
	Code *int64 `locationName:"code" type:"integer"`

	// 错误信息。
	Message *string `locationName:"message" type:"string"`

	// 请求ID。
	RequestId *string `locationName:"requestId" type:"string"`
}

// buildProcessObjectBody 构造同步持久化处理的请求体：x-kss-process=<处理参数>。
func buildProcessObjectBody(r *aws.Request) {
	if r.Params != nil {
		if input, ok := r.Params.(*ProcessObjectInput); ok && input.Process != nil {
			r.SetBufferBody([]byte("x-kss-process=" + *input.Process))
			r.HTTPRequest.Header.Set("Content-Type", "text/plain")
		}
	}
}

// ProcessObjectRequest 同步持久化处理操作的请求。
func (c *S3) ProcessObjectRequest(input *ProcessObjectInput) (req *aws.Request, output *ProcessObjectOutput) {
	op := &aws.Operation{
		Name:       "ProcessObject",
		HTTPMethod: "POST",
		HTTPPath:   "/{Bucket}/{Key+}?x-kss-process",
	}

	if input == nil {
		input = &ProcessObjectInput{}
	}

	req = c.newRequest(op, input, output)
	req.Handlers.Build.PushBack(buildProcessObjectBody)
	req.ContentType = "application/json"
	output = &ProcessObjectOutput{
		ProcessObjectResult: &ProcessObjectResult{},
	}
	req.Data = output
	return
}

// ProcessObject 对对象进行同步持久化处理（如图片或视频处理并另存为）。
func (c *S3) ProcessObject(input *ProcessObjectInput) (*ProcessObjectOutput, error) {
	req, out := c.ProcessObjectRequest(input)
	err := req.Send()
	return out, err
}

// ProcessObjectWithContext 对对象进行同步持久化处理，支持传入上下文。
func (c *S3) ProcessObjectWithContext(ctx aws.Context, input *ProcessObjectInput) (*ProcessObjectOutput, error) {
	req, out := c.ProcessObjectRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// AsyncProcessObjectInput 异步媒体处理（如视频转码）的输入参数
type AsyncProcessObjectInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象的Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 数据处理参数，可用于图片或视频处理。
	// 视频处理如 video/convert,f_mp4,vcodec_h265,s_1920x1080,vb_2000000|sys/saveas,b_<base64>,o_<base64>|callback,url_<base64>。
	Process *string `type:"string"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataAsyncProcessObjectInput `json:"-" xml:"-"`
}

type metadataAsyncProcessObjectInput struct {
	SDKShapeTraits bool `type:"structure"`
}

// AsyncProcessObjectOutput 异步媒体处理的输出参数
type AsyncProcessObjectOutput struct {
	// 异步媒体处理结果。
	AsyncProcessObjectResult *AsyncProcessObjectResult `locationName:"AsyncProcessObjectResult" type:"structure"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataAsyncProcessObjectOutput `json:"-" xml:"-"`
}

type metadataAsyncProcessObjectOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"AsyncProcessObjectResult"`
}

// AsyncProcessObjectResult 异步媒体处理结果
type AsyncProcessObjectResult struct {
	// 请求唯一标识。
	RequestId *string `locationName:"requestId" type:"string"`

	// 异步任务ID，用于查询任务状态。
	ProcessId *string `locationName:"processId" type:"string"`
}

// buildAsyncProcessObjectBody 构造异步媒体处理的请求体：x-kss-async-process=<处理参数>。
func buildAsyncProcessObjectBody(r *aws.Request) {
	if r.Params != nil {
		if input, ok := r.Params.(*AsyncProcessObjectInput); ok && input.Process != nil {
			r.SetBufferBody([]byte("x-kss-async-process=" + *input.Process))
			r.HTTPRequest.Header.Set("Content-Type", "text/plain")
		}
	}
}

// AsyncProcessObjectRequest 异步媒体处理操作的请求。
func (c *S3) AsyncProcessObjectRequest(input *AsyncProcessObjectInput) (req *aws.Request, output *AsyncProcessObjectOutput) {
	op := &aws.Operation{
		Name:       "AsyncProcessObject",
		HTTPMethod: "POST",
		HTTPPath:   "/{Bucket}/{Key+}?x-kss-async-process",
	}

	if input == nil {
		input = &AsyncProcessObjectInput{}
	}

	req = c.newRequest(op, input, output)
	req.Handlers.Build.PushBack(buildAsyncProcessObjectBody)
	req.ContentType = "application/json"
	output = &AsyncProcessObjectOutput{
		AsyncProcessObjectResult: &AsyncProcessObjectResult{},
	}
	req.Data = output
	return
}

// AsyncProcessObject 对对象进行异步媒体处理（如视频转码）。
func (c *S3) AsyncProcessObject(input *AsyncProcessObjectInput) (*AsyncProcessObjectOutput, error) {
	req, out := c.AsyncProcessObjectRequest(input)
	err := req.Send()
	return out, err
}

// AsyncProcessObjectWithContext 对对象进行异步媒体处理，支持传入上下文。
func (c *S3) AsyncProcessObjectWithContext(ctx aws.Context, input *AsyncProcessObjectInput) (*AsyncProcessObjectOutput, error) {
	req, out := c.AsyncProcessObjectRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// GetAsyncProcessInput 查看异步媒体处理任务的输入参数
type GetAsyncProcessInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 异步任务ID。
	ProcessId *string `location:"querystring" locationName:"processId" type:"string" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

// GetAsyncProcessOutput 查看异步媒体处理任务的输出参数
type GetAsyncProcessOutput struct {
	// 异步任务详情。
	AsyncProcessResult *AsyncProcessResult `locationName:"asyncProcess" type:"structure"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetAsyncProcessOutput `json:"-" xml:"-"`
}

type metadataGetAsyncProcessOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"AsyncProcessResult"`
}

// AsyncProcessResult 异步媒体处理任务详情
type AsyncProcessResult struct {
	// 请求唯一标识。
	RequestId *string `locationName:"requestId" type:"string"`

	// 任务唯一标识符。
	ProcessId *string `locationName:"processId" type:"string"`

	// 任务状态，取值：Pending（等待执行）、Running（处理中）、Succeeded（成功）、Failed（失败）。
	Status *string `locationName:"status" type:"string"`

	// 错误码，仅在任务失败时有值。
	Code *string `locationName:"code" type:"string"`

	// 错误描述信息，仅在任务失败时有值。
	Message *string `locationName:"message" type:"string"`

	// 任务类型，如 MediaConvert。
	ProcessType *string `locationName:"processType" type:"string"`

	// 任务开始时间，ISO 8601格式的UTC时间。
	StartTime *string `locationName:"startTime" type:"string"`

	// 任务结束时间，ISO 8601格式的UTC时间。
	EndTime *string `locationName:"endTime" type:"string"`

	// 源文件所在的存储桶名称。
	BucketName *string `locationName:"bucketName" type:"string"`

	// 源文件在存储桶中的对象键。
	ObjectKey *string `locationName:"objectKey" type:"string"`

	// 转码参数，包含视频和音频的编码设置。
	Params map[string]interface{} `locationName:"params" type:"map"`

	// 输出文件的保存位置配置。
	SaveAs *AsyncProcessSaveAs `locationName:"saveAs" type:"structure"`

	// 输出文件列表。
	Outputs []*AsyncProcessOutput `locationName:"outputs" type:"list"`

	// 回调URL，任务完成后会向该地址发送通知。
	CallbackUrl *string `locationName:"callbackUrl" type:"string"`
}

// AsyncProcessSaveAs 输出文件的保存位置配置
type AsyncProcessSaveAs struct {
	// 输出文件所在的存储桶名称。
	BucketName *string `locationName:"bucketName" type:"string"`

	// 输出文件在存储桶中的对象键。
	ObjectKey *string `locationName:"objectKey" type:"string"`

	// 输出文件的存储类型。
	StorageClass *string `locationName:"storageClass" type:"string"`
}

// AsyncProcessOutput 单个输出文件信息
type AsyncProcessOutput struct {
	// 输出文件所在的存储桶名称。
	BucketName *string `locationName:"bucketName" type:"string"`

	// 输出文件在存储桶中的对象键。
	ObjectKey *string `locationName:"objectKey" type:"string"`
}

// GetAsyncProcessRequest 查看异步媒体处理任务操作的请求。
func (c *S3) GetAsyncProcessRequest(input *GetAsyncProcessInput) (req *aws.Request, output *GetAsyncProcessOutput) {
	op := &aws.Operation{
		Name:       "GetAsyncProcess",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?asyncProcess",
	}

	if input == nil {
		input = &GetAsyncProcessInput{}
	}

	req = c.newRequest(op, input, output)
	req.ContentType = "application/json"
	output = &GetAsyncProcessOutput{
		AsyncProcessResult: &AsyncProcessResult{},
	}
	req.Data = output
	return
}

// GetAsyncProcess 查看异步媒体处理任务。
func (c *S3) GetAsyncProcess(input *GetAsyncProcessInput) (*GetAsyncProcessOutput, error) {
	req, out := c.GetAsyncProcessRequest(input)
	err := req.Send()
	return out, err
}

// GetAsyncProcessWithContext 查看异步媒体处理任务，支持传入上下文。
func (c *S3) GetAsyncProcessWithContext(ctx aws.Context, input *GetAsyncProcessInput) (*GetAsyncProcessOutput, error) {
	req, out := c.GetAsyncProcessRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

// ListAsyncProcessInput 列举异步媒体处理任务的输入参数
type ListAsyncProcessInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 任务类型，如 mediaConvert。
	ProcessType *string `location:"querystring" locationName:"processType" type:"string"`

	// 按对象Key前缀过滤。
	Prefix *string `location:"querystring" locationName:"prefix" type:"string"`

	// 按任务状态过滤，取值：Pending/Running/Succeeded/Failed。
	Status *string `location:"querystring" locationName:"status" type:"string"`

	// 每页最大返回数，取值范围(0, 1000]。
	MaxResults *string `location:"querystring" locationName:"maxResults" type:"string"`

	// 分页token，用于获取下一页数据。
	NextToken *string `location:"querystring" locationName:"nextToken" type:"string"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

// ListAsyncProcessOutput 列举异步媒体处理任务的输出参数
type ListAsyncProcessOutput struct {
	// 列举异步任务结果。
	ListAsyncProcessResult *ListAsyncProcessResult `locationName:"ListAsyncProcessResult" type:"structure"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataListAsyncProcessOutput `json:"-" xml:"-"`
}

type metadataListAsyncProcessOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"ListAsyncProcessResult"`
}

// ListAsyncProcessResult 列举异步任务结果
type ListAsyncProcessResult struct {
	// 异步任务列表。
	AsyncProcesses []*AsyncProcessResult `locationName:"asyncProcesses" type:"list"`

	// 请求唯一标识。
	RequestId *string `locationName:"requestId" type:"string"`

	// 分页token，为空表示无下一页。
	NextToken *string `locationName:"nextToken" type:"string"`

	// 本页最大返回数。
	MaxResults *string `locationName:"maxResults" type:"string"`
}

// ListAsyncProcessRequest 列举异步媒体处理任务操作的请求。
func (c *S3) ListAsyncProcessRequest(input *ListAsyncProcessInput) (req *aws.Request, output *ListAsyncProcessOutput) {
	op := &aws.Operation{
		Name:       "ListAsyncProcess",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}?asyncProcess",
	}

	if input == nil {
		input = &ListAsyncProcessInput{}
	}

	req = c.newRequest(op, input, output)
	req.ContentType = "application/json"
	output = &ListAsyncProcessOutput{
		ListAsyncProcessResult: &ListAsyncProcessResult{},
	}
	req.Data = output
	return
}

// ListAsyncProcess 列举异步媒体处理任务。
func (c *S3) ListAsyncProcess(input *ListAsyncProcessInput) (*ListAsyncProcessOutput, error) {
	req, out := c.ListAsyncProcessRequest(input)
	err := req.Send()
	return out, err
}

// ListAsyncProcessWithContext 列举异步媒体处理任务，支持传入上下文。
func (c *S3) ListAsyncProcessWithContext(ctx aws.Context, input *ListAsyncProcessInput) (*ListAsyncProcessOutput, error) {
	req, out := c.ListAsyncProcessRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
