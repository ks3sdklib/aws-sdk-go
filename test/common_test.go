package lib

import (
	"fmt"
	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/aws/credentials"
	"github.com/ks3sdklib/aws-sdk-go/service/s3"
	. "gopkg.in/check.v1"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// Hook up go check into the "go test" runner.
func Test(t *testing.T) {
	TestingT(t)
}

type Ks3utilCommandSuite struct {
	startT time.Time
}

var _ = Suite(&Ks3utilCommandSuite{})

var (
	endpoint                = os.Getenv("KS3_TEST_ENDPOINT")
	accessKeyID             = os.Getenv("KS3_TEST_ACCESS_KEY_ID")
	accessKeySecret         = os.Getenv("KS3_TEST_ACCESS_KEY_SECRET")
	bucket                  = os.Getenv("KS3_TEST_BUCKET")
	region                  = os.Getenv("KS3_TEST_REGION")
	key                     = randLowStr(10)
	logPath                 = "report/ks3go-sdk-test_" + time.Now().Format("20060102_150405") + ".log"
	content                 = "abc"
	client           *s3.S3 = nil
	commonNamePrefix        = "go-sdk-test-"
	testFileDir             = "go-sdk-test-file/"
	timeout                 = 1 * time.Microsecond
)

// SetUpSuite 在测试套件启动前执行一次
func (s *Ks3utilCommandSuite) SetUpSuite(c *C) {
	fmt.Printf("set up Ks3utilCommandSuite\n")
	// 清理上次异常退出残留的测试目录
	os.RemoveAll(testFileDir)
	var cre = credentials.NewStaticCredentials(accessKeyID, accessKeySecret, "")
	client = s3.New(&aws.Config{
		Credentials:     cre,
		Region:          region,
		Endpoint:        endpoint,
		DisableSSL:      true,
		CrcCheckEnabled: true,
	})

	s.SetUpBucketEnv(c)
	err := os.MkdirAll(testFileDir, os.FileMode(0775))
	c.Assert(err, IsNil)
}

// SetUpBucketEnv 测试开始时，创建测试用bucket
func (s *Ks3utilCommandSuite) SetUpBucketEnv(c *C) {
	bucket = commonNamePrefix + randLowStr(10)
	_, err := client.CreateBucket(&s3.CreateBucketInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	fmt.Printf("create bucket:%s\n", bucket)
}

// TearDownSuite 在测试套件用例都执行完成后执行一次
func (s *Ks3utilCommandSuite) TearDownSuite(c *C) {
	fmt.Printf("tear down Ks3utilCommandSuite\n")
	// 无论桶清理是否成功都删除测试文件夹
	defer func() {
		if err := os.RemoveAll(testFileDir); err != nil {
			fmt.Printf("remove %s failed: %v\n", testFileDir, err)
		}
	}()
	// 删除测试bucket
	RemoveBuckets(commonNamePrefix, c)
}

// RemoveBuckets 删除以prefix开头且没有合规保留策略的bucket
func RemoveBuckets(prefix string, c *C) {
	resp, err := client.ListBuckets(&s3.ListBucketsInput{})
	c.Assert(err, IsNil)
	for _, bucket := range resp.Buckets {
		bucketName := *bucket.Name
		// 仅处理符合指定前缀的桶
		if !strings.Contains(bucketName, prefix) {
			continue
		}
		// 检查是否存在合规保留策略
		wormResp, err := client.GetBucketWorm(&s3.GetBucketWormInput{
			Bucket: aws.String(bucketName),
		})
		if err == nil && wormResp.WormConfiguration != nil {
			state := wormResp.WormConfiguration.State
			if state != nil && (*state == "InProgress" || *state == "Locked") {
				fmt.Printf("skip bucket with worm policy: %s, state: %s\n", bucketName, *state)
				continue
			}
		}
		fmt.Printf("remove bucket begin: %s\n", bucketName)
		// 删除bucket中的全部对象
		RemoveObjects(bucketName, c)
		// 删除bucket中未完成的分块上传任务
		RemoveMultipartUploads(bucketName, c)
		// 删除bucket
		RemoveBucket(bucketName, c)
		fmt.Printf("remove bucket end: %s\n", bucketName)
	}
}

// RemoveObjects 删除bucket中的全部对象
func RemoveObjects(bucketName string, c *C) {
	resp, err := client.DeleteBucketPrefix(&s3.DeleteBucketPrefixInput{
		Bucket:          aws.String(bucketName),
		IsReTurnResults: aws.Boolean(true),
	})
	c.Assert(err, IsNil)
	c.Assert(len(resp.Errors), Equals, 0)
}

// RemoveMultipartUploads 删除bucket中未完成的分块上传任务
func RemoveMultipartUploads(bucketName string, c *C) {
	resp, err := client.ListMultipartUploads(&s3.ListMultipartUploadsInput{
		Bucket: aws.String(bucketName),
	})
	c.Assert(err, IsNil)
	for _, upload := range resp.Uploads {
		_, err := client.AbortMultipartUpload(&s3.AbortMultipartUploadInput{
			Bucket:   aws.String(bucketName),
			Key:      upload.Key,
			UploadID: upload.UploadID,
		})
		c.Assert(err, IsNil)
	}
}

// RemoveBucket 删除bucket
func RemoveBucket(bucketName string, c *C) {
	_, err := client.DeleteBucket(&s3.DeleteBucketInput{
		Bucket: aws.String(bucketName),
	})
	c.Assert(err, IsNil)
}

// SetUpTest 在每个用例执行前执行一次
func (s *Ks3utilCommandSuite) SetUpTest(c *C) {
	fmt.Printf("set up test:%s\n", c.TestName())
	s.startT = time.Now()
}

var letters = []rune("0123456789abcdefghijklmnopqrstuvwxyz")

// TearDownTest 在每个用例执行后执行一次
func (s *Ks3utilCommandSuite) TearDownTest(c *C) {
	endT := time.Now()
	cost := endT.UnixNano()/1000/1000 - s.startT.UnixNano()/1000/1000
	fmt.Printf("tear down test:%s,cost:%d(ms)\n", c.TestName(), cost)
}

// randStr 生成随机字符串
func randStr(n int) string {
	b := make([]rune, n)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := range b {
		b[i] = letters[r.Intn(len(letters))]
	}
	return string(b)
}

// randLowStr 生成随机小写字符串
func randLowStr(n int) string {
	return strings.ToLower(randStr(n))
}

// createFile 创建文件
func createFile(filePath string, size int64) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	// Set the file size
	err = file.Truncate(size)
	if err != nil {
		return err
	}

	fmt.Printf("File created: %s (size: %d bytes)\n", filePath, size)
	return nil
}

// createFileWithContent 创建文件并写入内容
func createFileWithContent(filePath, content string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(content)
	if err != nil {
		return err
	}
	return nil
}

// PutObject 上传单个文件
func (s *Ks3utilCommandSuite) PutObject(key string, c *C) {
	_, err := client.PutObject(&s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   strings.NewReader(content),
	})
	c.Assert(err, IsNil)
}

// CopyObject 拷贝单个文件
func (s *Ks3utilCommandSuite) CopyObject(srcKey string, dstKey string, c *C) {
	_, err := client.CopyObject(&s3.CopyObjectInput{
		Bucket:       aws.String(bucket),
		Key:          aws.String(dstKey),
		SourceBucket: aws.String(bucket),
		SourceKey:    aws.String(srcKey),
	})
	c.Assert(err, IsNil)
}

// HeadObject 判断文件是否存在
func (s *Ks3utilCommandSuite) HeadObject(key string, c *C) {
	resp, err := client.HeadObject(&s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.StatusCode, Equals, int64(200))
}

// DeleteObject 删除单个文件
func (s *Ks3utilCommandSuite) DeleteObject(key string, c *C) {
	_, err := client.DeleteObject(&s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	c.Assert(err, IsNil)
}

func (s *Ks3utilCommandSuite) DeleteObjectWithClient(client *s3.S3, bucket string, key string, c *C) {
	_, err := client.DeleteObject(&s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	c.Assert(err, IsNil)
}

func (s *Ks3utilCommandSuite) CreateBucket(bucketName string, c *C) {
	_, err := client.CreateBucket(&s3.CreateBucketInput{
		Bucket: aws.String(bucketName),
	})
	c.Assert(err, IsNil)
}

func (s *Ks3utilCommandSuite) DeleteBucket(bucketName string, c *C) {
	_, err := client.DeleteBucket(&s3.DeleteBucketInput{
		Bucket: aws.String(bucketName),
	})
	c.Assert(err, IsNil)
}

func sendRequestByShareUrl(method string, shareUrl string) (*http.Response, error) {
	httpReq, err := http.NewRequest(method, shareUrl, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func multipartUpload(bucket, object string, content string, input *s3.CompleteMultipartUploadInput) (*s3.CompleteMultipartUploadOutput, error) {
	// 初始化分块上传
	createResp, err := client.CreateMultipartUpload(&s3.CreateMultipartUploadInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(object),
	})
	if err != nil {
		return nil, err
	}
	uploadId := *createResp.UploadID

	// 上传块
	partResp, err := client.UploadPart(&s3.UploadPartInput{
		Bucket:     aws.String(bucket),
		Key:        aws.String(object),
		PartNumber: aws.Long(1),
		UploadID:   aws.String(uploadId),
		Body:       strings.NewReader(content),
	})
	if err != nil {
		return nil, err
	}
	partETag := *partResp.ETag

	input.Bucket = aws.String(bucket)
	input.Key = aws.String(object)
	input.UploadID = aws.String(uploadId)
	input.MultipartUpload = &s3.CompletedMultipartUpload{
		Parts: []*s3.CompletedPart{
			{
				ETag:       aws.String(partETag),
				PartNumber: aws.Long(1),
			},
		},
	}

	// 完成分块上传
	return client.CompleteMultipartUpload(input)
}
