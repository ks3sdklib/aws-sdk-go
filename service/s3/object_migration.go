package s3

import (
	"github.com/ks3sdklib/aws-sdk-go/aws"
	"time"
)

type PutObjectMigrationInput struct {
	// 目标桶名。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 目标对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 源桶名。
	SourceBucket *string `location:"uri" locationName:"SourceBucket" type:"string" required:"true"`

	// 源对象 Key。
	SourceKey *string `location:"uri" locationName:"SourceKey" type:"string" required:"true"`

	// 目标文件的存储类型，须与源文件的极速/非极速类型相反。
	StorageClass *string `location:"header" locationName:"x-amz-storage-class" type:"string" required:"true"`

	// 迁移的源文件路径，无需指定，由 SourceBucket 与 SourceKey 自动生成。
	MigrationSource *string `location:"header" locationName:"x-amz-migration-source" type:"string"`

	// 源对象使用客户密钥加密时必需，可选值：AES256、SM4。
	SourceSSECustomerAlgorithm *string `location:"header" locationName:"x-amz-migration-source-server-side-encryption-customer-algorithm" type:"string"`

	// 源对象使用客户密钥加密时必需，须与源对象创建时使用的密钥一致（Base64 编码）。
	SourceSSECustomerKey *string `location:"header" locationName:"x-amz-migration-source-server-side-encryption-customer-key" type:"string"`

	// 源对象使用客户密钥加密时必需，为加密密钥经 Base64 编码后的 MD5 值。
	SourceSSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-migration-source-server-side-encryption-customer-key-MD5" type:"string"`

	// 目标对象使用客户密钥加密时必需，可选值：AES256、SM4。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 目标对象使用客户密钥加密时必需，Base64 编码的加密密钥。
	SSECustomerKey *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key" type:"string"`

	// 目标对象使用客户密钥加密时必需，为加密密钥经 Base64 编码后的 MD5 值。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// 目标对象使用 KS3 托管服务端加密时必需，可选值：AES256、SM4。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type PutObjectMigrationOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) PutObjectMigrationRequest(input *PutObjectMigrationInput) (req *aws.Request, output *PutObjectMigrationOutput) {
	op := &aws.Operation{
		Name:       "PutObjectMigration",
		HTTPMethod: "PUT",
		HTTPPath:   "/{Bucket}/{Key+}?migration",
	}

	if input == nil {
		input = &PutObjectMigrationInput{}
	}

	if input.MigrationSource == nil {
		input.MigrationSource = aws.String(BuildCopySource(input.SourceBucket, input.SourceKey))
	}
	req = c.newRequest(op, input, output)
	output = &PutObjectMigrationOutput{}
	req.Data = output
	return
}

// PutObjectMigration 发起对象迁移任务。
func (c *S3) PutObjectMigration(input *PutObjectMigrationInput) (*PutObjectMigrationOutput, error) {
	req, out := c.PutObjectMigrationRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) PutObjectMigrationWithContext(ctx aws.Context, input *PutObjectMigrationInput) (*PutObjectMigrationOutput, error) {
	req, out := c.PutObjectMigrationRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type GetObjectMigrationInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type GetObjectMigrationOutput struct {
	// 单个迁移任务的参数。
	MigrationConfiguration *MigrationConfiguration `locationName:"Migration" type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataGetObjectMigrationOutput `json:"-" xml:"-"`
}

type metadataGetObjectMigrationOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"MigrationConfiguration"`
}

type MigrationConfiguration struct {
	// 任务状态。
	Status *string `locationName:"Status" type:"string"`

	// 迁移失败原因，只有任务状态为 Failed 才会返回该参数。
	MigrationFailure *MigrationFailure `locationName:"MigrationFailure" type:"structure"`

	// 迁移任务的操作信息，包含源文件路径、目标文件路径和转换的存储类型。
	Operation *MigrationOperation `locationName:"Operation" type:"structure"`

	// 任务创建时间，ISO 8601 格式（UTC）。
	CreationTime *time.Time `locationName:"CreationTime" type:"timestamp" timestampFormat:"iso8601"`

	// 任务终止时间，ISO 8601 格式（UTC）。
	TerminationTime *time.Time `locationName:"TerminationTime" type:"timestamp" timestampFormat:"iso8601"`
}

type MigrationFailure struct {
	// 失败的响应码，只有任务状态为 Failed 才会返回该参数。
	Code *string `locationName:"Code" type:"string"`

	// 失败的详细信息，只有任务状态为 Failed 才会返回该参数。
	Reason *string `locationName:"Reason" type:"string"`
}

type MigrationOperation struct {
	// 源文件路径。
	MigrationSource *string `locationName:"MigrationSource" type:"string"`

	// 目标文件路径。
	MigrationDest *string `locationName:"MigrationDest" type:"string"`

	// 设置的转换存储类型信息。
	StorageClass *string `locationName:"StorageClass" type:"string"`
}

func (c *S3) GetObjectMigrationRequest(input *GetObjectMigrationInput) (req *aws.Request, output *GetObjectMigrationOutput) {
	op := &aws.Operation{
		Name:       "GetObjectMigration",
		HTTPMethod: "GET",
		HTTPPath:   "/{Bucket}/{Key+}?migration",
	}

	if input == nil {
		input = &GetObjectMigrationInput{}
	}

	req = c.newRequest(op, input, output)
	output = &GetObjectMigrationOutput{}
	req.Data = output
	return
}

// GetObjectMigration 获取对象迁移任务。
func (c *S3) GetObjectMigration(input *GetObjectMigrationInput) (*GetObjectMigrationOutput, error) {
	req, out := c.GetObjectMigrationRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) GetObjectMigrationWithContext(ctx aws.Context, input *GetObjectMigrationInput) (*GetObjectMigrationOutput, error) {
	req, out := c.GetObjectMigrationRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
