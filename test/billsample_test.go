package lib

import (
	"os"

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

// TestQueryKs3Data 桶用量详情查询示例。
func (s *KS3TestSuite) TestQueryKs3Data(c *C) {
	c.Skip("Skip TestQueryKs3Data")
	billClient := newBillClient()
	resp, err := billClient.QueryKs3Data(&bill.QueryKs3DataInput{
		StartTime:   aws.String("20261201"),
		EndTime:     aws.String("20261202"),
		BucketNames: []string{bucket},
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.StatusCode, Equals, int64(200))
}

// TestQueryBucketRank 桶用量排序查询示例。
func (s *KS3TestSuite) TestQueryBucketRank(c *C) {
	c.Skip("Skip TestQueryBucketRank")
	billClient := newBillClient()
	resp, err := billClient.QueryBucketRank(&bill.QueryBucketRankInput{
		StartTime: aws.String("20261201"),
		EndTime:   aws.String("20261202"),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.StatusCode, Equals, int64(200))
}

// TestQueryKs3Capacity 桶容量详情查询示例。
func (s *KS3TestSuite) TestQueryKs3Capacity(c *C) {
	c.Skip("Skip TestQueryKs3Capacity")
	billClient := newBillClient()
	resp, err := billClient.QueryKs3Capacity(&bill.QueryKs3CapacityInput{
		StartTime:   aws.String("20261201"),
		EndTime:     aws.String("20261202"),
		BucketNames: []string{bucket},
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.StatusCode, Equals, int64(200))
}

// TestQueryKs3TopData TOP 用量查询示例。
func (s *KS3TestSuite) TestQueryKs3TopData(c *C) {
	c.Skip("Skip TestQueryKs3TopData")
	billClient := newBillClient()
	resp, err := billClient.QueryKs3TopData(&bill.QueryKs3TopDataInput{
		StartTime:   aws.String("20261201"),
		EndTime:     aws.String("20261202"),
		BucketNames: []string{bucket},
		Transfers:   []string{"Object"},
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.StatusCode, Equals, int64(200))
}
