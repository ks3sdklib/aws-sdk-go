package s3

import (
	"context"
	"errors"
	"fmt"
	"github.com/ks3sdklib/aws-sdk-go/aws"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type CopyFileInput struct {
	// 目标存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 目标对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 复制源存储桶名称。
	SourceBucket *string `location:"uri" locationName:"SourceBucket" type:"string" required:"true"`

	// 复制源对象 Key。
	SourceKey *string `location:"uri" locationName:"SourceKey" type:"string" required:"true"`

	// 每个分块的大小。
	PartSize *int64 `type:"integer"`

	// 复制文件的并发任务数。
	TaskNum *int64 `type:"integer"`

	// 是否启用断点续传。
	EnableCheckpoint *bool `type:"boolean"`

	// 断点续传记录文件的存放目录。
	CheckpointDir *string `type:"string"`

	// 断点续传记录文件路径。
	CheckpointFile *string `type:"string"`

	// 对象的预定义 ACL。
	ACL *string `location:"header" locationName:"x-amz-acl" type:"string"`

	// 指定请求/响应链路上的缓存行为。
	CacheControl *string `location:"header" locationName:"Cache-Control" type:"string"`

	// 指定对象的呈现方式（如内联显示或以附件下载）。
	ContentDisposition *string `location:"header" locationName:"Content-Disposition" type:"string"`

	// 指定已应用于对象的内容编码。
	ContentEncoding *string `location:"header" locationName:"Content-Encoding" type:"string"`

	// 描述对象数据格式的标准 MIME 类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 对象不再可被缓存的时间。
	Expires *time.Time `location:"header" locationName:"Expires" type:"timestamp" timestampFormat:"rfc822"`

	// 随对象一起存储的元数据。
	Metadata map[string]*string `location:"headers" locationName:"x-amz-meta-" type:"map"`

	// 指定元数据来源：COPY（复制源对象的元数据）或 REPLACE（使用请求中提供的元数据）。
	MetadataDirective *string `location:"header" locationName:"x-amz-metadata-directive" type:"string"`

	// 对象的存储类型，默认为 STANDARD。
	StorageClass *string `location:"header" locationName:"x-amz-storage-class" type:"string"`

	// 指定对象标签，如 TagA=A&TagB=B；Key、Value 需先做 URL 编码，无 "=" 时 Value 视为空字符串。
	Tagging *string `location:"header" locationName:"x-amz-tagging" type:"string"`

	// 指定目标对象标签的设置方式，取值 COPY（默认，复制源标签）/REPLACE（使用请求标签）。
	TaggingDirective *string `location:"header" locationName:"x-amz-tagging-directive" type:"string"`

	// 指定是否禁止覆盖同名对象。
	ForbidOverwrite *bool `location:"header" locationName:"x-amz-forbid-overwrite" type:"boolean"`

	// 授予被授权者读取对象数据及其元数据的权限。
	GrantRead *string `location:"header" locationName:"x-amz-grant-read" type:"string"`

	// 授予被授权者对对象的完全控制权限。
	GrantFullControl *string `location:"header" locationName:"x-amz-grant-full-control" type:"string"`

	// 授予被授权者写入对象的权限。
	GrantWrite *string `location:"header" locationName:"x-amz-grant-write" type:"string"`

	// 当对象的 ETag 与指定值匹配时才复制。
	CopySourceIfMatch *string `location:"header" locationName:"x-amz-copy-source-if-match" type:"string"`

	// 当对象在指定时间之后被修改过时才复制。
	CopySourceIfModifiedSince *time.Time `location:"header" locationName:"x-amz-copy-source-if-modified-since" type:"timestamp" timestampFormat:"rfc822"`

	// 当对象的 ETag 与指定值不同时才复制。
	CopySourceIfNoneMatch *string `location:"header" locationName:"x-amz-copy-source-if-none-match" type:"string"`

	// 当对象在指定时间之后未被修改过时才复制。
	CopySourceIfUnmodifiedSince *time.Time `location:"header" locationName:"x-amz-copy-source-if-unmodified-since" type:"timestamp" timestampFormat:"rfc822"`

	// 指定解密源对象时使用的算法（如 AES256）。
	CopySourceSSECustomerAlgorithm *string `location:"header" locationName:"x-amz-copy-source-server-side-encryption-customer-algorithm" type:"string"`

	// 经 base64 编码的 KS3 解密密钥，须与创建源对象时使用的密钥相同。
	CopySourceSSECustomerKey *string `location:"header" locationName:"x-amz-copy-source-server-side-encryption-customer-key" type:"string"`

	// 加密密钥的 128 位 MD5 摘要（按 RFC 1321 计算）。
	CopySourceSSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-copy-source-server-side-encryption-customer-key-MD5" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	// 指定加密对象时使用的算法（如 AES256、SM4）。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 指定客户提供的加密密钥，供 KS3 加密数据时使用。
	SSECustomerKey *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key" type:"string"`

	// 加密密钥的 128 位 MD5 摘要（按 RFC 1321 计算）。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// 进度回调函数。
	ProgressFn aws.ProgressFunc `location:"function"`
}

type CopyFileOutput struct {
	// 存储桶名称。
	Bucket *string

	// 对象 Key。
	Key *string

	// 对象的 ETag。
	ETag *string

	// 对象的 CRC64 校验值。
	ChecksumCRC64ECMA *string
}

func (c *S3) CopyFile(request *CopyFileInput) (*CopyFileOutput, error) {
	return c.CopyFileWithContext(context.Background(), request)
}

func (c *S3) CopyFileWithContext(ctx context.Context, request *CopyFileInput) (*CopyFileOutput, error) {
	return newCopier(c, ctx, request).copyFile()
}

func (c *S3) CopyFileAcrossRegion(request *CopyFileInput, dstClient *S3) (*UploadFileOutput, error) {
	return c.CopyFileAcrossRegionWithContext(context.Background(), request, dstClient)
}

func (c *S3) CopyFileAcrossRegionWithContext(ctx context.Context, request *CopyFileInput, dstClient *S3) (*UploadFileOutput, error) {
	uploadFileRequest, err := c.buildUploadFileRequest(ctx, request)
	if err != nil {
		return nil, err
	}

	return dstClient.UploadFileWithContext(ctx, uploadFileRequest)
}

func (c *S3) buildUploadFileRequest(ctx context.Context, request *CopyFileInput) (*UploadFileInput, error) {
	if request == nil {
		return nil, errors.New("copyFileRequest is required")
	}

	if aws.ToString(request.Bucket) == "" {
		return nil, errors.New("bucket is required")
	}

	if aws.ToString(request.Key) == "" {
		return nil, errors.New("key is required")
	}

	if aws.ToString(request.SourceBucket) == "" {
		return nil, errors.New("source bucket is required")
	}

	if aws.ToString(request.SourceKey) == "" {
		return nil, errors.New("source key is required")
	}

	input := &UploadFileInput{
		Bucket:               request.Bucket,
		Key:                  request.Key,
		PartSize:             request.PartSize,
		TaskNum:              request.TaskNum,
		EnableCheckpoint:     request.EnableCheckpoint,
		CheckpointDir:        request.CheckpointDir,
		CheckpointFile:       request.CheckpointFile,
		ACL:                  request.ACL,
		CacheControl:         request.CacheControl,
		ContentDisposition:   request.ContentDisposition,
		ContentEncoding:      request.ContentEncoding,
		ContentType:          request.ContentType,
		Expires:              request.Expires,
		Metadata:             request.Metadata,
		StorageClass:         request.StorageClass,
		Tagging:              request.Tagging,
		ForbidOverwrite:      request.ForbidOverwrite,
		GrantRead:            request.GrantRead,
		GrantFullControl:     request.GrantFullControl,
		GrantWrite:           request.GrantWrite,
		ServerSideEncryption: request.ServerSideEncryption,
		SSECustomerAlgorithm: request.SSECustomerAlgorithm,
		SSECustomerKey:       request.SSECustomerKey,
		SSECustomerKeyMD5:    request.SSECustomerKeyMD5,
		ProgressFn:           request.ProgressFn,
	}

	fetcher := &Fetcher{
		client:  c,
		request: request,
	}

	var filePartFetcher FilePartFetcher = fetcher
	input.FilePartFetcher = &filePartFetcher

	resp, err := c.HeadObjectWithContext(ctx, &HeadObjectInput{
		Bucket:               request.SourceBucket,
		Key:                  request.SourceKey,
		IfModifiedSince:      request.CopySourceIfModifiedSince,
		IfUnmodifiedSince:    request.CopySourceIfUnmodifiedSince,
		IfMatch:              request.CopySourceIfMatch,
		IfNoneMatch:          request.CopySourceIfNoneMatch,
		SSECustomerAlgorithm: request.CopySourceSSECustomerAlgorithm,
		SSECustomerKey:       request.CopySourceSSECustomerKey,
		SSECustomerKeyMD5:    request.CopySourceSSECustomerKeyMD5,
	})
	if err != nil {
		return nil, err
	}
	input.ObjectMeta = resp.Metadata

	if !strings.EqualFold(aws.ToString(request.MetadataDirective), "REPLACE") {
		input.CacheControl = resp.Metadata[HTTPHeaderCacheControl]
		input.ContentDisposition = resp.Metadata[HTTPHeaderContentDisposition]
		input.ContentEncoding = resp.Metadata[HTTPHeaderContentEncoding]
		input.ContentType = resp.Metadata[HTTPHeaderContentType]
		expires, err := time.Parse("Mon, 02 Jan 2006 15:04:05 GMT", aws.ToString(resp.Metadata[HTTPHeaderExpires]))
		if err == nil {
			input.Expires = aws.Time(expires)
		}

		metaData := map[string]*string{}
		for k, v := range resp.Metadata {
			if strings.HasPrefix(strings.ToLower(k), MetaPrefix) {
				metaData[k] = v
			}
		}
		input.Metadata = metaData
	}
	if !strings.EqualFold(aws.ToString(request.TaggingDirective), "REPLACE") {
		taggingResp, err := c.GetObjectTaggingWithContext(ctx, &GetObjectTaggingInput{
			Bucket: request.SourceBucket,
			Key:    request.SourceKey,
		})
		if err != nil {
			return nil, err
		}

		tagStr := taggingResp.Tagging.ToString()
		if tagStr != "" {
			input.Tagging = aws.String(tagStr)
		}
	}
	if input.ACL == nil {
		aclResp, err := c.GetObjectACLWithContext(ctx, &GetObjectACLInput{
			Bucket: request.SourceBucket,
			Key:    request.SourceKey,
		})
		if err != nil {
			return nil, err
		}

		input.ACL = aws.String(GetCannedACL(aclResp.Grants))
	}
	if input.StorageClass == nil {
		input.StorageClass = resp.Metadata[HTTPHeaderAmzStorageClass]
	}

	return input, nil
}

type Fetcher struct {
	client  *S3
	request *CopyFileInput
}

type Body struct {
	io.ReadCloser
}

func (b *Body) Seek(offset int64, whence int) (int64, error) {
	return 0, os.ErrInvalid
}

func (f *Fetcher) Fetch(ctx context.Context, objectRange []int64) (io.ReadSeeker, error) {
	resp, err := f.client.GetObjectWithContext(ctx, &GetObjectInput{
		Bucket:               f.request.SourceBucket,
		Key:                  f.request.SourceKey,
		Range:                aws.String(fmt.Sprintf("bytes=%d-%d", objectRange[0], objectRange[1])),
		SSECustomerAlgorithm: f.request.CopySourceSSECustomerAlgorithm,
		SSECustomerKey:       f.request.CopySourceSSECustomerKey,
		SSECustomerKeyMD5:    f.request.CopySourceSSECustomerKeyMD5,
	})
	if err != nil {
		return nil, err
	}

	body := &Body{resp.Body}

	return body, nil
}

type Copier struct {
	client *S3

	context context.Context

	copyFileRequest *CopyFileInput

	copyCheckpoint *CopyCheckpoint

	completedSize int64

	copyObjectMeta map[string]*string

	mu sync.Mutex

	error error
}

func newCopier(s3 *S3, ctx context.Context, request *CopyFileInput) *Copier {
	return &Copier{
		client:          s3,
		context:         ctx,
		copyFileRequest: request,
	}
}

func (c *Copier) copyFile() (*CopyFileOutput, error) {
	err := c.validate()
	if err != nil {
		return nil, err
	}

	c.copyObjectMeta, err = c.headObject()
	if err != nil {
		return nil, err
	}

	fileSize, _ := strconv.ParseInt(aws.ToString(c.copyObjectMeta[HTTPHeaderContentLength]), 10, 64)

	var resp *CopyFileOutput
	if fileSize <= aws.ToLong(c.copyFileRequest.PartSize) {
		resp, err = c.copyObject()
	} else {
		resp, err = c.multipartCopy()
	}
	if err != nil {
		return nil, err
	}

	if c.client.Config.CrcCheckEnabled {
		clientCrc64, _ := strconv.ParseUint(aws.ToString(c.copyObjectMeta[HTTPHeaderAmzChecksumCrc64ecma]), 10, 64)
		serverCrc64, _ := strconv.ParseUint(aws.ToString(resp.ChecksumCRC64ECMA), 10, 64)
		c.client.Config.LogDebug("check file crc64, client crc64:%d, server crc64:%d", clientCrc64, serverCrc64)
		if serverCrc64 != 0 && clientCrc64 != serverCrc64 {
			return nil, errors.New(fmt.Sprintf("crc64 check failed, client crc64:%d, server crc64:%d", clientCrc64, serverCrc64))
		}
	}

	return resp, err
}

func (c *Copier) validate() error {
	request := c.copyFileRequest
	if request == nil {
		return errors.New("copyFileRequest is required")
	}

	if aws.ToString(request.Bucket) == "" {
		return errors.New("bucket is required")
	}

	if aws.ToString(request.Key) == "" {
		return errors.New("key is required")
	}

	if aws.ToString(request.SourceBucket) == "" {
		return errors.New("source bucket is required")
	}

	if aws.ToString(request.SourceKey) == "" {
		return errors.New("source key is required")
	}

	if request.PartSize == nil {
		request.PartSize = aws.Long(DefaultPartSize)
	} else if aws.ToLong(request.PartSize) < MinPartSize {
		request.PartSize = aws.Long(MinPartSize)
	} else if aws.ToLong(request.PartSize) > MaxPartSize {
		request.PartSize = aws.Long(MaxPartSize)
	}

	if aws.ToLong(request.TaskNum) <= 0 {
		request.TaskNum = aws.Long(DefaultTaskNum)
	}

	return nil
}

func (c *Copier) copyObject() (*CopyFileOutput, error) {
	request := c.copyFileRequest
	input := &CopyObjectInput{
		Bucket:                         request.Bucket,
		Key:                            request.Key,
		SourceBucket:                   request.SourceBucket,
		SourceKey:                      request.SourceKey,
		ACL:                            request.ACL,
		CacheControl:                   request.CacheControl,
		ContentDisposition:             request.ContentDisposition,
		ContentEncoding:                request.ContentEncoding,
		ContentType:                    request.ContentType,
		Expires:                        request.Expires,
		Metadata:                       request.Metadata,
		MetadataDirective:              request.MetadataDirective,
		StorageClass:                   request.StorageClass,
		Tagging:                        request.Tagging,
		TaggingDirective:               request.TaggingDirective,
		ForbidOverwrite:                request.ForbidOverwrite,
		GrantRead:                      request.GrantRead,
		GrantFullControl:               request.GrantFullControl,
		GrantWrite:                     request.GrantWrite,
		CopySourceIfMatch:              request.CopySourceIfMatch,
		CopySourceIfNoneMatch:          request.CopySourceIfNoneMatch,
		CopySourceIfModifiedSince:      request.CopySourceIfModifiedSince,
		CopySourceIfUnmodifiedSince:    request.CopySourceIfUnmodifiedSince,
		CopySourceSSECustomerAlgorithm: request.CopySourceSSECustomerAlgorithm,
		CopySourceSSECustomerKey:       request.CopySourceSSECustomerKey,
		CopySourceSSECustomerKeyMD5:    request.CopySourceSSECustomerKeyMD5,
		ServerSideEncryption:           request.ServerSideEncryption,
		SSECustomerAlgorithm:           request.SSECustomerAlgorithm,
		SSECustomerKey:                 request.SSECustomerKey,
		SSECustomerKeyMD5:              request.SSECustomerKeyMD5,
	}
	if c.copyFileRequest.ACL == nil {
		acl, err := c.getSourceACL()
		if err != nil {
			return nil, err
		}
		input.ACL = acl
	}

	if c.copyFileRequest.StorageClass == nil {
		input.StorageClass = c.copyObjectMeta[HTTPHeaderAmzStorageClass]
	}

	resp, err := c.client.CopyObjectWithContext(c.context, input)
	if err != nil {
		return nil, err
	}

	return &CopyFileOutput{
		Bucket:            request.Bucket,
		Key:               request.Key,
		ETag:              resp.CopyObjectResult.ETag,
		ChecksumCRC64ECMA: resp.CopyObjectResult.ChecksumCRC64ECMA,
	}, nil
}

func (c *Copier) multipartCopy() (*CopyFileOutput, error) {
	ccp, err := newCopyCheckpoint(c)
	if err != nil {
		return nil, err
	}
	c.copyCheckpoint = ccp

	if aws.ToBoolean(c.copyFileRequest.EnableCheckpoint) {
		cpFilePath := aws.ToString(c.copyFileRequest.CheckpointFile)
		if cpFilePath == "" {
			cpFilePath, err = generateCopyCpFilePath(c.copyFileRequest)
			if err != nil {
				return nil, err
			}
		}
		ccp.CpFilePath = cpFilePath

		err = c.copyCheckpoint.load()
		if err != nil {
			return nil, err
		}

		if ccp.UploadId != "" && !c.isUploadIdValid() {
			ccp.UploadId = ""
			ccp.PartETagList = make([]*CompletedPart, 0)
			ccp.remove()
		}
	}

	if ccp.UploadId == "" {
		ccp.UploadId, err = c.initUploadId()
		if err != nil {
			return nil, err
		}
		ccp.dump()
	}

	fileSize := ccp.SrcObjectSize
	partSize := ccp.PartSize
	totalPartNum := (fileSize-1)/partSize + 1
	tasks := make(chan CopyPartTask, totalPartNum)

	var i int64
	for i = 0; i < totalPartNum; i++ {
		partNum := i + 1
		offset := (partNum - 1) * partSize
		actualPartSize := c.getActualPartSize(fileSize, partSize, partNum)
		partETag := c.getPartETag(partNum)
		if partETag != nil {
			c.publishProgress(actualPartSize)
		} else {
			uploadPartTask := CopyPartTask{
				partNumber:     partNum,
				offset:         offset,
				actualPartSize: actualPartSize,
			}
			tasks <- uploadPartTask
		}
	}
	close(tasks)

	var wg sync.WaitGroup
	for i = 0; i < aws.ToLong(c.copyFileRequest.TaskNum); i++ {
		wg.Add(1)
		go c.runTask(tasks, &wg)
	}
	wg.Wait()

	if c.getError() != nil {
		// 未启用断点续传时清理残留分片，避免占用存储与计费
		if !aws.ToBoolean(c.copyFileRequest.EnableCheckpoint) {
			c.abortUpload(c.copyCheckpoint.UploadId)
		}
		return nil, c.getError()
	}

	completedMultipartUpload := c.getMultipartUploadParts()
	resp, err := c.completeMultipartUpload(completedMultipartUpload)
	if err != nil {
		return nil, err
	}

	return c.getCopyFileOutput(resp), nil
}

func (c *Copier) getCopyFileOutput(resp *CompleteMultipartUploadOutput) *CopyFileOutput {
	return &CopyFileOutput{
		Bucket:            resp.Bucket,
		Key:               resp.Key,
		ETag:              resp.ETag,
		ChecksumCRC64ECMA: resp.ChecksumCRC64ECMA,
	}
}

func (c *Copier) getPartSize(fileSize int64, originPartSize int64) int64 {
	partSize := originPartSize
	totalPartNum := (fileSize-1)/partSize + 1
	for totalPartNum > MaxPartNum {
		partSize += originPartSize
		totalPartNum = (fileSize-1)/partSize + 1
	}
	return partSize
}

func (c *Copier) getActualPartSize(fileSize int64, partSize int64, partNum int64) int64 {
	offset := (partNum - 1) * partSize
	actualPartSize := partSize
	if offset+partSize >= fileSize {
		actualPartSize = fileSize - offset
	}
	return actualPartSize
}

func (c *Copier) getPartETag(partNumber int64) *CompletedPart {
	for _, partETag := range c.copyCheckpoint.PartETagList {
		if *partETag.PartNumber == partNumber {
			return partETag
		}
	}
	return nil
}

type CopyPartTask struct {
	partNumber int64

	offset int64

	actualPartSize int64
}

func (c *Copier) runTask(tasks <-chan CopyPartTask, wg *sync.WaitGroup) {
	defer wg.Done()
	for task := range tasks {
		if c.getError() != nil {
			return
		}

		partETag, err := c.copyPart(task)
		if err != nil {
			c.setError(err)
			return
		}

		c.updatePart(partETag)
	}
}

func (c *Copier) copyPart(task CopyPartTask) (CompletedPart, error) {
	request := c.copyFileRequest
	ccp := c.copyCheckpoint
	var partETag CompletedPart

	start := task.offset
	end := task.offset + task.actualPartSize - 1
	resp, err := c.client.UploadPartCopyWithContext(c.context, &UploadPartCopyInput{
		Bucket:                         aws.String(ccp.BucketName),
		Key:                            aws.String(ccp.ObjectKey),
		SourceBucket:                   aws.String(ccp.SrcBucketName),
		SourceKey:                      aws.String(ccp.SrcObjectKey),
		UploadID:                       aws.String(ccp.UploadId),
		PartNumber:                     aws.Long(task.partNumber),
		CopySourceRange:                aws.String(fmt.Sprintf("bytes=%d-%d", start, end)),
		CopySourceIfMatch:              request.CopySourceIfMatch,
		CopySourceIfNoneMatch:          request.CopySourceIfNoneMatch,
		CopySourceIfModifiedSince:      request.CopySourceIfModifiedSince,
		CopySourceIfUnmodifiedSince:    request.CopySourceIfUnmodifiedSince,
		CopySourceSSECustomerAlgorithm: request.CopySourceSSECustomerAlgorithm,
		CopySourceSSECustomerKey:       request.CopySourceSSECustomerKey,
		CopySourceSSECustomerKeyMD5:    request.CopySourceSSECustomerKeyMD5,
		SSECustomerAlgorithm:           request.SSECustomerAlgorithm,
		SSECustomerKey:                 request.SSECustomerKey,
		SSECustomerKeyMD5:              request.SSECustomerKeyMD5,
	})

	if err != nil {
		return partETag, err
	}

	partETag.PartNumber = aws.Long(task.partNumber)
	partETag.ETag = resp.CopyPartResult.ETag
	partETag.ChecksumCRC64ECMA = resp.CopyPartResult.ChecksumCRC64ECMA
	c.publishProgress(task.actualPartSize)

	return partETag, nil
}

func (c *Copier) updatePart(partETag CompletedPart) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.copyCheckpoint.PartETagList = append(c.copyCheckpoint.PartETagList, &partETag)
	c.copyCheckpoint.dump()
}

func (c *Copier) setError(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.error == nil {
		c.error = err
	}
}

// getError 并发安全地读取错误，避免与 setError 产生数据竞态。
func (c *Copier) getError() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.error
}

// abortUpload 清理未完成的分块上传。
func (c *Copier) abortUpload(uploadID string) {
	c.client.AbortMultipartUploadWithContext(aws.BackgroundContext(), &AbortMultipartUploadInput{
		Bucket:   c.copyFileRequest.Bucket,
		Key:      c.copyFileRequest.Key,
		UploadID: aws.String(uploadID),
	})
}

// getSourceACL 查询源对象 ACL，调用方需先判断请求未指定 ACL。
func (c *Copier) getSourceACL() (*string, error) {
	aclResp, err := c.client.GetObjectACLWithContext(c.context, &GetObjectACLInput{
		Bucket: c.copyFileRequest.SourceBucket,
		Key:    c.copyFileRequest.SourceKey,
	})
	if err != nil {
		return nil, err
	}
	return aws.String(GetCannedACL(aclResp.Grants)), nil
}

func (c *Copier) getMultipartUploadParts() *CompletedMultipartUpload {
	partETags := c.copyCheckpoint.PartETagList
	// 按照 PartNumber 排序
	sort.Sort(CompletedParts(partETags))
	return &CompletedMultipartUpload{
		Parts: partETags,
	}
}

func (c *Copier) completeMultipartUpload(completedMultipartUpload *CompletedMultipartUpload) (*CompleteMultipartUploadOutput, error) {
	resp, err := c.client.CompleteMultipartUploadWithContext(c.context, &CompleteMultipartUploadInput{
		Bucket:          c.copyFileRequest.Bucket,
		Key:             c.copyFileRequest.Key,
		UploadID:        aws.String(c.copyCheckpoint.UploadId),
		MultipartUpload: completedMultipartUpload,
		ForbidOverwrite: c.copyFileRequest.ForbidOverwrite,
	})
	if err != nil {
		return nil, err
	}
	c.copyCheckpoint.remove()
	return resp, err
}

func (c *Copier) publishProgress(actualPartSize int64) {
	if c.copyFileRequest.ProgressFn != nil {
		atomic.AddInt64(&c.completedSize, actualPartSize)
		c.copyFileRequest.ProgressFn(actualPartSize, c.completedSize, c.copyCheckpoint.SrcObjectSize)
	}
}

func (c *Copier) headObject() (map[string]*string, error) {
	request := c.copyFileRequest
	resp, err := c.client.HeadObjectWithContext(c.context, &HeadObjectInput{
		Bucket:               request.SourceBucket,
		Key:                  request.SourceKey,
		IfModifiedSince:      request.CopySourceIfModifiedSince,
		IfUnmodifiedSince:    request.CopySourceIfUnmodifiedSince,
		IfMatch:              request.CopySourceIfMatch,
		IfNoneMatch:          request.CopySourceIfNoneMatch,
		SSECustomerAlgorithm: request.CopySourceSSECustomerAlgorithm,
		SSECustomerKey:       request.CopySourceSSECustomerKey,
		SSECustomerKeyMD5:    request.CopySourceSSECustomerKeyMD5,
	})
	if err != nil {
		return nil, err
	}
	return resp.Metadata, err
}

func (c *Copier) initUploadId() (string, error) {
	request := c.copyFileRequest
	input := &CreateMultipartUploadInput{
		Bucket:               request.Bucket,
		Key:                  request.Key,
		ACL:                  request.ACL,
		CacheControl:         request.CacheControl,
		ContentDisposition:   request.ContentDisposition,
		ContentEncoding:      request.ContentEncoding,
		ContentType:          request.ContentType,
		Expires:              request.Expires,
		Metadata:             request.Metadata,
		StorageClass:         request.StorageClass,
		Tagging:              request.Tagging,
		ForbidOverwrite:      request.ForbidOverwrite,
		GrantRead:            request.GrantRead,
		GrantFullControl:     request.GrantFullControl,
		GrantWrite:           request.GrantWrite,
		ServerSideEncryption: request.ServerSideEncryption,
		SSECustomerAlgorithm: request.SSECustomerAlgorithm,
		SSECustomerKey:       request.SSECustomerKey,
		SSECustomerKeyMD5:    request.SSECustomerKeyMD5,
	}
	if !strings.EqualFold(aws.ToString(request.MetadataDirective), "REPLACE") {
		input.CacheControl = c.copyObjectMeta[HTTPHeaderCacheControl]
		input.ContentDisposition = c.copyObjectMeta[HTTPHeaderContentDisposition]
		input.ContentEncoding = c.copyObjectMeta[HTTPHeaderContentEncoding]
		input.ContentType = c.copyObjectMeta[HTTPHeaderContentType]
		expires, err := time.Parse("Mon, 02 Jan 2006 15:04:05 GMT", aws.ToString(c.copyObjectMeta[HTTPHeaderExpires]))
		if err == nil {
			input.Expires = aws.Time(expires)
		}

		metaData := map[string]*string{}
		for k, v := range c.copyObjectMeta {
			if strings.HasPrefix(strings.ToLower(k), MetaPrefix) {
				metaData[k] = v
			}
		}
		input.Metadata = metaData
	}
	if !strings.EqualFold(aws.ToString(request.TaggingDirective), "REPLACE") {
		taggingResp, err := c.client.GetObjectTaggingWithContext(c.context, &GetObjectTaggingInput{
			Bucket: request.SourceBucket,
			Key:    request.SourceKey,
		})
		if err != nil {
			return "", err
		}

		tagStr := taggingResp.Tagging.ToString()
		if tagStr != "" {
			input.Tagging = aws.String(tagStr)
		}
	}
	if c.copyFileRequest.ACL == nil {
		acl, err := c.getSourceACL()
		if err != nil {
			return "", err
		}
		input.ACL = acl
	}
	if c.copyFileRequest.StorageClass == nil {
		input.StorageClass = c.copyObjectMeta[HTTPHeaderAmzStorageClass]
	}

	resp, err := c.client.CreateMultipartUploadWithContext(c.context, input)
	if err != nil {
		return "", err
	}
	return aws.ToString(resp.UploadID), nil
}

func (c *Copier) isUploadIdValid() bool {
	_, err := c.client.ListPartsWithContext(c.context, &ListPartsInput{
		Bucket:   c.copyFileRequest.Bucket,
		Key:      c.copyFileRequest.Key,
		UploadID: aws.String(c.copyCheckpoint.UploadId),
	})
	if err != nil && strings.Contains(err.Error(), "NoSuchUpload") {
		return false
	}
	return true
}

type CopyDirInput struct {
	// 源存储桶名称，必填。
	SourceBucket *string `type:"string" required:"true"`

	// 目标存储桶名称，必填。
	Bucket *string `type:"string" required:"true"`

	// 源对象 Key 前缀，列举源对象以此开头。默认为""。
	SourcePrefix *string `type:"string"`

	// 目标对象 Key 前缀，目标 Key 为 Prefix + 源 Key 去除 SourcePrefix 后的部分。默认为""。
	Prefix *string `type:"string"`

	// 分块大小，默认 5MB。
	PartSize *int64 `type:"integer"`

	// 文件并发数，即同时复制的文件数，默认 3。
	Jobs *int64 `type:"integer"`

	// 块并发数，即单文件分块复制并发数，默认 3。
	Parallel *int64 `type:"integer"`

	// 目录复制跳过策略，默认 Never 不跳过。可选值：IfExists/IfSizeEquals/IfNewer/IfNewerAndSizeEquals/IfCrc64Equals。
	SkipRule *string `type:"string"`

	// 是否不记录复制成功文件详情，默认记录。大目录复制时设为 true 可节省内存。
	IgnoreSuccessFiles *bool `type:"boolean"`

	// 是否启用断点续传，默认不启用。
	EnableCheckpoint *bool `type:"boolean"`

	// 断点续传记录文件的存放目录。
	CheckpointDir *string `type:"string"`

	// 对象的预定义 ACL。
	ACL *string `location:"header" locationName:"x-amz-acl" type:"string"`

	// 指定请求/响应链路上的缓存行为。
	CacheControl *string `location:"header" locationName:"Cache-Control" type:"string"`

	// 指定对象的呈现方式（如内联显示或以附件下载）。
	ContentDisposition *string `location:"header" locationName:"Content-Disposition" type:"string"`

	// 指定已应用于对象的内容编码。
	ContentEncoding *string `location:"header" locationName:"Content-Encoding" type:"string"`

	// 描述对象数据格式的标准 MIME 类型。
	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 存储在 KS3 中的对象元数据。
	Metadata map[string]*string `location:"headers" locationName:"x-amz-meta-" type:"map"`

	// 指定元数据来源：COPY（复制源对象的元数据）或 REPLACE（使用请求中提供的元数据）。
	MetadataDirective *string `location:"header" locationName:"x-amz-metadata-directive" type:"string"`

	// 对象的存储类型，默认为 STANDARD。
	StorageClass *string `location:"header" locationName:"x-amz-storage-class" type:"string"`

	// 指定对象标签，如 TagA=A&TagB=B；Key、Value 需先做 URL 编码，无 "=" 时 Value 视为空字符串。
	Tagging *string `location:"header" locationName:"x-amz-tagging" type:"string"`

	// 指定目标对象标签的设置方式，默认 COPY。
	TaggingDirective *string `location:"header" locationName:"x-amz-tagging-directive" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	// 指定加密对象时使用的算法（如 AES256、SM4）。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 指定客户提供的加密密钥，供 KS3 加密数据时使用。
	SSECustomerKey *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key" type:"string"`

	// 目标对象加密密钥的 128 位 MD5 摘要（按 RFC 1321 计算）。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// 指定解密源对象时使用的算法（如 AES256）。
	CopySourceSSECustomerAlgorithm *string `location:"header" locationName:"x-amz-copy-source-server-side-encryption-customer-algorithm" type:"string"`

	// 经 base64 编码的 KS3 解密密钥，须与创建源对象时使用的密钥相同。
	CopySourceSSECustomerKey *string `location:"header" locationName:"x-amz-copy-source-server-side-encryption-customer-key" type:"string"`

	// 源对象解密密钥的 128 位 MD5 摘要（按 RFC 1321 计算）。
	CopySourceSSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-copy-source-server-side-encryption-customer-key-MD5" type:"string"`

	// 目录复制进度回调，每次文件完成时调用。
	ProgressFn DirProgressFunc `location:"function"`
}

// CopyDir 复制 KS3 目录。
func (c *S3) CopyDir(request *CopyDirInput) (*DirResult, error) {
	return c.CopyDirWithContext(context.Background(), request)
}

func (c *S3) CopyDirWithContext(ctx context.Context, request *CopyDirInput) (*DirResult, error) {
	return newDirCopier(c, ctx, request).copyDir()
}

// CopyDirAcrossRegion 跨区域复制 KS3 目录。
func (c *S3) CopyDirAcrossRegion(request *CopyDirInput, dstClient *S3) (*DirResult, error) {
	return c.CopyDirAcrossRegionWithContext(context.Background(), request, dstClient)
}

func (c *S3) CopyDirAcrossRegionWithContext(ctx context.Context, request *CopyDirInput, dstClient *S3) (*DirResult, error) {
	return newDirCopier(c, ctx, request, dstClient).copyDir()
}

// DirCopier 目录复制实现。
type DirCopier struct {
	srcClient   *S3             // 源端 KS3 客户端。
	dstClient   *S3             // 目标端 KS3 客户端，跨区域时使用。
	context     context.Context // 上下文，用于取消。
	request     *CopyDirInput   // 复制输入参数。
	producerErr error           // 生产者错误。
	done        chan struct{}   // 生产者完成信号。

	*TransferManager
}

func newDirCopier(srcClient *S3, ctx context.Context, request *CopyDirInput, dstClient ...*S3) *DirCopier {
	var target *S3
	if len(dstClient) > 0 {
		target = dstClient[0]
	}
	return &DirCopier{
		srcClient:       srcClient,
		dstClient:       target,
		context:         ctx,
		request:         request,
		done:            make(chan struct{}),
		TransferManager: newTransferManager(request.ProgressFn),
	}
}

func (d *DirCopier) copyDir() (*DirResult, error) {
	if err := d.validate(); err != nil {
		return nil, err
	}

	jobs := aws.ToLong(d.request.Jobs)
	fileCh := make(chan dirFileInfo, DefaultFileChanSize)

	go d.produceObjects(fileCh)

	var workerWg sync.WaitGroup
	var i int64
	for i = 0; i < jobs; i++ {
		workerWg.Add(1)
		go d.runWorker(fileCh, &workerWg)
	}

	workerWg.Wait()
	<-d.done

	if d.producerErr != nil {
		return nil, d.producerErr
	}
	return d.setResult()
}

func (d *DirCopier) validate() error {
	request := d.request
	if request == nil {
		return errors.New("copy dir request is required")
	}

	if aws.ToString(request.SourceBucket) == "" {
		return errors.New("source bucket is required")
	}

	if aws.ToString(request.Bucket) == "" {
		return errors.New("bucket is required")
	}

	if request.SourcePrefix == nil {
		request.SourcePrefix = aws.String("")
	}

	if request.Prefix == nil {
		request.Prefix = aws.String("")
	}

	if request.PartSize == nil {
		request.PartSize = aws.Long(DefaultPartSize)
	} else if aws.ToLong(request.PartSize) < MinPartSize {
		request.PartSize = aws.Long(MinPartSize)
	} else if aws.ToLong(request.PartSize) > MaxPartSize {
		request.PartSize = aws.Long(MaxPartSize)
	}

	if aws.ToLong(request.Parallel) <= 0 {
		request.Parallel = aws.Long(DefaultTaskNum)
	}

	if aws.ToLong(request.Jobs) <= 0 {
		request.Jobs = aws.Long(DefaultJobs)
	}

	if request.SkipRule == nil {
		request.SkipRule = aws.String(SkipNever)
	}

	return nil
}

func (d *DirCopier) produceObjects(fileCh chan<- dirFileInfo) {
	defer close(d.done)
	d.producerErr = d.listSourceObjects(fileCh)
	close(fileCh)
}

func (d *DirCopier) listSourceObjects(fileCh chan<- dirFileInfo) error {
	sourcePrefix := aws.ToString(d.request.SourcePrefix)
	keyPrefix := aws.ToString(d.request.Prefix)

	paginator := d.srcClient.NewListObjectsPaginator(&ListObjectsInput{
		Bucket: d.request.SourceBucket,
		Prefix: aws.String(sourcePrefix),
	})

	for paginator.HasNext() {
		select {
		case <-d.context.Done():
			return d.context.Err()
		default:
		}

		resp, err := paginator.NextPageWithContext(d.context)
		if err != nil {
			return err
		}

		for _, obj := range resp.Contents {
			srcKey := aws.ToString(obj.Key)
			// 跳过目录标记对象
			if strings.HasSuffix(srcKey, "/") {
				continue
			}
			// 计算目标 Key
			dstKey := srcKey
			if sourcePrefix != "" && strings.HasPrefix(srcKey, sourcePrefix) {
				dstKey = keyPrefix + srcKey[len(sourcePrefix):]
			} else {
				dstKey = keyPrefix + srcKey
			}

			select {
			case fileCh <- dirFileInfo{
				filePath:     dstKey,
				objectKey:    srcKey,
				objectSize:   aws.ToLong(obj.Size),
				lastModified: getTimeValue(obj.LastModified),
			}:
			case <-d.context.Done():
				return d.context.Err()
			}
		}
	}
	return nil
}

func (d *DirCopier) runWorker(fileCh <-chan dirFileInfo, wg *sync.WaitGroup) {
	defer wg.Done()
	for fi := range fileCh {
		select {
		case <-d.context.Done():
			return
		default:
		}
		if err := d.copySingleFile(fi); err != nil {
			d.TransferManager.addFailure(fi.filePath, fi.objectKey, fi.objectSize, err)
		}
	}
}

func (d *DirCopier) copySingleFile(fi dirFileInfo) error {
	fileSize := fi.objectSize

	if skip := d.shouldSkipCopy(fi); skip {
		d.TransferManager.addSkip(fi.filePath, fi.objectKey, fileSize)
		return nil
	}

	input := &CopyFileInput{
		Bucket:                         d.request.Bucket,
		Key:                            aws.String(fi.filePath),
		SourceBucket:                   d.request.SourceBucket,
		SourceKey:                      aws.String(fi.objectKey),
		PartSize:                       d.request.PartSize,
		TaskNum:                        d.request.Parallel,
		EnableCheckpoint:               d.request.EnableCheckpoint,
		CheckpointDir:                  d.request.CheckpointDir,
		ACL:                            d.request.ACL,
		CacheControl:                   d.request.CacheControl,
		ContentDisposition:             d.request.ContentDisposition,
		ContentEncoding:                d.request.ContentEncoding,
		ContentType:                    d.request.ContentType,
		Metadata:                       d.request.Metadata,
		MetadataDirective:              d.request.MetadataDirective,
		StorageClass:                   d.request.StorageClass,
		Tagging:                        d.request.Tagging,
		TaggingDirective:               d.request.TaggingDirective,
		ForbidOverwrite:                aws.Boolean(false),
		ServerSideEncryption:           d.request.ServerSideEncryption,
		SSECustomerAlgorithm:           d.request.SSECustomerAlgorithm,
		SSECustomerKey:                 d.request.SSECustomerKey,
		SSECustomerKeyMD5:              d.request.SSECustomerKeyMD5,
		CopySourceSSECustomerAlgorithm: d.request.CopySourceSSECustomerAlgorithm,
		CopySourceSSECustomerKey:       d.request.CopySourceSSECustomerKey,
		CopySourceSSECustomerKeyMD5:    d.request.CopySourceSSECustomerKeyMD5,
	}

	var err error
	if d.dstClient != nil {
		_, err = d.srcClient.CopyFileAcrossRegionWithContext(d.context, input, d.dstClient)
	} else {
		_, err = d.srcClient.CopyFileWithContext(d.context, input)
	}
	if err != nil {
		return err
	}
	d.TransferManager.addSuccess(fi.filePath, fi.objectKey, fileSize, aws.ToBoolean(d.request.IgnoreSuccessFiles))
	return nil
}

func (d *DirCopier) shouldSkipCopy(fi dirFileInfo) bool {
	rule := aws.ToString(d.request.SkipRule)
	if rule == "" || rule == SkipNever {
		return false
	}

	// Head 目标对象判断是否已存在
	dstClient := d.srcClient
	if d.dstClient != nil {
		dstClient = d.dstClient
	}
	resp, err := dstClient.HeadObjectWithContext(d.context, &HeadObjectInput{
		Bucket: d.request.Bucket,
		Key:    aws.String(fi.filePath),
	})
	if err != nil || resp == nil {
		return false
	}

	switch rule {
	case SkipIfExists:
		return true
	case SkipIfSizeEquals:
		return aws.ToLong(resp.ContentLength) == fi.objectSize
	case SkipIfNewer:
		return resp.LastModified != nil && !fi.lastModified.After(*resp.LastModified)
	case SkipIfNewerAndSizeEquals:
		return resp.LastModified != nil && !fi.lastModified.After(*resp.LastModified) && aws.ToLong(resp.ContentLength) == fi.objectSize
	case SkipIfCrc64Equals:
		if resp.Metadata == nil {
			return false
		}
		dstCrc := aws.ToString(resp.Metadata[HTTPHeaderAmzChecksumCrc64ecma])
		if dstCrc == "" {
			return false
		}
		// Head 源对象取 CRC64
		srcResp, srcErr := d.srcClient.HeadObjectWithContext(d.context, &HeadObjectInput{
			Bucket: d.request.SourceBucket,
			Key:    aws.String(fi.objectKey),
		})
		if srcErr != nil || srcResp.Metadata == nil {
			return false
		}
		srcCrc := aws.ToString(srcResp.Metadata[HTTPHeaderAmzChecksumCrc64ecma])
		return srcCrc != "" && srcCrc == dstCrc
	}
	return false
}
