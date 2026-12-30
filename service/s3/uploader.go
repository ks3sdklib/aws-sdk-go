package s3

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"hash/crc64"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/internal/crc"
)

type UploadFileInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 待上传文件的本地路径。
	UploadFile *string `type:"string" required:"true"`

	// 待上传文件的大小。
	FileSize *int64 `type:"integer"`

	// 按分块范围获取对象数据的获取器。
	FilePartFetcher *FilePartFetcher `type:"structure"`

	// 对象元数据。
	ObjectMeta map[string]*string `type:"structure"`

	// 每个分块的大小。
	PartSize *int64 `type:"integer"`

	// 上传文件的并发任务数。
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

	// 对象的存储类型，默认为 STANDARD。
	StorageClass *string `location:"header" locationName:"x-amz-storage-class" type:"string"`

	// 指定对象标签，如 TagA=A&TagB=B；Key、Value 需先做 URL 编码，无 "=" 时 Value 视为空字符串。
	Tagging *string `location:"header" locationName:"x-amz-tagging" type:"string"`

	// 指定是否禁止覆盖同名对象。
	ForbidOverwrite *bool `location:"header" locationName:"x-amz-forbid-overwrite" type:"boolean"`

	// 授予被授权者读取对象数据及其元数据的权限。
	GrantRead *string `location:"header" locationName:"x-amz-grant-read" type:"string"`

	// 授予被授权者对对象的完全控制权限。
	GrantFullControl *string `location:"header" locationName:"x-amz-grant-full-control" type:"string"`

	// 授予被授权者写入对象的权限。
	GrantWrite *string `location:"header" locationName:"x-amz-grant-write" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	// 指定加密对象时使用的算法（如 AES256、SM4）。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 指定客户提供的加密密钥，供 KS3 加密数据时使用。
	SSECustomerKey *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key" type:"string"`

	// 加密密钥的 128 位 MD5 摘要（按 RFC 1321 计算）。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// ETag 列表（逗号分隔），任一与 KS3 上的 ETag 匹配即上传成功，否则返回 412。
	IfMatch *string `location:"header" locationName:"If-Match" type:"string"`

	// ETag 列表（逗号分隔），与 KS3 上的 ETag 均不同才上传成功，否则返回 412。
	IfNoneMatch *string `location:"header" locationName:"If-None-Match" type:"string"`

	// 单分块上传的带宽限制，单位：bit。例如 10 * 1024 * 1024 * 8 表示 10MB/s。
	TrafficLimit *int64 `location:"header" locationName:"x-kss-traffic-limit" type:"integer"`

	// 进度回调函数。
	ProgressFn aws.ProgressFunc `location:"function"`
}

type UploadFileOutput struct {
	// 存储桶名称。
	Bucket *string

	// 对象 Key。
	Key *string

	// 对象的 ETag。
	ETag *string

	// 对象的 CRC64 校验值。
	ChecksumCRC64ECMA *string
}

type FilePartFetcher interface {
	Fetch(ctx context.Context, objectRange []int64) (io.ReadSeeker, error)
}

func (c *S3) UploadFile(request *UploadFileInput) (*UploadFileOutput, error) {
	return c.UploadFileWithContext(context.Background(), request)
}

func (c *S3) UploadFileWithContext(ctx context.Context, request *UploadFileInput) (*UploadFileOutput, error) {
	return newUploader(c, ctx, request).uploadFile()
}

type Uploader struct {
	client *S3

	context context.Context

	uploadFileRequest *UploadFileInput

	uploadCheckpoint *UploadCheckpoint

	completedSize int64

	mu sync.Mutex

	error error
}

func newUploader(s3 *S3, ctx context.Context, request *UploadFileInput) *Uploader {
	return &Uploader{
		client:            s3,
		context:           ctx,
		uploadFileRequest: request,
	}
}

func (u *Uploader) uploadFile() (*UploadFileOutput, error) {
	err := u.validate()
	if err != nil {
		return nil, err
	}

	if aws.ToString(u.uploadFileRequest.UploadFile) != "" && aws.ToLong(u.uploadFileRequest.FileSize) <= aws.ToLong(u.uploadFileRequest.PartSize) {
		return u.putObject()
	}

	return u.multipartUpload()
}

func (u *Uploader) validate() error {
	request := u.uploadFileRequest
	if request == nil {
		return errors.New("upload file request is required")
	}

	if aws.ToString(request.Bucket) == "" {
		return errors.New("bucket is required")
	}

	if aws.ToString(request.Key) == "" {
		return errors.New("key is required")
	}

	err := u.normalizeUploadPath()
	if err != nil {
		return err
	}

	filePath := aws.ToString(request.UploadFile)
	if filePath == "" && request.FilePartFetcher == nil {
		return errors.New("upload file or file part fetcher is required")
	}

	if filePath != "" {
		fileInfo, err := os.Stat(filePath)
		if err != nil {
			return err
		}
		if fileInfo.IsDir() {
			return errors.New("upload file not a file")
		}
		request.FileSize = aws.Long(fileInfo.Size())
	} else {
		if request.ObjectMeta != nil {
			fileSize, _ := strconv.ParseInt(aws.ToString(request.ObjectMeta[HTTPHeaderContentLength]), 10, 64)
			request.FileSize = aws.Long(fileSize)
		}
	}

	if request.FilePartFetcher != nil && request.FileSize == nil {
		return errors.New("file size is required")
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

func (u *Uploader) putObject() (*UploadFileOutput, error) {
	request := u.uploadFileRequest
	fd, err := os.Open(aws.ToString(request.UploadFile))
	if err != nil {
		return nil, err
	}
	defer fd.Close()

	resp, err := u.client.PutObjectWithContext(u.context, &PutObjectInput{
		Bucket:               request.Bucket,
		Key:                  request.Key,
		Body:                 fd,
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
		IfMatch:              request.IfMatch,
		IfNoneMatch:          request.IfNoneMatch,
		TrafficLimit:         request.TrafficLimit,
		ProgressFn:           request.ProgressFn,
	})
	if err != nil {
		return nil, err
	}

	return &UploadFileOutput{
		Bucket:            request.Bucket,
		Key:               request.Key,
		ETag:              resp.ETag,
		ChecksumCRC64ECMA: resp.Metadata[HTTPHeaderAmzChecksumCrc64ecma],
	}, nil
}

func (u *Uploader) multipartUpload() (*UploadFileOutput, error) {
	ucp, err := newUploadCheckpoint(u)
	if err != nil {
		return nil, err
	}
	u.uploadCheckpoint = ucp

	if aws.ToBoolean(u.uploadFileRequest.EnableCheckpoint) {
		cpFilePath := aws.ToString(u.uploadFileRequest.CheckpointFile)
		if cpFilePath == "" {
			cpFilePath, err = generateUploadCpFilePath(u.uploadFileRequest)
			if err != nil {
				return nil, err
			}
		}
		ucp.CpFilePath = cpFilePath

		err = ucp.load()
		if err != nil {
			return nil, err
		}

		if ucp.UploadId != "" && !u.isUploadIdValid() {
			ucp.UploadId = ""
			ucp.PartETagList = make([]*CompletedPart, 0)
			ucp.remove()
		}
	}

	if ucp.UploadId == "" {
		ucp.UploadId, err = u.initUploadId()
		if err != nil {
			return nil, err
		}
		ucp.dump()
	}

	fileSize := ucp.UploadFileSize
	partSize := ucp.PartSize
	totalPartNum := (fileSize-1)/partSize + 1
	tasks := make(chan UploadPartTask, totalPartNum)

	var i int64
	for i = 0; i < totalPartNum; i++ {
		partNum := i + 1
		offset := i * partSize
		actualPartSize := u.getActualPartSize(fileSize, partSize, partNum)
		partETag := u.getPartETag(partNum)
		if partETag != nil {
			u.publishProgress(actualPartSize)
		} else {
			uploadPartTask := UploadPartTask{
				partNumber:     partNum,
				offset:         offset,
				actualPartSize: actualPartSize,
			}
			tasks <- uploadPartTask
		}
	}
	close(tasks)

	var wg sync.WaitGroup
	for i = 0; i < aws.ToLong(u.uploadFileRequest.TaskNum); i++ {
		wg.Add(1)
		go u.runTask(tasks, &wg)
	}
	wg.Wait()

	if u.getError() != nil {
		// 未启用断点续传时清理残留分片，避免占用存储与计费
		if !aws.ToBoolean(u.uploadFileRequest.EnableCheckpoint) {
			u.abortUpload(u.uploadCheckpoint.UploadId)
		}
		return nil, u.getError()
	}

	completedMultipartUpload := u.getMultipartUploadParts()
	resp, err := u.completeMultipartUpload(completedMultipartUpload)
	if err != nil {
		return nil, err
	}

	if u.client.Config.CrcCheckEnabled {
		clientCrc64 := u.getCrc64Ecma(completedMultipartUpload.Parts)
		serverCrc64, _ := strconv.ParseUint(aws.ToString(resp.ChecksumCRC64ECMA), 10, 64)
		u.client.Config.LogDebug("check file crc64, client crc64:%d, server crc64:%d", clientCrc64, serverCrc64)
		if serverCrc64 != 0 && clientCrc64 != serverCrc64 {
			return nil, fmt.Errorf("crc64 check failed, client crc64:%d, server crc64:%d", clientCrc64, serverCrc64)
		}
	}

	return u.getUploadFileOutput(resp), nil
}

func (u *Uploader) getUploadFileOutput(resp *CompleteMultipartUploadOutput) *UploadFileOutput {
	return &UploadFileOutput{
		Bucket:            resp.Bucket,
		Key:               resp.Key,
		ETag:              resp.ETag,
		ChecksumCRC64ECMA: resp.ChecksumCRC64ECMA,
	}
}

func (u *Uploader) getPartSize(fileSize int64, originPartSize int64) int64 {
	partSize := originPartSize
	totalPartNum := (fileSize-1)/partSize + 1
	for totalPartNum > MaxPartNum {
		partSize += originPartSize
		totalPartNum = (fileSize-1)/partSize + 1
	}
	return partSize
}

func (u *Uploader) getActualPartSize(fileSize int64, partSize int64, partNum int64) int64 {
	offset := (partNum - 1) * partSize
	actualPartSize := partSize
	if offset+partSize >= fileSize {
		actualPartSize = fileSize - offset
	}
	return actualPartSize
}

func (u *Uploader) getPartETag(partNumber int64) *CompletedPart {
	for _, partETag := range u.uploadCheckpoint.PartETagList {
		if *partETag.PartNumber == partNumber {
			return partETag
		}
	}
	return nil
}

type UploadPartTask struct {
	partNumber int64

	offset int64

	actualPartSize int64
}

func (u *Uploader) runTask(tasks <-chan UploadPartTask, wg *sync.WaitGroup) {
	defer wg.Done()
	for task := range tasks {
		if u.getError() != nil {
			return
		}

		partETag, err := u.uploadPart(task)
		if err != nil {
			u.setError(err)
			return
		}

		u.updatePart(partETag)
	}
}

func (u *Uploader) uploadPart(task UploadPartTask) (CompletedPart, error) {
	request := u.uploadFileRequest
	ucp := u.uploadCheckpoint
	offset := task.offset
	actualPartSize := task.actualPartSize
	var partETag CompletedPart
	var reader io.ReadSeeker
	if ucp.UploadFilePath != "" {
		fd, err := os.Open(ucp.UploadFilePath)
		if err != nil {
			return partETag, err
		}
		defer fd.Close()

		reader = io.NewSectionReader(fd, offset, actualPartSize)
	} else {
		var err error
		reader, err = (*u.uploadFileRequest.FilePartFetcher).Fetch(u.context, []int64{offset, offset + actualPartSize - 1})
		if err != nil {
			return partETag, err
		}
		if rc, ok := reader.(io.Closer); ok {
			defer rc.Close()
		}
	}

	resp, err := u.client.UploadPartWithContext(u.context, &UploadPartInput{
		Bucket:               aws.String(ucp.BucketName),
		Key:                  aws.String(ucp.ObjectKey),
		UploadID:             aws.String(ucp.UploadId),
		PartNumber:           aws.Long(task.partNumber),
		Body:                 reader,
		ContentLength:        aws.Long(actualPartSize),
		SSECustomerAlgorithm: request.SSECustomerAlgorithm,
		SSECustomerKey:       request.SSECustomerKey,
		SSECustomerKeyMD5:    request.SSECustomerKeyMD5,
		TrafficLimit:         request.TrafficLimit,
	})

	if err != nil {
		return partETag, err
	}

	partETag.PartNumber = aws.Long(task.partNumber)
	partETag.ETag = resp.ETag
	partETag.ChecksumCRC64ECMA = resp.ChecksumCRC64ECMA
	u.publishProgress(actualPartSize)

	return partETag, nil
}

func (u *Uploader) updatePart(partETag CompletedPart) {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.uploadCheckpoint.PartETagList = append(u.uploadCheckpoint.PartETagList, &partETag)
	u.uploadCheckpoint.dump()
}

func (u *Uploader) setError(err error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.error == nil {
		u.error = err
	}
}

// getError 并发安全地读取错误，避免与 setError 产生数据竞态。
func (u *Uploader) getError() error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.error
}

// abortUpload 清理未完成的分块上传。
func (u *Uploader) abortUpload(uploadID string) {
	u.client.AbortMultipartUploadWithContext(aws.BackgroundContext(), &AbortMultipartUploadInput{
		Bucket:   u.uploadFileRequest.Bucket,
		Key:      u.uploadFileRequest.Key,
		UploadID: aws.String(uploadID),
	})
}

type CompletedParts []*CompletedPart

func (cp CompletedParts) Len() int {
	return len(cp)
}

func (cp CompletedParts) Less(i, j int) bool {
	return *cp[i].PartNumber < *cp[j].PartNumber
}

func (cp CompletedParts) Swap(i, j int) {
	cp[i], cp[j] = cp[j], cp[i]
}

func (u *Uploader) getMultipartUploadParts() *CompletedMultipartUpload {
	partETags := u.uploadCheckpoint.PartETagList
	// 按照 PartNumber 排序
	sort.Sort(CompletedParts(partETags))
	return &CompletedMultipartUpload{
		Parts: partETags,
	}
}

func (u *Uploader) completeMultipartUpload(completedMultipartUpload *CompletedMultipartUpload) (*CompleteMultipartUploadOutput, error) {
	resp, err := u.client.CompleteMultipartUploadWithContext(u.context, &CompleteMultipartUploadInput{
		Bucket:          u.uploadFileRequest.Bucket,
		Key:             u.uploadFileRequest.Key,
		UploadID:        aws.String(u.uploadCheckpoint.UploadId),
		MultipartUpload: completedMultipartUpload,
		ForbidOverwrite: u.uploadFileRequest.ForbidOverwrite,
		IfMatch:         u.uploadFileRequest.IfMatch,
		IfNoneMatch:     u.uploadFileRequest.IfNoneMatch,
	})
	if err != nil {
		return nil, err
	}
	u.uploadCheckpoint.remove()
	return resp, err
}

func (u *Uploader) publishProgress(actualPartSize int64) {
	if u.uploadFileRequest.ProgressFn != nil {
		atomic.AddInt64(&u.completedSize, actualPartSize)
		u.uploadFileRequest.ProgressFn(actualPartSize, u.completedSize, aws.ToLong(u.uploadFileRequest.FileSize))
	}
}

func (u *Uploader) getCrc64Ecma(parts []*CompletedPart) uint64 {
	if parts == nil || len(parts) == 0 {
		return 0
	}

	fileSize := u.uploadCheckpoint.UploadFileSize
	partSize := u.uploadCheckpoint.PartSize

	crcTemp, _ := strconv.ParseUint(*parts[0].ChecksumCRC64ECMA, 10, 64)
	for i := 1; i < len(parts); i++ {
		crc2, _ := strconv.ParseUint(*parts[i].ChecksumCRC64ECMA, 10, 64)
		actualPartSize := u.getActualPartSize(fileSize, partSize, *parts[i].PartNumber)
		crcTemp = crc.CRC64Combine(crcTemp, crc2, (uint64)(actualPartSize))
	}

	return crcTemp
}

func (u *Uploader) initUploadId() (string, error) {
	request := u.uploadFileRequest
	resp, err := u.client.CreateMultipartUploadWithContext(u.context, &CreateMultipartUploadInput{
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
	})
	if err != nil {
		return "", err
	}
	return aws.ToString(resp.UploadID), nil
}

func (u *Uploader) isUploadIdValid() bool {
	_, err := u.client.ListPartsWithContext(u.context, &ListPartsInput{
		Bucket:   u.uploadFileRequest.Bucket,
		Key:      u.uploadFileRequest.Key,
		UploadID: aws.String(u.uploadCheckpoint.UploadId),
	})
	if err != nil && strings.Contains(err.Error(), "NoSuchUpload") {
		return false
	}
	return true
}

func (u *Uploader) normalizeUploadPath() error {
	uploadPath := aws.ToString(u.uploadFileRequest.UploadFile)
	if uploadPath == "" {
		return nil
	}
	// 规范化路径
	normalizedPath := filepath.Clean(uploadPath)
	// 获取绝对路径
	absPath, err := filepath.Abs(normalizedPath)
	if err != nil {
		return err
	}
	u.uploadFileRequest.UploadFile = aws.String(absPath)

	return nil
}

type UploadReaderInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key。
	Key *string `location:"uri" locationName:"Key" type:"string" required:"true"`

	// 待上传的网络流。
	Body io.Reader `type:"blob" required:"true"`

	// 分块大小，默认 5MB。
	PartSize *int64 `type:"integer"`

	// 分块上传并发数，默认 3。
	TaskNum *int64 `type:"integer"`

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

	// 对象的存储类型，默认为 STANDARD。
	StorageClass *string `location:"header" locationName:"x-amz-storage-class" type:"string"`

	// 指定对象标签，如 TagA=A&TagB=B；Key、Value 需先做 URL 编码，无 "=" 时 Value 视为空字符串。
	Tagging *string `location:"header" locationName:"x-amz-tagging" type:"string"`

	// 指定是否禁止覆盖同名对象。
	ForbidOverwrite *bool `location:"header" locationName:"x-amz-forbid-overwrite" type:"boolean"`

	// 授予被授权者读取对象数据及其元数据的权限。
	GrantRead *string `location:"header" locationName:"x-amz-grant-read" type:"string"`

	// 授予被授权者对对象的完全控制权限。
	GrantFullControl *string `location:"header" locationName:"x-amz-grant-full-control" type:"string"`

	// 授予被授权者写入对象的权限。
	GrantWrite *string `location:"header" locationName:"x-amz-grant-write" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	// 指定加密对象时使用的算法（如 AES256、SM4）。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 指定客户提供的加密密钥，供 KS3 加密数据时使用。
	SSECustomerKey *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key" type:"string"`

	// 加密密钥的 128 位 MD5 摘要（按 RFC 1321 计算）。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// ETag 列表（逗号分隔），任一与 KS3 上的 ETag 匹配即上传成功，否则返回 412。
	IfMatch *string `location:"header" locationName:"If-Match" type:"string"`

	// ETag 列表（逗号分隔），与 KS3 上的 ETag 均不同才上传成功，否则返回 412。
	IfNoneMatch *string `location:"header" locationName:"If-None-Match" type:"string"`

	// 单分块上传的带宽限制，单位：bit。例如 10 * 1024 * 1024 * 8 表示 10MB/s。
	TrafficLimit *int64 `location:"header" locationName:"x-kss-traffic-limit" type:"integer"`

	// 进度回调函数。
	ProgressFn aws.ProgressFunc `location:"function"`
}

type UploadReaderOutput struct {
	// 存储桶名称。
	Bucket *string

	// 对象 Key。
	Key *string

	// 对象的 ETag。
	ETag *string

	// 对象的 CRC64 校验值。
	ChecksumCRC64ECMA *string
}

func (c *S3) UploadReader(request *UploadReaderInput) (*UploadReaderOutput, error) {
	return c.UploadReaderWithContext(context.Background(), request)
}

func (c *S3) UploadReaderWithContext(ctx context.Context, request *UploadReaderInput) (*UploadReaderOutput, error) {
	return newReaderUploader(c, ctx, request).upload()
}

// ReaderUploader 网络流上传实现。
type ReaderUploader struct {
	client  *S3
	context context.Context
	request *UploadReaderInput

	parts         []*CompletedPart
	uploadID      string
	completedSize int64
	mu            sync.Mutex
	error         error
	done          chan struct{}

	clientCrc64 uint64
	bufPool     sync.Pool
}

func newReaderUploader(s3 *S3, ctx context.Context, request *UploadReaderInput) *ReaderUploader {
	return &ReaderUploader{
		client:  s3,
		context: ctx,
		request: request,
		parts:   make([]*CompletedPart, 0),
		done:    make(chan struct{}),
		bufPool: sync.Pool{
			New: func() interface{} { return new(bytes.Buffer) },
		},
	}
}

func (s *ReaderUploader) upload() (*UploadReaderOutput, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}

	buf := s.bufPool.Get().(*bytes.Buffer)
	buf.Reset()
	n, err := io.CopyN(buf, s.request.Body, aws.ToLong(s.request.PartSize))
	if err != nil && err != io.EOF {
		s.bufPool.Put(buf)
		return nil, err
	}

	if err == io.EOF {
		defer s.bufPool.Put(buf)
		s.computePartCrc64(buf, n)
		resp, putErr := s.putObject(buf, n)
		if putErr != nil {
			return nil, putErr
		}
		output := s.getOutput(resp)
		if err := s.checkCrc64(output); err != nil {
			return nil, err
		}
		return output, nil
	}

	return s.multipartUpload(buf, n)
}

func (s *ReaderUploader) validate() error {
	request := s.request
	if request == nil {
		return errors.New("upload reader request is required")
	}

	if aws.ToString(request.Bucket) == "" {
		return errors.New("bucket is required")
	}

	if aws.ToString(request.Key) == "" {
		return errors.New("key is required")
	}

	if request.Body == nil {
		return errors.New("body is required")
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

func (s *ReaderUploader) putObject(buf *bytes.Buffer, contentLength int64) (*PutObjectOutput, error) {
	resp, err := s.client.PutObjectWithContext(s.context, &PutObjectInput{
		ACL:                  s.request.ACL,
		Body:                 bytes.NewReader(buf.Bytes()),
		Bucket:               s.request.Bucket,
		CacheControl:         s.request.CacheControl,
		ContentDisposition:   s.request.ContentDisposition,
		ContentEncoding:      s.request.ContentEncoding,
		ContentLength:        aws.Long(contentLength),
		ContentType:          s.request.ContentType,
		Expires:              s.request.Expires,
		GrantFullControl:     s.request.GrantFullControl,
		GrantWrite:           s.request.GrantWrite,
		GrantRead:            s.request.GrantRead,
		Key:                  s.request.Key,
		Metadata:             s.request.Metadata,
		Tagging:              s.request.Tagging,
		ForbidOverwrite:      s.request.ForbidOverwrite,
		SSECustomerAlgorithm: s.request.SSECustomerAlgorithm,
		SSECustomerKey:       s.request.SSECustomerKey,
		SSECustomerKeyMD5:    s.request.SSECustomerKeyMD5,
		ServerSideEncryption: s.request.ServerSideEncryption,
		StorageClass:         s.request.StorageClass,
		IfMatch:              s.request.IfMatch,
		IfNoneMatch:          s.request.IfNoneMatch,
		TrafficLimit:         s.request.TrafficLimit,
		ProgressFn:           s.request.ProgressFn,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *ReaderUploader) getOutput(resp *PutObjectOutput) *UploadReaderOutput {
	return &UploadReaderOutput{
		Bucket:            s.request.Bucket,
		Key:               s.request.Key,
		ETag:              resp.ETag,
		ChecksumCRC64ECMA: resp.Metadata[HTTPHeaderAmzChecksumCrc64ecma],
	}
}

// readerTask 网络流分块上传任务。
type readerTask struct {
	buf    *bytes.Buffer
	num    int64
	bufLen int64
}

func (s *ReaderUploader) readTask(tasks chan<- readerTask, firstBuf *bytes.Buffer, firstLen int64, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(tasks)

	partNum := int64(1)
	s.sendTask(tasks, readerTask{buf: firstBuf, num: partNum, bufLen: firstLen})

	for {
		select {
		case <-s.done:
			return
		default:
		}

		buf := s.bufPool.Get().(*bytes.Buffer)
		buf.Reset()
		n, readErr := io.CopyN(buf, s.request.Body, aws.ToLong(s.request.PartSize))
		if readErr != nil && readErr != io.EOF {
			s.bufPool.Put(buf)
			s.setError(readErr)
			return
		}
		if n > 0 {
			partNum++
			if partNum > MaxPartNum {
				s.bufPool.Put(buf)
				s.setError(fmt.Errorf("too many parts: exceeds max part number %d, increase PartSize", MaxPartNum))
				return
			}
			s.computePartCrc64(buf, n)
			task := readerTask{buf: buf, num: partNum, bufLen: n}
			if !s.sendTask(tasks, task) {
				s.bufPool.Put(buf)
				return
			}
		} else {
			s.bufPool.Put(buf)
		}
		if readErr == io.EOF {
			return
		}
	}
}

func (s *ReaderUploader) sendTask(tasks chan<- readerTask, task readerTask) bool {
	select {
	case tasks <- task:
		return true
	case <-s.done:
		return false
	}
}

func (s *ReaderUploader) runTask(tasks <-chan readerTask, wg *sync.WaitGroup) {
	defer wg.Done()
	for task := range tasks {
		select {
		case <-s.done:
			return
		default:
		}

		part, err := s.uploadPart(task)
		if err != nil {
			s.setError(err)
			return
		}

		s.addPart(part)
	}
}

func (s *ReaderUploader) multipartUpload(firstBuf *bytes.Buffer, firstLen int64) (*UploadReaderOutput, error) {
	s.computePartCrc64(firstBuf, firstLen)

	uploadID, err := s.initUploadID()
	if err != nil {
		s.bufPool.Put(firstBuf)
		return nil, err
	}
	s.uploadID = uploadID

	tasks := make(chan readerTask, 1)
	var wg sync.WaitGroup

	wg.Add(1)
	go s.readTask(tasks, firstBuf, firstLen, &wg)

	var i int64
	for i = 0; i < aws.ToLong(s.request.TaskNum); i++ {
		wg.Add(1)
		go s.runTask(tasks, &wg)
	}

	wg.Wait()

	if s.error != nil {
		s.abortUpload(s.uploadID)
		return nil, s.error
	}

	return s.completeUpload(s.uploadID)
}

func (s *ReaderUploader) initUploadID() (string, error) {
	resp, err := s.client.CreateMultipartUploadWithContext(s.context, &CreateMultipartUploadInput{
		Bucket:               s.request.Bucket,
		Key:                  s.request.Key,
		ACL:                  s.request.ACL,
		CacheControl:         s.request.CacheControl,
		ContentDisposition:   s.request.ContentDisposition,
		ContentEncoding:      s.request.ContentEncoding,
		ContentType:          s.request.ContentType,
		Expires:              s.request.Expires,
		Metadata:             s.request.Metadata,
		StorageClass:         s.request.StorageClass,
		Tagging:              s.request.Tagging,
		ForbidOverwrite:      s.request.ForbidOverwrite,
		GrantRead:            s.request.GrantRead,
		GrantFullControl:     s.request.GrantFullControl,
		GrantWrite:           s.request.GrantWrite,
		ServerSideEncryption: s.request.ServerSideEncryption,
		SSECustomerAlgorithm: s.request.SSECustomerAlgorithm,
		SSECustomerKey:       s.request.SSECustomerKey,
		SSECustomerKeyMD5:    s.request.SSECustomerKeyMD5,
	})
	if err != nil {
		return "", err
	}
	return aws.ToString(resp.UploadID), nil
}

func (s *ReaderUploader) uploadPart(task readerTask) (*CompletedPart, error) {
	defer s.bufPool.Put(task.buf)

	resp, err := s.client.UploadPartWithContext(s.context, &UploadPartInput{
		Bucket:               s.request.Bucket,
		Key:                  s.request.Key,
		UploadID:             aws.String(s.uploadID),
		PartNumber:           aws.Long(task.num),
		Body:                 bytes.NewReader(task.buf.Bytes()),
		ContentLength:        aws.Long(task.bufLen),
		SSECustomerAlgorithm: s.request.SSECustomerAlgorithm,
		SSECustomerKey:       s.request.SSECustomerKey,
		SSECustomerKeyMD5:    s.request.SSECustomerKeyMD5,
		TrafficLimit:         s.request.TrafficLimit,
	})
	if err != nil {
		return nil, err
	}

	part := &CompletedPart{
		PartNumber:        aws.Long(task.num),
		ETag:              resp.ETag,
		ChecksumCRC64ECMA: resp.ChecksumCRC64ECMA,
	}
	s.publishProgress(task.bufLen)
	return part, nil
}

func (s *ReaderUploader) addPart(part *CompletedPart) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.parts = append(s.parts, part)
}

func (s *ReaderUploader) completeUpload(uploadID string) (*UploadReaderOutput, error) {
	sort.Sort(CompletedParts(s.parts))

	resp, err := s.client.CompleteMultipartUploadWithContext(s.context, &CompleteMultipartUploadInput{
		Bucket:          s.request.Bucket,
		Key:             s.request.Key,
		UploadID:        aws.String(uploadID),
		MultipartUpload: &CompletedMultipartUpload{Parts: s.parts},
		ForbidOverwrite: s.request.ForbidOverwrite,
		IfMatch:         s.request.IfMatch,
		IfNoneMatch:     s.request.IfNoneMatch,
	})
	if err != nil {
		return nil, err
	}

	output := &UploadReaderOutput{
		Bucket:            resp.Bucket,
		Key:               resp.Key,
		ETag:              resp.ETag,
		ChecksumCRC64ECMA: resp.ChecksumCRC64ECMA,
	}
	if err := s.checkCrc64(output); err != nil {
		return nil, err
	}

	return output, nil
}

func (s *ReaderUploader) computePartCrc64(buf *bytes.Buffer, bufLen int64) {
	partCrc := crc64.Checksum(buf.Bytes()[:bufLen], crc.CrcTable())
	s.clientCrc64 = crc.CRC64Combine(s.clientCrc64, partCrc, uint64(bufLen))
}

func (s *ReaderUploader) checkCrc64(output *UploadReaderOutput) error {
	if !s.client.Config.CrcCheckEnabled {
		return nil
	}
	serverCrc64, _ := strconv.ParseUint(aws.ToString(output.ChecksumCRC64ECMA), 10, 64)
	s.client.Config.LogDebug("check file crc64, client crc64:%d, server crc64:%d", s.clientCrc64, serverCrc64)
	if serverCrc64 != 0 && s.clientCrc64 != serverCrc64 {
		return fmt.Errorf("crc64 check failed, client crc64:%d, server crc64:%d", s.clientCrc64, serverCrc64)
	}
	return nil
}

// abortUpload 清理未完成的分块上传。
func (s *ReaderUploader) abortUpload(uploadID string) {
	s.client.AbortMultipartUploadWithContext(aws.BackgroundContext(), &AbortMultipartUploadInput{
		Bucket:   s.request.Bucket,
		Key:      s.request.Key,
		UploadID: aws.String(uploadID),
	})
}

func (s *ReaderUploader) publishProgress(increment int64) {
	if s.request.ProgressFn != nil {
		atomic.AddInt64(&s.completedSize, increment)
		s.request.ProgressFn(increment, s.completedSize, -1)
	}
}

func (s *ReaderUploader) setError(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.error == nil {
		s.error = err
		close(s.done)
	}
}

type UploadDirInput struct {
	// 待上传的本地目录路径。
	DirPath *string `type:"string" required:"true"`

	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 对象 Key 前缀，上传后每个对象 Key 为 Prefix + 相对路径。
	Prefix *string `type:"string"`

	// 分块大小，默认 5MB。
	PartSize *int64 `type:"integer"`

	// 文件并发数，即同时上传的文件数，默认 3。
	Jobs *int64 `type:"integer"`

	// 块并发数，即单文件分块上传并发数，默认 3。
	Parallel *int64 `type:"integer"`

	// 目录上传跳过策略，默认 Never 不跳过。可选值：IfExists/IfSizeEquals/IfNewer/IfNewerAndSizeEquals/IfCrc64Equals。
	SkipRule *string `type:"string"`

	// 是否不记录上传成功文件详情，默认记录。大目录上传时设为 true 可节省内存。
	IgnoreSuccessFiles *bool `type:"boolean"`

	// 是否跳过符号链接文件，默认跟随。设为 true 时跳过符号链接文件和目录。
	SkipSymlinks *bool `type:"boolean"`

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

	// 对象的存储类型，默认为 STANDARD。
	StorageClass *string `location:"header" locationName:"x-amz-storage-class" type:"string"`

	// 指定对象标签，如 TagA=A&TagB=B；Key、Value 需先做 URL 编码，无 "=" 时 Value 视为空字符串。
	Tagging *string `location:"header" locationName:"x-amz-tagging" type:"string"`

	// 在 KS3 中存储该对象时使用的服务端加密算法（如 AES256、SM4）。
	ServerSideEncryption *string `location:"header" locationName:"x-amz-server-side-encryption" type:"string"`

	// 指定加密对象时使用的算法（如 AES256、SM4）。
	SSECustomerAlgorithm *string `location:"header" locationName:"x-amz-server-side-encryption-customer-algorithm" type:"string"`

	// 指定客户提供的加密密钥，供 KS3 加密数据时使用。
	SSECustomerKey *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key" type:"string"`

	// 加密密钥的 128 位 MD5 摘要（按 RFC 1321 计算）。
	SSECustomerKeyMD5 *string `location:"header" locationName:"x-amz-server-side-encryption-customer-key-MD5" type:"string"`

	// 目录上传进度回调，每次文件完成时调用。
	ProgressFn DirProgressFunc `location:"function"`
}

// UploadDir 上传本地目录到 KS3。
func (c *S3) UploadDir(request *UploadDirInput) (*DirResult, error) {
	return c.UploadDirWithContext(context.Background(), request)
}

func (c *S3) UploadDirWithContext(ctx context.Context, request *UploadDirInput) (*DirResult, error) {
	return newDirUploader(c, ctx, request).uploadDir()
}

// DirUploader 目录上传实现。
type DirUploader struct {
	client      *S3             // KS3 客户端。
	context     context.Context // 上下文，用于取消。
	request     *UploadDirInput // 上传输入参数。
	producerErr error           // 生产者错误。
	done        chan struct{}   // 生产者完成信号。

	rootDir string // 解析后的根目录绝对路径。

	*TransferManager
}

func newDirUploader(s3 *S3, ctx context.Context, request *UploadDirInput) *DirUploader {
	return &DirUploader{
		client:          s3,
		context:         ctx,
		request:         request,
		done:            make(chan struct{}),
		TransferManager: newTransferManager(request.ProgressFn),
	}
}

func (u *DirUploader) uploadDir() (*DirResult, error) {
	if err := u.validate(); err != nil {
		return nil, err
	}

	jobs := aws.ToLong(u.request.Jobs)
	fileCh := make(chan dirFileInfo, DefaultFileChanSize)

	go u.produceFiles(fileCh)

	var workerWg sync.WaitGroup
	var i int64
	for i = 0; i < jobs; i++ {
		workerWg.Add(1)
		go u.runWorker(fileCh, &workerWg)
	}

	workerWg.Wait()
	<-u.done

	if u.producerErr != nil {
		return nil, u.producerErr
	}
	return u.setResult()
}

func (u *DirUploader) produceFiles(fileCh chan<- dirFileInfo) {
	defer close(u.done)
	u.producerErr = u.walk(u.rootDir, fileCh)
	close(fileCh)
}

func (u *DirUploader) validate() error {
	request := u.request
	if request == nil {
		return errors.New("upload dir request is required")
	}

	if aws.ToString(request.Bucket) == "" {
		return errors.New("bucket is required")
	}

	if aws.ToString(request.DirPath) == "" {
		return errors.New("dir path is required")
	}

	rootDir, err := toAbs(aws.ToString(request.DirPath))
	if err != nil {
		return err
	}

	dirInfo, err := os.Stat(rootDir)
	if err != nil {
		return err
	}
	if !dirInfo.IsDir() {
		return fmt.Errorf("%s is not a directory", rootDir)
	}

	if request.Prefix == nil {
		request.Prefix = aws.String("")
	} else if !strings.HasSuffix(aws.ToString(request.Prefix), "/") && aws.ToString(request.Prefix) != "" {
		request.Prefix = aws.String(aws.ToString(request.Prefix) + "/")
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

	u.rootDir = rootDir
	return nil
}

func (u *DirUploader) walk(rootDir string, fileCh chan<- dirFileInfo) error {
	return u.walkDir(rootDir, rootDir, fileCh)
}

func (u *DirUploader) walkDir(dir, virtualBase string, fileCh chan<- dirFileInfo) error {
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		select {
		case <-u.context.Done():
			return u.context.Err()
		default:
		}
		// 处理符号链接
		if info.Mode()&os.ModeSymlink != 0 {
			if aws.ToBoolean(u.request.SkipSymlinks) {
				return nil
			}
			resolved, err := filepath.EvalSymlinks(path)
			if err != nil {
				u.client.Config.LogDebug("walkDir: skip symlink %s, EvalSymlinks failed: %v", path, err)
				return nil
			}
			resolvedInfo, err := os.Stat(resolved)
			if err != nil {
				u.client.Config.LogDebug("walkDir: skip symlink %s, Stat failed: %v", path, err)
				return nil
			}
			if resolvedInfo.IsDir() {
				return u.walkDir(resolved, path, fileCh)
			}
			info = resolvedInfo
		}
		// 跳过非常规文件
		if !info.Mode().IsRegular() {
			return nil
		}
		relPath, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		virtualPath := filepath.Join(virtualBase, relPath)
		objectKey := makeObjectName(u.rootDir, aws.ToString(u.request.Prefix), virtualPath)
		select {
		case fileCh <- dirFileInfo{
			filePath:   path,
			objectKey:  objectKey,
			objectSize: info.Size(),
		}:
			return nil
		case <-u.context.Done():
			return u.context.Err()
		}
	})
}

func (u *DirUploader) runWorker(fileCh <-chan dirFileInfo, wg *sync.WaitGroup) {
	defer wg.Done()
	for fi := range fileCh {
		select {
		case <-u.context.Done():
			return
		default:
		}
		if err := u.uploadSingleFile(fi); err != nil {
			u.TransferManager.addFailure(fi.filePath, fi.objectKey, fi.objectSize, err)
		}
	}
}

func (u *DirUploader) uploadSingleFile(fi dirFileInfo) error {
	info, err := os.Stat(fi.filePath)
	if err != nil {
		return err
	}
	fileSize := info.Size()
	fileModTime := info.ModTime()

	if skip := u.shouldSkip(fi, fileSize, fileModTime); skip {
		u.TransferManager.addSkip(fi.filePath, fi.objectKey, fileSize)
		return nil
	}

	_, err = u.client.UploadFileWithContext(u.context, &UploadFileInput{
		Bucket:               u.request.Bucket,
		Key:                  aws.String(fi.objectKey),
		UploadFile:           aws.String(fi.filePath),
		FileSize:             aws.Long(fileSize),
		PartSize:             u.request.PartSize,
		TaskNum:              u.request.Parallel,
		EnableCheckpoint:     u.request.EnableCheckpoint,
		CheckpointDir:        u.request.CheckpointDir,
		ACL:                  u.request.ACL,
		CacheControl:         u.request.CacheControl,
		ContentDisposition:   u.request.ContentDisposition,
		ContentEncoding:      u.request.ContentEncoding,
		ContentType:          u.request.ContentType,
		Metadata:             u.request.Metadata,
		StorageClass:         u.request.StorageClass,
		Tagging:              u.request.Tagging,
		ServerSideEncryption: u.request.ServerSideEncryption,
		SSECustomerAlgorithm: u.request.SSECustomerAlgorithm,
		SSECustomerKey:       u.request.SSECustomerKey,
		SSECustomerKeyMD5:    u.request.SSECustomerKeyMD5,
	})
	if err != nil {
		return err
	}
	u.TransferManager.addSuccess(fi.filePath, fi.objectKey, fileSize, aws.ToBoolean(u.request.IgnoreSuccessFiles))
	return nil
}

func (u *DirUploader) shouldSkip(fi dirFileInfo, fileSize int64, fileModTime time.Time) bool {
	rule := aws.ToString(u.request.SkipRule)
	if rule == "" || rule == SkipNever {
		return false
	}

	resp, err := u.client.HeadObjectWithContext(u.context, &HeadObjectInput{
		Bucket: u.request.Bucket,
		Key:    aws.String(fi.objectKey),
	})
	if err != nil || resp == nil || aws.ToString(resp.ETag) == "" {
		return false
	}

	switch rule {
	case SkipIfExists:
		return true
	case SkipIfSizeEquals:
		return aws.ToLong(resp.ContentLength) == fileSize
	case SkipIfNewer:
		return resp.LastModified != nil && !fileModTime.After(*resp.LastModified)
	case SkipIfNewerAndSizeEquals:
		return resp.LastModified != nil && !fileModTime.After(*resp.LastModified) && aws.ToLong(resp.ContentLength) == fileSize
	case SkipIfCrc64Equals:
		if resp.Metadata == nil {
			return false
		}
		serverCrc := aws.ToString(resp.Metadata[HTTPHeaderAmzChecksumCrc64ecma])
		if serverCrc == "" {
			return false
		}
		localCrc := computeLocalCrc64(fi.filePath)
		return localCrc != "" && localCrc == serverCrc
	}
	return false
}
