package lib

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/aws/credentials"
	"github.com/ks3sdklib/aws-sdk-go/internal/apierr"
	"github.com/ks3sdklib/aws-sdk-go/service/vectors"
	. "gopkg.in/check.v1"
)

// 向量桶测试独立于标准 KS3 的 Ks3utilCommandSuite，使用独立 suite，避免与标准桶测试耦合。
// KS3_TEST_VECTORS_ENDPOINT 指定向量桶独立 endpoint，AK/SK/region 复用标准测试环境变量。
type Ks3VectorsSuite struct {
	vc           *vectors.VectorsClient
	bucket       string // 套件级共享向量桶，索引/向量/策略用例复用
	bucketArn    string // 共享桶 ARN，策略用例用于构造 Resource
	vectorsReady bool
	startT       time.Time // 当前用例开始时间
}

var _ = Suite(&Ks3VectorsSuite{})

const vectorsBucketPrefix = "go-sdk-vectors-test-"

func (s *Ks3VectorsSuite) SetUpSuite(c *C) {
	accessID := os.Getenv("KS3_TEST_ACCESS_KEY_ID")
	accessKey := os.Getenv("KS3_TEST_ACCESS_KEY_SECRET")
	vectorsRegion := os.Getenv("KS3_TEST_REGION")
	vectorsEndpoint := os.Getenv("KS3_TEST_VECTORS_ENDPOINT")
	if accessID == "" || accessKey == "" || vectorsRegion == "" || vectorsEndpoint == "" {
		s.vectorsReady = false
		return
	}

	cre := credentials.NewStaticCredentials(accessID, accessKey, "")
	s.vc = vectors.New(&aws.Config{
		Credentials: cre,
		Region:      vectorsRegion,
		Endpoint:    vectorsEndpoint,
		DisableSSL:  true,
	})
	s.vectorsReady = true

	// 清理上次残留的测试桶
	s.cleanTestBuckets()

	// 创建套件级共享桶，记录 ARN 供策略用例使用
	s.bucket = vectorsBucketPrefix + randLowStr(6)
	createRes, err := s.vc.CreateVectorBucket(&vectors.CreateVectorBucketInput{
		VectorBucketName: aws.String(s.bucket),
	})
	c.Assert(err, IsNil, Commentf("SetUpSuite create shared bucket failed"))
	if createRes.VectorBucketArn != nil {
		s.bucketArn = *createRes.VectorBucketArn
	}
}

func (s *Ks3VectorsSuite) TearDownSuite(c *C) {
	if !s.vectorsReady {
		return
	}
	if s.bucket != "" {
		s.cleanIndexes(s.bucket)
		s.vc.DeleteVectorBucket(&vectors.DeleteVectorBucketInput{
			VectorBucketName: aws.String(s.bucket),
		})
	}
	s.cleanTestBuckets()
}

func (s *Ks3VectorsSuite) skipIfNotReady(c *C) {
	if !s.vectorsReady {
		c.Skip("vectors credentials/region/endpoint not set")
	}
}

// SetUpTest 在每个用例执行前执行一次。
func (s *Ks3VectorsSuite) SetUpTest(c *C) {
	fmt.Printf("set up test:%s\n", c.TestName())
	s.startT = time.Now()
}

// TearDownTest 在每个用例执行后执行一次。
func (s *Ks3VectorsSuite) TearDownTest(c *C) {
	cost := time.Since(s.startT).Milliseconds()
	fmt.Printf("tear down test:%s,cost:%d(ms)\n", c.TestName(), cost)
}

// cleanTestBuckets 列举并删除所有 vectorsBucketPrefix 前缀的测试向量桶。
func (s *Ks3VectorsSuite) cleanTestBuckets() {
	var nextToken *string
	for {
		listRes, err := s.vc.ListVectorBuckets(&vectors.ListVectorBucketsInput{
			Prefix:    aws.String(vectorsBucketPrefix),
			NextToken: nextToken,
		})
		if err != nil {
			return
		}
		for _, b := range listRes.VectorBuckets {
			if b.VectorBucketName == nil || !strings.HasPrefix(*b.VectorBucketName, vectorsBucketPrefix) {
				continue
			}
			name := *b.VectorBucketName
			s.cleanIndexes(name)
			s.vc.DeleteVectorBucket(&vectors.DeleteVectorBucketInput{
				VectorBucketName: aws.String(name),
			})
		}
		if listRes.NextToken == nil || *listRes.NextToken == "" {
			return
		}
		nextToken = listRes.NextToken
	}
}

// cleanIndexes 清空指定向量桶下的所有索引（删索引前先清向量）。
func (s *Ks3VectorsSuite) cleanIndexes(bucketName string) {
	var nextToken *string
	for {
		listRes, err := s.vc.ListIndexes(&vectors.ListIndexesInput{
			VectorBucketName: aws.String(bucketName),
			NextToken:        nextToken,
		})
		if err != nil {
			return
		}
		for _, idx := range listRes.Indexes {
			if idx.IndexName != nil {
				s.cleanVectors(bucketName, *idx.IndexName)
			}
			s.vc.DeleteIndex(&vectors.DeleteIndexInput{
				VectorBucketName: aws.String(bucketName),
				IndexName:        idx.IndexName,
			})
		}
		if listRes.NextToken == nil || *listRes.NextToken == "" {
			return
		}
		nextToken = listRes.NextToken
	}
}

// cleanVectors 清空指定索引下的所有向量。
func (s *Ks3VectorsSuite) cleanVectors(bucketName, indexName string) {
	var nextToken *string
	for {
		listRes, err := s.vc.ListVectors(&vectors.ListVectorsInput{
			VectorBucketName: aws.String(bucketName),
			IndexName:        aws.String(indexName),
			MaxResults:       aws.Long(500),
			NextToken:        nextToken,
		})
		if err != nil || len(listRes.Vectors) == 0 {
			return
		}
		keys := make([]*string, 0, len(listRes.Vectors))
		for _, v := range listRes.Vectors {
			keys = append(keys, v.Key)
		}
		s.vc.DeleteVectors(&vectors.DeleteVectorsInput{
			VectorBucketName: aws.String(bucketName),
			IndexName:        aws.String(indexName),
			Keys:             keys,
		})
		if listRes.NextToken == nil || *listRes.NextToken == "" {
			return
		}
		nextToken = listRes.NextToken
	}
}

// TestVectorBucket 用独立桶测试向量桶的创建、获取、列举、删除。
func (s *Ks3VectorsSuite) TestVectorBucket(c *C) {
	s.skipIfNotReady(c)

	bucket := vectorsBucketPrefix + randLowStr(6)

	// 创建
	createRes, err := s.vc.CreateVectorBucket(&vectors.CreateVectorBucketInput{
		VectorBucketName: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	// 断言失败时兜底删除，避免残留
	defer s.vc.DeleteVectorBucket(&vectors.DeleteVectorBucketInput{
		VectorBucketName: aws.String(bucket),
	})
	c.Assert(*createRes.StatusCode, Equals, int64(200))
	c.Assert(createRes.VectorBucketArn, NotNil)
	c.Assert(*createRes.VectorBucketArn != "", Equals, true)
	c.Assert(strings.Contains(*createRes.VectorBucketArn, bucket), Equals, true)

	// 获取：校验所有字段
	getRes, err := s.vc.GetVectorBucket(&vectors.GetVectorBucketInput{
		VectorBucketName: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*getRes.StatusCode, Equals, int64(200))
	c.Assert(getRes.VectorBucket, NotNil)
	c.Assert(*getRes.VectorBucket.VectorBucketName, Equals, bucket)
	c.Assert(*getRes.VectorBucket.Location != "", Equals, true)
	c.Assert(*getRes.VectorBucket.VectorBucketArn, Equals, *createRes.VectorBucketArn)
	c.Assert(*getRes.VectorBucket.CreationTime > 0, Equals, true)

	// 列举：用 prefix 过滤应能查到
	listRes, err := s.vc.ListVectorBuckets(&vectors.ListVectorBucketsInput{
		MaxResults: aws.Long(100),
		Prefix:     aws.String(bucket),
	})
	c.Assert(err, IsNil)
	var found *vectors.VectorBucket
	for i := range listRes.VectorBuckets {
		if listRes.VectorBuckets[i].VectorBucketName != nil && *listRes.VectorBuckets[i].VectorBucketName == bucket {
			found = listRes.VectorBuckets[i]
			break
		}
	}
	c.Assert(found, NotNil, Commentf("created bucket %q not found in list", bucket))
	c.Assert(*found.VectorBucketArn, Equals, *createRes.VectorBucketArn)
	c.Assert(*found.Location != "", Equals, true)
	c.Assert(*found.CreationTime > 0, Equals, true)

	// 删除
	delRes, err := s.vc.DeleteVectorBucket(&vectors.DeleteVectorBucketInput{
		VectorBucketName: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*delRes.StatusCode, Equals, int64(200))
}

// TestIndex 用共享桶测试索引的创建、获取、列举、删除。
func (s *Ks3VectorsSuite) TestIndex(c *C) {
	s.skipIfNotReady(c)

	index := "idx" + randLowStr(4)

	// 创建索引
	createRes, err := s.vc.CreateIndex(&vectors.CreateIndexInput{
		VectorBucketName: aws.String(s.bucket),
		IndexName:        aws.String(index),
		DataType:         aws.String("float32"),
		Dimension:        aws.Long(1024),
		DistanceMetric:   aws.String(vectors.DistanceMetricEuclidean),
		MetadataConfiguration: &vectors.MetadataConfiguration{
			NonFilterableMetadataKeys: []*string{aws.String("color")},
		},
	})
	c.Assert(err, IsNil)
	// 断言失败时兜底删除，避免残留
	defer s.vc.DeleteIndex(&vectors.DeleteIndexInput{
		VectorBucketName: aws.String(s.bucket),
		IndexName:        aws.String(index),
	})
	c.Assert(*createRes.StatusCode, Equals, int64(200))
	c.Assert(createRes.IndexArn, NotNil)
	c.Assert(*createRes.IndexArn != "", Equals, true)
	c.Assert(strings.Contains(*createRes.IndexArn, index), Equals, true)

	// 获取索引：校验所有字段
	getRes, err := s.vc.GetIndex(&vectors.GetIndexInput{
		VectorBucketName: aws.String(s.bucket),
		IndexName:        aws.String(index),
	})
	c.Assert(err, IsNil)
	c.Assert(*getRes.StatusCode, Equals, int64(200))
	idx := getRes.Index
	c.Assert(*idx.IndexName, Equals, index)
	c.Assert(*idx.IndexArn, Equals, *createRes.IndexArn)
	c.Assert(*idx.VectorBucketName, Equals, s.bucket)
	c.Assert(*idx.DataType, Equals, "float32")
	c.Assert(*idx.Dimension, Equals, int64(1024))
	c.Assert(*idx.DistanceMetric, Equals, "euclidean")
	c.Assert(*idx.CreationTime > 0, Equals, true)
	c.Assert(idx.MetadataConfiguration, NotNil)
	c.Assert(len(idx.MetadataConfiguration.NonFilterableMetadataKeys), Equals, 1)
	c.Assert(*idx.MetadataConfiguration.NonFilterableMetadataKeys[0], Equals, "color")

	// 列举索引
	listRes, err := s.vc.ListIndexes(&vectors.ListIndexesInput{
		VectorBucketName: aws.String(s.bucket),
		MaxResults:       aws.Long(100),
		Prefix:           aws.String(index),
	})
	c.Assert(err, IsNil)
	var found *vectors.VectorIndex
	for i := range listRes.Indexes {
		if listRes.Indexes[i].IndexName != nil && *listRes.Indexes[i].IndexName == index {
			found = listRes.Indexes[i]
			break
		}
	}
	c.Assert(found, NotNil, Commentf("created index %q not found in list", index))
	c.Assert(*found.IndexName, Equals, index)
	c.Assert(*found.IndexArn, Equals, *createRes.IndexArn)
	c.Assert(*found.VectorBucketName, Equals, s.bucket)
	c.Assert(*found.DataType, Equals, "float32")
	c.Assert(*found.Dimension, Equals, int64(1024))
	c.Assert(*found.DistanceMetric, Equals, "euclidean")
	c.Assert(*found.CreationTime > 0, Equals, true)
	c.Assert(found.MetadataConfiguration, NotNil)
	c.Assert(len(found.MetadataConfiguration.NonFilterableMetadataKeys), Equals, 1)
	c.Assert(*found.MetadataConfiguration.NonFilterableMetadataKeys[0], Equals, "color")

	// 删除索引
	delRes, err := s.vc.DeleteIndex(&vectors.DeleteIndexInput{
		VectorBucketName: aws.String(s.bucket),
		IndexName:        aws.String(index),
	})
	c.Assert(err, IsNil)
	c.Assert(*delRes.StatusCode, Equals, int64(200))
}

// TestVectors 用共享桶测试向量：建索引 → 写入 → 获取 → 列举 → 检索 → 删除向量 → 删索引。
func (s *Ks3VectorsSuite) TestVectors(c *C) {
	s.skipIfNotReady(c)

	index := "idx" + randLowStr(4)

	// 建索引（维度 4）
	_, err := s.vc.CreateIndex(&vectors.CreateIndexInput{
		VectorBucketName: aws.String(s.bucket),
		IndexName:        aws.String(index),
		DataType:         aws.String("float32"),
		Dimension:        aws.Long(4),
		DistanceMetric:   aws.String(vectors.DistanceMetricEuclidean),
	})
	c.Assert(err, IsNil)
	// 断言失败时兜底清理向量并删除索引，避免残留
	defer func() {
		s.cleanVectors(s.bucket, index)
		s.vc.DeleteIndex(&vectors.DeleteIndexInput{
			VectorBucketName: aws.String(s.bucket),
			IndexName:        aws.String(index),
		})
	}()

	// 写入向量
	_, err = s.vc.PutVectors(&vectors.PutVectorsInput{
		VectorBucketName: aws.String(s.bucket),
		IndexName:        aws.String(index),
		Vectors: []*vectors.Vector{
			{
				Key:      aws.String("k1"),
				Data:     &vectors.VectorData{Float32: []float32{1, 2, 3, 4}},
				Metadata: map[string]interface{}{"color": "red"},
			},
			{
				Key:      aws.String("k2"),
				Data:     &vectors.VectorData{Float32: []float32{5, 6, 7, 8}},
				Metadata: map[string]interface{}{"color": "blue"},
			},
		},
	})
	c.Assert(err, IsNil)

	// 写入后短暂等待，确保后续读取能读到
	time.Sleep(100 * time.Millisecond)

	// 获取向量
	getRes, err := s.vc.GetVectors(&vectors.GetVectorsInput{
		VectorBucketName: aws.String(s.bucket),
		IndexName:        aws.String(index),
		Keys:             []*string{aws.String("k1"), aws.String("k2")},
		ReturnData:       aws.Boolean(true),
		ReturnMetadata:   aws.Boolean(true),
	})
	c.Assert(err, IsNil)
	c.Assert(len(getRes.Vectors), Equals, 2)
	getByKey := func(key string) *vectors.Vector {
		for i := range getRes.Vectors {
			if getRes.Vectors[i].Key != nil && *getRes.Vectors[i].Key == key {
				return getRes.Vectors[i]
			}
		}
		return nil
	}
	gk1 := getByKey("k1")
	gk2 := getByKey("k2")
	c.Assert(gk1, NotNil)
	c.Assert(gk2, NotNil)
	c.Assert(gk1.Data, NotNil)
	c.Assert(gk2.Data, NotNil)
	// 校验 k1 完整 data 值
	c.Assert(len(gk1.Data.Float32), Equals, 4)
	c.Assert(gk1.Data.Float32[0], Equals, float32(1))
	c.Assert(gk1.Data.Float32[1], Equals, float32(2))
	c.Assert(gk1.Data.Float32[2], Equals, float32(3))
	c.Assert(gk1.Data.Float32[3], Equals, float32(4))
	// 校验 k1 metadata 值
	c.Assert(gk1.Metadata, DeepEquals, map[string]interface{}{"color": "red"})
	// 校验 k2 完整 data 值
	c.Assert(len(gk2.Data.Float32), Equals, 4)
	c.Assert(gk2.Data.Float32[0], Equals, float32(5))
	c.Assert(gk2.Data.Float32[3], Equals, float32(8))
	c.Assert(gk2.Metadata, DeepEquals, map[string]interface{}{"color": "blue"})

	// 列举向量
	listRes, err := s.vc.ListVectors(&vectors.ListVectorsInput{
		VectorBucketName: aws.String(s.bucket),
		IndexName:        aws.String(index),
		MaxResults:       aws.Long(100),
		ReturnData:       aws.Boolean(true),
		ReturnMetadata:   aws.Boolean(true),
	})
	c.Assert(err, IsNil)
	c.Assert(len(listRes.Vectors), Equals, 2)
	// 校验列举出的向量内容
	listByKey := func(key string) *vectors.Vector {
		for i := range listRes.Vectors {
			if listRes.Vectors[i].Key != nil && *listRes.Vectors[i].Key == key {
				return listRes.Vectors[i]
			}
		}
		return nil
	}
	lk1 := listByKey("k1")
	c.Assert(lk1, NotNil)
	c.Assert(len(lk1.Data.Float32), Equals, 4)
	c.Assert(lk1.Data.Float32[0], Equals, float32(1))
	c.Assert(lk1.Metadata, DeepEquals, map[string]interface{}{"color": "red"})

	// 相似性检索（filter color=red 只匹配 k1）
	queryRes, err := s.vc.QueryVectors(&vectors.QueryVectorsInput{
		VectorBucketName: aws.String(s.bucket),
		IndexName:        aws.String(index),
		QueryVector:      &vectors.VectorData{Float32: []float32{1, 2, 3, 4}},
		TopK:             aws.Long(2),
		Filter:           map[string]interface{}{"color": map[string]interface{}{"$eq": "red"}},
		ReturnData:       aws.Boolean(true),
		ReturnMetadata:   aws.Boolean(true),
		ReturnDistance:   aws.Boolean(true),
	})
	c.Assert(err, IsNil)
	c.Assert(len(queryRes.Vectors), Equals, 1)
	qv := queryRes.Vectors[0]
	c.Assert(*qv.Key, Equals, "k1")
	c.Assert(qv.Distance, NotNil)
	c.Assert(*qv.Distance < 1e-6, Equals, true)
	// 校验检索结果 data 和 metadata 值
	c.Assert(qv.Data, NotNil)
	c.Assert(len(qv.Data.Float32), Equals, 4)
	c.Assert(qv.Data.Float32[0], Equals, float32(1))
	c.Assert(qv.Metadata, DeepEquals, map[string]interface{}{"color": "red"})

	// 删除向量
	_, err = s.vc.DeleteVectors(&vectors.DeleteVectorsInput{
		VectorBucketName: aws.String(s.bucket),
		IndexName:        aws.String(index),
		Keys:             []*string{aws.String("k1"), aws.String("k2")},
	})
	c.Assert(err, IsNil)

	// 删索引
	_, err = s.vc.DeleteIndex(&vectors.DeleteIndexInput{
		VectorBucketName: aws.String(s.bucket),
		IndexName:        aws.String(index),
	})
	c.Assert(err, IsNil)
}

// TestVectorBucketPolicy 用共享桶测试策略的新增、获取、删除。
func (s *Ks3VectorsSuite) TestVectorBucketPolicy(c *C) {
	s.skipIfNotReady(c)
	if s.bucketArn == "" {
		c.Skip("bucket arn not available, skip policy test")
	}

	// 从共享桶 ARN 解析账号 ID 和 region 构造 Resource。
	arnParts := strings.Split(s.bucketArn, ":")
	if len(arnParts) < 5 {
		c.Skip("unexpected bucket arn: " + s.bucketArn)
	}
	accountID := arnParts[4]
	region := arnParts[3]
	principal := "krn:ksc:iam::" + accountID + ":root"
	resource := "krn:ksc:ks3vectors:" + region + ":" + accountID + ":bucket/" + s.bucket
	policy := `{"Version":"2008-10-17","Statement":[{"Sid":"1","Effect":"Allow","Principal":{"KSC":["` + principal + `"]},"Action":["ks3:GetVectorBucket"],"Resource":["` + resource + `"]}]}`

	putRes, err := s.vc.PutVectorBucketPolicy(&vectors.PutVectorBucketPolicyInput{
		VectorBucketName: aws.String(s.bucket),
		Policy:           aws.String(policy),
	})
	c.Assert(err, IsNil)
	c.Assert(*putRes.StatusCode, Equals, int64(200))

	// 获取策略
	getRes, err := s.vc.GetVectorBucketPolicy(&vectors.GetVectorBucketPolicyInput{
		VectorBucketName: aws.String(s.bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(getRes.Policy != "", Equals, true)

	// 删除策略
	delRes, err := s.vc.DeleteVectorBucketPolicy(&vectors.DeleteVectorBucketPolicyInput{
		VectorBucketName: aws.String(s.bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*delRes.StatusCode, Equals, int64(200))
}

// TestVectorServiceError 用参数错误（TopK 超范围）触发服务端 400，验证 RequestError 解析。
func (s *Ks3VectorsSuite) TestVectorServiceError(c *C) {
	s.skipIfNotReady(c)

	// 建临时索引
	index := "idx" + randLowStr(4)
	_, err := s.vc.CreateIndex(&vectors.CreateIndexInput{
		VectorBucketName: aws.String(s.bucket),
		IndexName:        aws.String(index),
		DataType:         aws.String("float32"),
		Dimension:        aws.Long(4),
		DistanceMetric:   aws.String(vectors.DistanceMetricEuclidean),
	})
	c.Assert(err, IsNil)
	defer s.vc.DeleteIndex(&vectors.DeleteIndexInput{
		VectorBucketName: aws.String(s.bucket),
		IndexName:        aws.String(index),
	})

	// TopK=999 超范围触发参数校验错误
	_, err = s.vc.QueryVectors(&vectors.QueryVectorsInput{
		VectorBucketName: aws.String(s.bucket),
		IndexName:        aws.String(index),
		QueryVector:      &vectors.VectorData{Float32: []float32{1, 2, 3, 4}},
		TopK:             aws.Long(999),
	})
	c.Assert(err, NotNil)

	reqErr, ok := err.(*apierr.RequestError)
	c.Assert(ok, Equals, true, Commentf("err should be *apierr.RequestError, got %T", err))
	c.Assert(reqErr.StatusCode(), Equals, 400)
	c.Assert(reqErr.Code(), Equals, "ValidationException")
	c.Assert(reqErr.RequestID() != "", Equals, true)
	// fieldList 拼进 message 一并返回
	c.Assert(strings.Contains(reqErr.Message(), "fieldList"), Equals, true)
	c.Assert(strings.Contains(reqErr.Message(), "topK"), Equals, true)
}
