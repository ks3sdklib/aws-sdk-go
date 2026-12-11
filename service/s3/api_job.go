package s3

import (
	"github.com/google/uuid"
	"github.com/ks3sdklib/aws-sdk-go/aws"
)

type CreateJobInput struct {
	// 批量处理任务配置。
	CreateJobRequest *CreateJobRequest `locationName:"CreateJobRequest" type:"structure" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataCreateJobInput `json:"-" xml:"-"`
}

type metadataCreateJobInput struct {
	SDKShapeTraits bool `type:"structure" payload:"CreateJobRequest"`

	AutoFillMD5 bool
}

type CreateJobRequest struct {
	// 任务描述。长度范围 0-256 字节，仅支持字母、数字、中文、下划线（_）和横线（-）。
	Description *string `locationName:"Description" type:"string"`

	// 待处理的文件信息。
	Manifest *JobManifest `locationName:"Manifest" type:"structure" required:"true"`

	// 要执行的具体操作，支持批量解冻、修改 ACL、删除、打包压缩、管理对象标签、转换同城冗余；单个任务只能设置一种操作类型。
	Operation *JobOperation `locationName:"Operation" type:"structure" required:"true"`

	// 任务优先级，取值越大优先级越高，取值范围 0-2147483647。
	Priority *int64 `locationName:"Priority" type:"integer" required:"true"`

	// 任务完成报告。仅支持导出操作失败列表报告。
	Report *JobReport `locationName:"Report" type:"structure" required:"true"`

	// 每个请求唯一的 token（1-64 字节，仅支持数字、字母、横线），用于避免重复发起任务；同一 UID 下必须唯一，且不能与近 48 小时内已删除规则的 token 重复。
	ClientRequestToken *string `locationName:"ClientRequestToken" type:"string" required:"true"`
}

type JobOperation struct {
	// 批量设置 ACL 的具体参数。
	KS3PutObjectAcl *KS3PutObjectAcl `locationName:"KS3PutObjectAcl" type:"structure"`

	// 对归档类型文件批量执行解冻操作的具体参数。
	KS3RestoreObject *KS3RestoreObject `locationName:"KS3RestoreObject" type:"structure"`

	// 批量删除操作的具体参数，取值置空即可。
	KS3DeleteObject *KS3DeleteObject `locationName:"KS3DeleteObject" useEmpty:"true" type:"structure"`

	// 对本地冗余类型文件批量执行转同城冗余操作的具体参数。
	KS3PutObjectDataRedundancyTransition *KS3PutObjectDataRedundancyTransition `locationName:"KS3PutObjectDataRedundancyTransition" type:"structure"`

	// 批量将桶内文件异步预热至加速器，置空即可。
	KS3AsyncWarmup *KS3AsyncWarmup `locationName:"KS3AsyncWarmup" useEmpty:"true" type:"structure"`

	// 对文件批量执行打包压缩操作的具体参数。
	KS3CompressObject *KS3CompressObject `locationName:"KS3CompressObject" type:"structure"`

	// 替换对象所有标签的具体参数。
	KS3PutObjectTagging *KS3PutObjectTagging `locationName:"KS3PutObjectTagging" type:"structure"`

	// 删除对象全部标签的具体参数，批量删除标签时置空即可。
	KS3DeleteObjectTagging *KS3DeleteObjectTagging `locationName:"KS3DeleteObjectTagging" useEmpty:"true" type:"structure"`
}

type KS3PutObjectTagging struct {
	// 标签根节点。
	Tagging *Tagging `locationName:"Tagging" type:"structure"`
}

type KS3DeleteObjectTagging struct {
}

type KS3CompressObject struct {
	// 打包文件的压缩格式，支持 zip、tar、tar.gz 格式，默认 zip。
	Format *string `locationName:"Format" type:"string"`

	// 打包时单个文件出错是否忽略错误继续打包，true 忽略并继续，false 终止任务且不返回压缩包，默认 false。
	IgnoreError *bool `locationName:"IgnoreError" type:"boolean"`

	// 打包完成后，输出打包文件的具体路径。
	Output *CompressOutput `locationName:"Output" type:"structure"`
}

type CompressOutput struct {
	// 输出打包文件的桶名称，格式示例：krn:ksc:ks3:::bucketname。
	Bucket *string `locationName:"Bucket" type:"string"`

	// 输出打包文件的前缀，若桶内不存在该目录会自动创建后拼接 ObjectName 投递，取值范围 0-512 字节。
	Prefix *string `locationName:"Prefix" type:"string"`

	// 输出打包文件的名称，不能带斜杠（/），未指定时以固定命名投递至指定路径，取值范围 0-512 字节。
	ObjectName *string `locationName:"ObjectName" type:"string"`
}

type KS3RestoreObject struct {
	// 表示需要解冻的存储类型。
	StorageClass *string `locationName:"StorageClass" type:"string"`

	// 设置解冻优先级。
	Tier *string `locationName:"Tier" type:"string"`

	// 设置解冻持续时间。
	Days *int64 `locationName:"Days" type:"integer"`
}

type KS3PutObjectAcl struct {
	// 预定义 ACL，针对所有用户生效，取值 private（仅拥有者可读写）、public-read（任何人可读）。
	CannedAccessControlList *string `locationName:"CannedAccessControlList" type:"string"`

	// 针对指定用户设置 ACL 权限。
	AccessControlList *JobAccessControlList `locationName:"AccessControlList" type:"structure"`
}

type JobAccessControlList struct {
	// 包含被授权者及其 ACL 信息，最多支持 100 条授权规则。
	Grants []*JobGrant `locationName:"Grant" type:"list" flattened:"true"`
}

type JobGrant struct {
	// 被授权者的账号（UID）信息，单个 Grantee 仅支持一个账号，且仅支持针对 UID 授予 ACL 权限。
	Grantee *string `locationName:"Grantee" type:"string"`

	// 授予被授权者的权限，取值 FULL_CONTROL（读写）、READ（只读）。
	Permission *string `locationName:"Permission" type:"string"`
}

type KS3DeleteObject struct {
}

type KS3AsyncWarmup struct {
}

type KS3PutObjectDataRedundancyTransition struct {
	// 文件的冗余类型。
	DataRedundancyType *string `locationName:"DataRedundancyType" type:"string"`
}

type JobManifest struct {
	// 待处理的文件位置信息。
	Location *ManifestLocation `locationName:"Location" type:"structure"`

	// 描述待处理文件列表的格式信息。
	Spec *ManifestSpec `locationName:"Spec" type:"structure"`
}

type ManifestLocation struct {
	// 指定需要进行批量操作的桶或前缀，单个规则可设置多个 Filter 对不同桶的不同前缀批量处理，最多 100 个。
	Filters []*LocationFilter `locationName:"Filter" type:"list" flattened:"true"`
}

type LocationFilter struct {
	// 指定需要进行批量操作的桶的资源标识符，格式 krn:ksc:ks3:::bucketname；单个 Filter 仅支持一个桶名，多个桶需设置多个 Filter。
	Bucket *string `locationName:"Bucket" type:"string"`

	// 指定需要进行批量操作的前缀，单个 Filter 内可填多个（最多 1000 个）且不支持重叠，为空表示对桶内全部文件操作。
	Prefixes []string `locationName:"Prefix" type:"list" flattened:"true"`
}

type ManifestSpec struct {
	// 指定待处理文件列表的格式信息。固定取值：KS3BatchOperations_Bucket_V1。
	Format *string `locationName:"Format" type:"string"`
}

type JobReport struct {
	// 任务完成报告的投递存储桶。
	Bucket *string `locationName:"Bucket" type:"string"`

	// 任务完成报告投递的前缀信息。
	Prefix *string `locationName:"Prefix" type:"string"`

	// 任务完成报告内容类型。固定取值：FailedTasksOnly。
	ReportScope *string `locationName:"ReportScope" type:"string"`

	// 是否输出任务完成报告，true 输出，false 不输出。
	Enabled *bool `locationName:"Enabled" type:"boolean"`
}

type CreateJobOutput struct {
	// 包含任务 ID 的结果。
	CreateJobResult *CreateJobResult `locationName:"CreateJobResult" type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataCreateJobOutput `json:"-" xml:"-"`
}

type metadataCreateJobOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"CreateJobResult"`
}

type CreateJobResult struct {
	// 任务 ID，每个任务唯一，创建成功后由 KS3 自动返回，值与请求参数 ClientRequestToken 一致。
	JobId *string `locationName:"JobId" type:"string"`
}

func (c *S3) CreateJobRequest(input *CreateJobInput) (req *aws.Request, output *CreateJobOutput) {
	op := &aws.Operation{
		Name:       "CreateJob",
		HTTPMethod: "PUT",
		HTTPPath:   "/?jobs",
	}

	if input == nil {
		input = &CreateJobInput{}
	}

	if IsEmpty(input.CreateJobRequest.ClientRequestToken) {
		input.CreateJobRequest.ClientRequestToken = aws.String(uuid.NewString())
	}

	input.AutoFillMD5 = true
	req = c.newRequest(op, input, output)
	output = &CreateJobOutput{}
	req.Data = output
	return
}

// CreateJob 创建批量处理任务。
func (c *S3) CreateJob(input *CreateJobInput) (*CreateJobOutput, error) {
	req, out := c.CreateJobRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) CreateJobWithContext(ctx aws.Context, input *CreateJobInput) (*CreateJobOutput, error) {
	req, out := c.CreateJobRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type DescribeJobInput struct {
	// 任务 ID。创建批量处理任务（CreateJob）成功后返回，每个任务唯一。
	JobId *string `location:"querystring" locationName:"jobId" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type DescribeJobOutput struct {
	// 批量处理任务信息。
	DescribeJobResult *DescribeJobResult `locationName:"DescribeJobResult" type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataDescribeJobOutput `json:"-" xml:"-"`
}

type metadataDescribeJobOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"DescribeJobResult"`
}

type DescribeJobResult struct {
	// 任务 ID。任务创建成功后，KS3 会自动返回该参数，每个任务对应唯一的任务 ID。
	JobId *string `locationName:"JobId" type:"string"`

	// 任务创建时间。
	CreationTime *string `locationName:"CreationTime" type:"timestamp" timestampFormat:"iso8601"`

	// 任务描述。
	Description *string `locationName:"Description" type:"string"`

	// 任务执行的当前状态，取值 New（创建中）、Active（进行中）、Complete（已完成）。
	Status *string `locationName:"Status" type:"string"`

	// 待处理的文件信息。
	Manifest *JobManifest `locationName:"Manifest" type:"structure"`

	// 具体操作。支持批量解冻、批量修改 ACL、批量删除、批量打包压缩、批量管理对象标签、批量转换同城冗余操作。
	Operation *JobOperation `locationName:"Operation" type:"structure"`

	// 任务优先级。取值越大表示任务执行的优先级越高。
	Priority *int64 `locationName:"Priority" type:"integer"`

	// 任务执行状况概述，包含总操作数、成功数和失败数。
	ProgressSummary *JobProgressSummary `locationName:"ProgressSummary" type:"structure"`

	// 任务完成报告。仅支持导出操作失败列表报告。
	Report *JobReport `locationName:"Report" type:"structure"`

	// 任务终止的时间。
	TerminationDate *string `locationName:"TerminationDate" type:"timestamp" timestampFormat:"iso8601"`
}

type JobProgressSummary struct {
	// 当前失败的操作数。
	NumberOfTasksFailed *int64 `locationName:"NumberOfTasksFailed" type:"integer"`

	// 当前成功的操作数。
	NumberOfTasksSucceeded *int64 `locationName:"NumberOfTasksSucceeded" type:"integer"`

	// 总操作数。
	TotalNumberOfTasks *int64 `locationName:"TotalNumberOfTasks" type:"integer"`
}

func (c *S3) DescribeJobRequest(input *DescribeJobInput) (req *aws.Request, output *DescribeJobOutput) {
	op := &aws.Operation{
		Name:       "DescribeJob",
		HTTPMethod: "GET",
		HTTPPath:   "/?jobs",
	}

	if input == nil {
		input = &DescribeJobInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DescribeJobOutput{
		DescribeJobResult: &DescribeJobResult{},
	}
	req.Data = output
	return
}

// DescribeJob 获取批量处理任务的详细信息。
func (c *S3) DescribeJob(input *DescribeJobInput) (*DescribeJobOutput, error) {
	req, out := c.DescribeJobRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) DescribeJobWithContext(ctx aws.Context, input *DescribeJobInput) (*DescribeJobOutput, error) {
	req, out := c.DescribeJobRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type ListJobsInput struct {
	// 返回任务数量最大值，配合 nextToken 分页，取值范围 1-1000，默认 1000，结果按 JobId 顺序返回。
	MaxResults *int64 `location:"querystring" locationName:"maxResults" type:"integer"`

	// 需查询的任务状态，取值 New（创建中）、Active（进行中）、Complete（已完成），未指定时返回所有状态。
	JobStatuses []string `location:"querystrings" locationName:"jobStatuses" type:"list"`

	// 分页符，取上次响应返回的最后一个 JobId 作为 nextToken 传入以继续列举。
	NextToken *string `location:"querystring" locationName:"nextToken" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type ListJobsOutput struct {
	// 批量处理任务列表。
	ListJobsResult *ListJobsResult `locationName:"ListJobsResult" type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers"  type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataListJobsOutput `json:"-" xml:"-"`
}

type metadataListJobsOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"ListJobsResult"`
}

type ListJobsResult struct {
	// 包含 KS3 返回的多个批量处理任务信息。
	Jobs *JobList `locationName:"Jobs" type:"structure"`

	// 分页符。
	NextToken *string `locationName:"NextToken" type:"string"`
}

type JobList struct {
	// 包含 KS3 返回的单个批量处理任务信息。
	Members []*JobMember `locationName:"Member" type:"list" flattened:"true"`
}

type JobMember struct {
	// 任务 ID。任务创建成功后，KS3 会自动返回该参数，每个任务对应唯一的任务 ID。
	JobId *string `locationName:"JobId" type:"string"`

	// 任务描述。
	Description *string `locationName:"Description" type:"string"`

	// 具体操作。支持批量解冻、批量修改 ACL、批量删除、批量打包压缩、批量管理对象标签、批量转换同城冗余操作。
	Operation *string `locationName:"Operation" type:"string"`

	// 任务创建时间。
	CreationTime *string `locationName:"CreationTime" type:"timestamp" timestampFormat:"iso8601"`

	// 任务优先级。取值越大表示任务执行的优先级越高。
	Priority *int64 `locationName:"Priority" type:"integer"`

	// 任务执行状况概述，包含总操作数、成功数和失败数。
	ProgressSummary *JobProgressSummary `locationName:"ProgressSummary" type:"structure"`

	// 任务执行的当前状态，取值 New（创建中）、Active（进行中）、Complete（已完成）。
	Status *string `locationName:"Status" type:"string"`

	// 任务终止的时间。
	TerminationDate *string `locationName:"TerminationDate" type:"timestamp" timestampFormat:"iso8601"`
}

func (c *S3) ListJobsRequest(input *ListJobsInput) (req *aws.Request, output *ListJobsOutput) {
	op := &aws.Operation{
		Name:       "ListJobs",
		HTTPMethod: "GET",
		HTTPPath:   "/?jobs",
	}

	if input == nil {
		input = &ListJobsInput{}
	}

	req = c.newRequest(op, input, output)
	output = &ListJobsOutput{
		ListJobsResult: &ListJobsResult{},
	}
	req.Data = output
	return
}

// ListJobs 列举批量处理任务。
func (c *S3) ListJobs(input *ListJobsInput) (*ListJobsOutput, error) {
	req, out := c.ListJobsRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) ListJobsWithContext(ctx aws.Context, input *ListJobsInput) (*ListJobsOutput, error) {
	req, out := c.ListJobsRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type DeleteJobInput struct {
	// 任务 ID。创建批量处理任务（CreateJob）成功后返回，每个任务唯一。
	JobId *string `location:"querystring" locationName:"jobId" type:"string" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type DeleteJobOutput struct {
	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`
}

func (c *S3) DeleteJobRequest(input *DeleteJobInput) (req *aws.Request, output *DeleteJobOutput) {
	op := &aws.Operation{
		Name:       "DeleteJob",
		HTTPMethod: "DELETE",
		HTTPPath:   "/?jobs",
	}

	if input == nil {
		input = &DeleteJobInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteJobOutput{}
	req.Data = output
	return
}

// DeleteJob 删除批量处理任务。
func (c *S3) DeleteJob(input *DeleteJobInput) (*DeleteJobOutput, error) {
	req, out := c.DeleteJobRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) DeleteJobWithContext(ctx aws.Context, input *DeleteJobInput) (*DeleteJobOutput, error) {
	req, out := c.DeleteJobRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}

type UpdateJobPriorityInput struct {
	// 任务 ID。创建批量处理任务（CreateJob）成功后返回，每个任务唯一。
	JobId *string `location:"querystring" locationName:"jobId" type:"string" required:"true"`

	// 任务优先级，取值越大优先级越高，取值范围 0-2147483647。
	Priority *int64 `location:"querystring" locationName:"priority" type:"integer" required:"true"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`
}

type UpdateJobPriorityOutput struct {
	// 任务当前优先级。
	UpdateJobPriorityResult *UpdateJobPriorityResult `locationName:"UpdateJobPriorityResult" type:"structure"`

	// HTTP 响应头。
	Metadata map[string]*string `location:"headers" type:"map"`

	// HTTP 响应状态码。
	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataUpdateJobPriorityOutput `json:"-" xml:"-"`
}

type metadataUpdateJobPriorityOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"UpdateJobPriorityResult"`
}

type UpdateJobPriorityResult struct {
	// 任务 ID。创建批量处理任务（CreateJob）成功后返回，每个任务唯一。
	JobId *string `locationName:"JobId" type:"string"`

	// 任务的当前优先级，数值越大越优先执行。
	Priority *int64 `locationName:"Priority" type:"integer"`
}

func (c *S3) UpdateJobPriorityRequest(input *UpdateJobPriorityInput) (req *aws.Request, output *UpdateJobPriorityOutput) {
	op := &aws.Operation{
		Name:       "UpdateJobPriority",
		HTTPMethod: "PUT",
		HTTPPath:   "/?jobs&action=updateJobPriority",
	}

	if input == nil {
		input = &UpdateJobPriorityInput{}
	}

	req = c.newRequest(op, input, output)
	output = &UpdateJobPriorityOutput{}
	req.Data = output
	return
}

// UpdateJobPriority 更新任务的优先级。
func (c *S3) UpdateJobPriority(input *UpdateJobPriorityInput) (*UpdateJobPriorityOutput, error) {
	req, out := c.UpdateJobPriorityRequest(input)
	err := req.Send()
	return out, err
}

func (c *S3) UpdateJobPriorityWithContext(ctx aws.Context, input *UpdateJobPriorityInput) (*UpdateJobPriorityOutput, error) {
	req, out := c.UpdateJobPriorityRequest(input)
	req.SetContext(ctx)
	err := req.Send()
	return out, err
}
