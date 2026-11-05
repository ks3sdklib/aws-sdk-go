package s3

import (
	"io"

	"github.com/ks3sdklib/aws-sdk-go/aws"
)

// SelectObjectContentInput 对象内容查询的输入参数
type SelectObjectContentInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象键。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 查询请求配置。
	SelectRequest *SelectRequest `locationName:"SelectRequest" type:"structure" required:"true"`

	// 设置扩展请求头。如果现有字段不支持设置所需的请求头，您可以通过此字段进行设置。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 设置扩展查询参数。如果现有字段不支持设置所需的查询参数，您可以通过此字段进行设置。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataSelectObjectContentInput `json:"-" xml:"-"`
}

type metadataSelectObjectContentInput struct {
	SDKShapeTraits bool `type:"structure" payload:"SelectRequest"`
}

// SelectRequest 对象内容查询请求配置
type SelectRequest struct {
	// SQL 查询表达式，最大 16KB(UTF-8 字节)。
	Expression *string `locationName:"Expression" type:"string" required:"true"`

	// 表达式类型，固定取值 SQL。
	ExpressionType *string `locationName:"ExpressionType" type:"string" required:"true"`

	// 输入序列化配置，描述待检索对象格式。
	InputSerialization *InputSerialization `locationName:"InputSerialization" type:"structure" required:"true"`

	// 输出序列化配置，描述检索结果格式。
	OutputSerialization *OutputSerialization `locationName:"OutputSerialization" type:"structure" required:"true"`
}

// InputSerialization 输入序列化配置
type InputSerialization struct {
	// CSV 输入格式配置，与 JSON 二选一。
	CSV *CSVInputOptions `locationName:"CSV" type:"structure"`

	// JSON 输入格式配置，与 CSV 二选一。
	JSON *JSONInputOptions `locationName:"JSON" type:"structure"`
}

// CSVInputOptions CSV 输入格式配置
type CSVInputOptions struct {
	// 表头信息，NONE(无表头)/USE(有表头且用于检索)/IGNORE(有表头但不用于检索)。
	FileHeaderInfo *string `locationName:"FileHeaderInfo" type:"string"`

	// 记录分隔符，默认 \n。
	RecordDelimiter *string `locationName:"RecordDelimiter" type:"string"`

	// 字段分隔符，默认 ,。
	FieldDelimiter *string `locationName:"FieldDelimiter" type:"string"`

	// 引用符，默认 "。
	QuoteCharacter *string `locationName:"QuoteCharacter" type:"string"`

	// 引用转义符，默认 "。
	QuoteEscapeCharacter *string `locationName:"QuoteEscapeCharacter" type:"string"`

	// 注释行起始字符，默认 #。
	Comments *string `locationName:"Comments" type:"string"`
}

// JSONInputOptions JSON 输入格式配置
type JSONInputOptions struct {
	// JSON 文件类型，DOCUMENT(单个独立对象)/LINES(每行一个独立对象)。
	Type *string `locationName:"Type" type:"string" required:"true"`
}

// OutputSerialization 输出序列化配置
type OutputSerialization struct {
	// CSV 输出格式配置，与 JSON 二选一。
	CSV *CSVOutputOptions `locationName:"CSV" type:"structure"`

	// JSON 输出格式配置，与 CSV 二选一。
	JSON *JSONOutputOptions `locationName:"JSON" type:"structure"`
}

// CSVOutputOptions CSV 输出格式配置
type CSVOutputOptions struct {
	// 输出是否用引用符转义，ALWAYS(总是)/ASNEEDED(默认，按需)。
	QuoteFields *string `locationName:"QuoteFields" type:"string"`

	// 记录分隔符，默认 \n。
	RecordDelimiter *string `locationName:"RecordDelimiter" type:"string"`

	// 字段分隔符，默认 ,。
	FieldDelimiter *string `locationName:"FieldDelimiter" type:"string"`

	// 引用符，默认 "。
	QuoteCharacter *string `locationName:"QuoteCharacter" type:"string"`

	// 引用转义符，默认 "。
	QuoteEscapeCharacter *string `locationName:"QuoteEscapeCharacter" type:"string"`
}

// JSONOutputOptions JSON 输出格式配置
type JSONOutputOptions struct {
	// 记录分隔符，默认 \n。
	RecordDelimiter *string `locationName:"RecordDelimiter" type:"string"`
}

// SelectObjectContentOutput 对象内容查询的输出参数
type SelectObjectContentOutput struct {
	// 查询结果流，读取后须关闭。
	Body io.ReadCloser `type:"blob"`

	// http响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// http响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataSelectObjectContentOutput `json:"-" xml:"-"`
}

type metadataSelectObjectContentOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"Body"`
}

// SelectObjectContentRequest 对象内容查询操作的请求。
func (c *S3) SelectObjectContentRequest(input *SelectObjectContentInput) (req *aws.Request, output *SelectObjectContentOutput) {
	op := &aws.Operation{
		Name:       "SelectObjectContent",
		HTTPMethod: "POST",
		HTTPPath:   "/{Bucket}/{Key+}?select&select-type=2",
	}

	if input == nil {
		input = &SelectObjectContentInput{}
	}

	// ExpressionType 未设置时默认填充 SQL。
	if input.SelectRequest != nil && input.SelectRequest.ExpressionType == nil {
		input.SelectRequest.ExpressionType = aws.String("SQL")
	}

	req = c.newRequest(op, input, output)
	output = &SelectObjectContentOutput{}
	req.Data = output
	return
}

// SelectObjectContent 对指定对象执行 SQL 查询，服务端过滤后流式返回符合条件的结果数据。
func (c *S3) SelectObjectContent(input *SelectObjectContentInput) (*SelectObjectContentOutput, error) {
	req, out := c.SelectObjectContentRequest(input)
	err := req.Send()
	return out, err
}

// SelectObjectContentWithContext 对指定对象执行 SQL 查询，支持传入上下文。
func (c *S3) SelectObjectContentWithContext(ctx aws.Context, input *SelectObjectContentInput) (*SelectObjectContentOutput, error) {
	req, out := c.SelectObjectContentRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
