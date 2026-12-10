package lib

import (
	"os"
	"strings"

	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/aws/credentials"
	"github.com/ks3sdklib/aws-sdk-go/service/bill"
	. "gopkg.in/check.v1"
)

// newBillClient 构造计量客户端；endpoint 通过 KS3_TEST_BILL_ENDPOINT 指定，为空时用默认值。
func newBillClient() *bill.BillClient {
	return bill.New(&aws.Config{
		Credentials: credentials.NewStaticCredentials(accessKeyID, accessKeySecret, ""),
		Region:      region,
		Endpoint:    os.Getenv("KS3_TEST_BILL_ENDPOINT"),
		DisableSSL:  true,
	})
}

func (s *Ks3utilCommandSuite) TestQueryKs3Data(c *C) {
	c.Skip("Skip TestQueryKs3Data")
	billClient := newBillClient()
	// 获取指定桶在20250901-20250902期间的用量详情
	resp, err := billClient.QueryKs3Data(&bill.QueryKs3DataInput{
		StartTime:   aws.String("20250901"),
		EndTime:     aws.String("20250902"),
		BucketNames: []string{bucket},
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.StatusCode, Equals, int64(200))
	c.Assert(len(resp.Ks3DataResult.Data.Buckets), Equals, 2)

	// 错误参数，BucketNames超过5个
	resp, err = billClient.QueryKs3Data(&bill.QueryKs3DataInput{
		StartTime:   aws.String("20250901"),
		EndTime:     aws.String("20250902"),
		BucketNames: []string{"bucket1", "bucket2", "bucket3", "bucket4", "bucket5", "bucket6"},
	})
	c.Assert(err, NotNil)
	c.Assert(*resp.StatusCode, Equals, int64(400))
	c.Assert(strings.Contains(err.Error(), "The number of specified buckets can not exceed 5"), Equals, true)

	// 错误参数，跨月查询
	resp, err = billClient.QueryKs3Data(&bill.QueryKs3DataInput{
		StartTime:   aws.String("20250831"),
		EndTime:     aws.String("20250901"),
		BucketNames: []string{bucket},
	})
	c.Assert(err, NotNil)
	c.Assert(*resp.StatusCode, Equals, int64(400))
	c.Assert(strings.Contains(err.Error(), "StartTime and EndTime should be in the same month"), Equals, true)

	// 错误参数，StartTime大于EndTime
	resp, err = billClient.QueryKs3Data(&bill.QueryKs3DataInput{
		StartTime:   aws.String("20250902"),
		EndTime:     aws.String("20250901"),
		BucketNames: []string{bucket},
	})
	c.Assert(err, NotNil)
	c.Assert(*resp.StatusCode, Equals, int64(400))
	c.Assert(strings.Contains(err.Error(), "The EndTime should be later than the StartTime"), Equals, true)

	// 12 位时间（yyyyMMddHHmm）原样发送，不补位
	resp, err = billClient.QueryKs3Data(&bill.QueryKs3DataInput{
		StartTime:   aws.String("202509010000"),
		EndTime:     aws.String("202509022359"),
		BucketNames: []string{bucket},
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.StatusCode, Equals, int64(200))

	// 非法位数客户端校验失败，不发起请求
	resp, err = billClient.QueryKs3Data(&bill.QueryKs3DataInput{
		StartTime:   aws.String("202509"),
		EndTime:     aws.String("20250902"),
		BucketNames: []string{bucket},
	})
	c.Assert(err, NotNil)
	c.Assert(strings.Contains(err.Error(), "the valid format is yyyyMMdd or yyyyMMddHHmm"), Equals, true)

	// 获取指定桶在20250901-20250902期间指定的用量详情
	Ks3ProductList := []string{"DataSize", "NetworkFlowUp", "NetworkFlow", "CDNFlow", "ReplicationFlow", "RequestsGet", "RequestsPut", "RestoreSize", "TagNum", "BandwidthUp", "BandwidthDown", "NetBandwidthUp", "NetBandwidthDown", "CDNBandwidthDown", "IntranetBandwidthUp", "IntranetBandwidthDown", "IntranetFlowUp", "IntranetFlowDown", "ObjectNum"}
	for _, val := range Ks3ProductList {
		resp, err = billClient.QueryKs3Data(&bill.QueryKs3DataInput{
			StartTime:   aws.String("20250901"),
			EndTime:     aws.String("20250902"),
			BucketNames: []string{bucket},
			Ks3Products: []string{val},
		})
		c.Assert(err, IsNil)
		c.Assert(*resp.StatusCode, Equals, int64(200))
		c.Assert(len(resp.Ks3DataResult.Data.Buckets), Equals, 2)
	}

	// 同时指定多个用量详情
	resp, err = billClient.QueryKs3Data(&bill.QueryKs3DataInput{
		StartTime:   aws.String("20250901"),
		EndTime:     aws.String("20250902"),
		BucketNames: []string{bucket},
		Ks3Products: Ks3ProductList,
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.StatusCode, Equals, int64(200))
	c.Assert(len(resp.Ks3DataResult.Data.Buckets), Equals, 2)

	// 指定一个错误的用量详情
	resp, err = billClient.QueryKs3Data(&bill.QueryKs3DataInput{
		StartTime:   aws.String("20250901"),
		EndTime:     aws.String("20250902"),
		BucketNames: []string{bucket},
		Ks3Products: []string{"Test"},
	})
	c.Assert(err, NotNil)
	c.Assert(*resp.StatusCode, Equals, int64(400))
	c.Assert(strings.Contains(err.Error(), "Invalid Ks3Product"), Equals, true)
}

func (s *Ks3utilCommandSuite) TestQueryBucketRank(c *C) {
	c.Skip("Skip TestQueryBucketRank")
	billClient := newBillClient()
	// 获取20250901-20250902期间，按数据量排序的前200个桶
	resp, err := billClient.QueryBucketRank(&bill.QueryBucketRankInput{
		StartTime: aws.String("20250901"),
		EndTime:   aws.String("20250902"),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.StatusCode, Equals, int64(200))

	// 获取20250901-20250902期间，按数据量排序的前500个桶
	resp, err = billClient.QueryBucketRank(&bill.QueryBucketRankInput{
		StartTime: aws.String("20250901"),
		EndTime:   aws.String("20250902"),
		Number:    aws.Long(500),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.StatusCode, Equals, int64(200))

	// 设置Number超过500
	resp, err = billClient.QueryBucketRank(&bill.QueryBucketRankInput{
		StartTime: aws.String("20250901"),
		EndTime:   aws.String("20250902"),
		Number:    aws.Long(501),
	})
	c.Assert(err, NotNil)
	c.Assert(*resp.StatusCode, Equals, int64(400))
	c.Assert(strings.Contains(err.Error(), "Param Number should be [1, 500]"), Equals, true)

	// 错误参数，StartTime大于EndTime
	resp, err = billClient.QueryBucketRank(&bill.QueryBucketRankInput{
		StartTime: aws.String("20250902"),
		EndTime:   aws.String("20250901"),
	})
	c.Assert(err, NotNil)
	c.Assert(*resp.StatusCode, Equals, int64(400))

	// 12 位时间（yyyyMMddHHmm）原样发送，不补位
	resp, err = billClient.QueryBucketRank(&bill.QueryBucketRankInput{
		StartTime: aws.String("202509010000"),
		EndTime:   aws.String("202509022359"),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.StatusCode, Equals, int64(200))

	// 非法位数客户端校验失败，不发起请求
	resp, err = billClient.QueryBucketRank(&bill.QueryBucketRankInput{
		StartTime: aws.String("202509"),
		EndTime:   aws.String("20250902"),
	})
	c.Assert(err, NotNil)
	c.Assert(strings.Contains(err.Error(), "the valid format is yyyyMMdd or yyyyMMddHHmm"), Equals, true)

	// 获取指定桶在20250901-20250902期间，按指定用量排序的前200个桶
	Ks3ProductList := []string{"DataSize", "Flow", "RequestsGet", "RequestsPut"}
	for _, val := range Ks3ProductList {
		resp, err = billClient.QueryBucketRank(&bill.QueryBucketRankInput{
			StartTime:   aws.String("20250901"),
			EndTime:     aws.String("20250902"),
			Ks3Products: []string{val},
		})
		c.Assert(err, IsNil)
		c.Assert(*resp.StatusCode, Equals, int64(200))
	}

	// 同时指定多个用量详情
	resp, err = billClient.QueryBucketRank(&bill.QueryBucketRankInput{
		StartTime:   aws.String("20250901"),
		EndTime:     aws.String("20250902"),
		Ks3Products: Ks3ProductList,
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.StatusCode, Equals, int64(200))
}

func (s *Ks3utilCommandSuite) TestQueryKs3Capacity(c *C) {
	c.Skip("Skip TestQueryKs3Capacity")
	billClient := newBillClient()
	// 查询指定桶在20250901-20250902期间的容量
	resp, err := billClient.QueryKs3Capacity(&bill.QueryKs3CapacityInput{
		StartTime:   aws.String("20250901"),
		EndTime:     aws.String("20250902"),
		BucketNames: []string{bucket},
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.StatusCode, Equals, int64(200))
	c.Assert(len(resp.Ks3CapacityResult.Data.Buckets), Equals, 2)
	if len(resp.Ks3CapacityResult.Data.Buckets) > 0 {
		// 存储类型为动态 key，如 STANDARD
		c.Assert(resp.Ks3CapacityResult.Data.Buckets[0].StorageClasses["STANDARD"], NotNil)
	}

	// 错误参数，BucketNames超过5个
	resp, err = billClient.QueryKs3Capacity(&bill.QueryKs3CapacityInput{
		StartTime:   aws.String("20250901"),
		EndTime:     aws.String("20250902"),
		BucketNames: []string{"bucket1", "bucket2", "bucket3", "bucket4", "bucket5", "bucket6"},
	})
	c.Assert(err, NotNil)
	c.Assert(*resp.StatusCode, Equals, int64(400))
}

func (s *Ks3utilCommandSuite) TestQueryKs3TopData(c *C) {
	c.Skip("Skip TestQueryKs3TopData")
	billClient := newBillClient()
	// 查询指定桶在20250901-20250902期间 Object 维度的流量TOP
	resp, err := billClient.QueryKs3TopData(&bill.QueryKs3TopDataInput{
		StartTime:   aws.String("20250901"),
		EndTime:     aws.String("20250902"),
		BucketNames: []string{bucket},
		Transfers:   []string{"Object"},
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.StatusCode, Equals, int64(200))
	c.Assert(len(resp.Ks3TopDataResult.Data.Buckets), Equals, 2)

	// 未指定 Transfer/Request 时服务端报错
	_, err = billClient.QueryKs3TopData(&bill.QueryKs3TopDataInput{
		StartTime:   aws.String("20250901"),
		EndTime:     aws.String("20250902"),
		BucketNames: []string{bucket},
	})
	c.Assert(err, NotNil)
	c.Assert(strings.Contains(err.Error(), "At least one of Transfer or Request"), Equals, true)
}
