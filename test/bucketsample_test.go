package lib

import (
	"context"
	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/service/s3"
	. "gopkg.in/check.v1"
	"time"
)

// TestListBuckets 列举桶过滤
func (s *Ks3utilCommandSuite) TestListBuckets(c *C) {
	// 创建不同存储类型的测试桶
	bucketName1 := commonNamePrefix + "list1-" + randLowStr(8)
	bucketName2 := commonNamePrefix + "list2-" + randLowStr(8)
	_, err := client.CreateBucket(&s3.CreateBucketInput{
		Bucket:     aws.String(bucketName1),
		BucketType: aws.String(s3.BucketTypeNormal),
	})
	c.Assert(err, IsNil)
	_, err = client.CreateBucket(&s3.CreateBucketInput{
		Bucket:     aws.String(bucketName2),
		BucketType: aws.String(s3.BucketTypeIA),
	})
	c.Assert(err, IsNil)
	defer func() {
		s.DeleteBucket(bucketName1, c)
		s.DeleteBucket(bucketName2, c)
	}()

	// 多个前缀过滤（或关系）
	resp, err := client.ListBuckets(&s3.ListBucketsInput{
		Prefixes: []string{commonNamePrefix + "list1", commonNamePrefix + "list2"},
	})
	c.Assert(err, IsNil)
	names := make(map[string]bool)
	for _, b := range resp.Buckets {
		names[*b.Name] = true
	}
	c.Check(names[bucketName1], Equals, true)
	c.Check(names[bucketName2], Equals, true)

	// 按存储类型过滤，只匹配低频桶
	resp, err = client.ListBuckets(&s3.ListBucketsInput{
		BucketTypes: []string{s3.BucketTypeIA},
	})
	c.Assert(err, IsNil)
	names = make(map[string]bool)
	for _, b := range resp.Buckets {
		names[*b.Name] = true
	}
	c.Check(names[bucketName1], Equals, false)
	c.Check(names[bucketName2], Equals, true)

	// 前缀匹配bucket1 + 不存在的区域（且关系），验证两个桶都不在结果中
	resp, err = client.ListBuckets(&s3.ListBucketsInput{
		Prefixes: []string{commonNamePrefix + "list1"},
		Regions:  []string{"non-exist-region"},
	})
	c.Assert(err, IsNil)
	found := false
	for _, b := range resp.Buckets {
		if *b.Name == bucketName1 || *b.Name == bucketName2 {
			found = true
			break
		}
	}
	c.Check(found, Equals, false)
}

// TestBucket 创建bucket
func (s *Ks3utilCommandSuite) TestBucket(c *C) {
	// 创建bucket
	bucketName := commonNamePrefix + randLowStr(10)
	_, err := client.CreateBucket(&s3.CreateBucketInput{
		Bucket: aws.String(bucketName),
		ACL:    aws.String(s3.ACLPublicRead),
		//ProjectId:  aws.String("1232"), //项目ID
		BucketType:      aws.String(s3.BucketTypeNormal),
		BucketVisitType: aws.String(s3.BucketVisitTypeNormal),
	})
	c.Assert(err, IsNil)

	// 判断bucket桶是否存在
	exist, err := client.HeadBucketExist(bucketName)
	c.Assert(err, IsNil)
	c.Assert(exist, Equals, true)

	// 获取bucket信息
	headResp, err := client.HeadBucket(&s3.HeadBucketInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*headResp.Metadata[s3.HTTPHeaderAmzBucketType], Equals, s3.BucketTypeNormal)
	c.Assert(*headResp.Metadata[s3.HTTPHeaderAmzBucketVisitType], Equals, s3.BucketVisitTypeNormal)

	// 获取bucket列表
	listResp, err := client.ListBuckets(&s3.ListBucketsInput{})
	c.Assert(err, IsNil)
	for _, bucketInfo := range listResp.Buckets {
		if *bucketInfo.Name == bucketName {
			c.Assert(*bucketInfo.Type, Equals, s3.BucketTypeNormal)
			c.Assert(*bucketInfo.VisitType, Equals, s3.BucketVisitTypeNormal)
			c.Assert(*bucketInfo.DataRedundancyType, Equals, s3.DataRedundancyTypeLRS)
			// 验证BucketCreatorInfo
			c.Assert(bucketInfo.BucketCreatorInfo, NotNil)
			c.Assert(*bucketInfo.BucketCreatorInfo.AccessKeyId, Not(Equals), "")
			c.Assert(*bucketInfo.BucketCreatorInfo.KRN, Not(Equals), "")
			c.Assert(*bucketInfo.BucketCreatorInfo.IpAddress, Not(Equals), "")
		}
	}

	// 删除bucket
	_, err = client.DeleteBucket(&s3.DeleteBucketInput{
		Bucket: aws.String(bucketName),
	})
	c.Assert(err, IsNil)
}

// TestBucketAcl bucket acl
func (s *Ks3utilCommandSuite) TestBucketAcl(c *C) {
	_, err := client.PutBucketACL(&s3.PutBucketACLInput{
		Bucket: aws.String(bucket),
		ACL:    aws.String(s3.ACLPublicRead),
	})
	c.Assert(err, IsNil)

	resp, err := client.GetBucketACL(&s3.GetBucketACLInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(s3.GetCannedACL(resp.Grants), Equals, s3.ACLPublicRead)
}

// TestBucketLifecycle bucket lifecycle
func (s *Ks3utilCommandSuite) TestBucketLifecycle(c *C) {
	// 设置桶访问追踪配置
	_, err := client.PutBucketAccessMonitor(&s3.PutBucketAccessMonitorInput{
		Bucket: aws.String(bucket),
		AccessMonitorConfiguration: &s3.AccessMonitorConfiguration{
			Status: aws.String(s3.StatusEnabled),
		},
	})
	c.Assert(err, IsNil)

	// 等待配置生效
	time.Sleep(time.Second * 120)

	// 获取桶访问追踪配置
	accessMonitorResp, err := client.GetBucketAccessMonitor(&s3.GetBucketAccessMonitorInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*accessMonitorResp.AccessMonitorConfiguration.Status, Equals, s3.StatusEnabled)

	lifecycleConfiguration := &s3.LifecycleConfiguration{
		Rules: []*s3.LifecycleRule{
			{
				ID: aws.String("rule1"),
				Filter: &s3.LifecycleFilter{
					Prefix: aws.String("prefix1/"),
				},
				Status: aws.String(s3.StatusEnabled),
				Expiration: &s3.LifecycleExpiration{
					Days: aws.Long(90),
				},
				Transitions: []*s3.Transition{
					{
						StorageClass: aws.String(s3.StorageClassIA),
						Days:         aws.Long(30),
					},
				},
				AbortIncompleteMultipartUpload: &s3.AbortIncompleteMultipartUpload{
					DaysAfterInitiation: aws.Long(60),
				},
			},
			{
				ID: aws.String("rule2"),
				Filter: &s3.LifecycleFilter{
					And: &s3.And{
						Prefix: aws.String("prefix2/"),
						Tags: []*s3.Tag{
							{
								Key:   aws.String("key1"),
								Value: aws.String("value1"),
							},
						},
					},
				},
				Status: aws.String(s3.StatusEnabled),
				Transitions: []*s3.Transition{
					{
						Days:                 aws.Long(30),
						StorageClass:         aws.String(s3.StorageClassIA),
						IsAccessTime:         aws.Boolean(true),
						ReturnToStdWhenVisit: aws.Boolean(true),
					},
				},
			},
			{
				ID: aws.String("rule3"),
				Filter: &s3.LifecycleFilter{
					Prefix:                aws.String("prefix3/"),
					ObjectSizeGreaterThan: aws.Long(1024),
					ObjectSizeLessThan:    aws.Long(10240),
				},
				Status: aws.String(s3.StatusEnabled),
				Expiration: &s3.LifecycleExpiration{
					Days: aws.Long(30),
				},
			},
			{
				ID: aws.String("rule4"),
				Filter: &s3.LifecycleFilter{
					Prefix: aws.String("aaa/"),
					Nots: &s3.Nots{
						NotList: []*s3.Not{
							{
								Prefix: aws.String("aaa/bbb/"),
							},
						},
					},
				},
				Status: aws.String(s3.StatusEnabled),
				Expiration: &s3.LifecycleExpiration{
					Days: aws.Long(30),
				},
			},
			{
				ID: aws.String("rule5"),
				Filter: &s3.LifecycleFilter{
					Prefix: aws.String(""),
					Nots: &s3.Nots{
						NotList: []*s3.Not{
							{
								Prefix: aws.String("aaa/"),
								Tag: &s3.Tag{
									Key:   aws.String("111"),
									Value: aws.String("222"),
								},
							},
							{
								Prefix: aws.String("bbb/"),
								Tag: &s3.Tag{
									Key:   aws.String("333"),
									Value: aws.String("444"),
								},
							},
						},
					},
				},
				Status: aws.String(s3.StatusEnabled),
				Expiration: &s3.LifecycleExpiration{
					Days: aws.Long(30),
				},
			},
			{
				ID: aws.String("rule6"),
				Filter: &s3.LifecycleFilter{
					And: &s3.And{
						Prefix: aws.String("aaa/"),
						Tags: []*s3.Tag{
							{
								Key:   aws.String("111"),
								Value: aws.String("222"),
							},
							{
								Key:   aws.String("333"),
								Value: aws.String("444"),
							},
						},
					},
					Nots: &s3.Nots{
						NotList: []*s3.Not{
							{
								Prefix: aws.String("aaa/bbb/"),
							},
							{
								Prefix: aws.String("aaa/ccc/"),
							},
						},
					},
				},
				Status: aws.String(s3.StatusEnabled),
				Expiration: &s3.LifecycleExpiration{
					Days: aws.Long(30),
				},
			},
		},
	}
	// 设置桶生命周期规则
	_, err = client.PutBucketLifecycle(&s3.PutBucketLifecycleInput{
		Bucket:                 aws.String(bucket),
		LifecycleConfiguration: lifecycleConfiguration,
		AllowSameActionOverlap: aws.Boolean(true),
	})
	c.Assert(err, IsNil)

	// 获取桶生命周期规则
	resp, err := client.GetBucketLifecycle(&s3.GetBucketLifecycleInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(len(resp.Rules), Equals, 6)
	c.Assert(*resp.Rules[0].ID, Equals, "rule1")
	c.Assert(*resp.Rules[0].Filter.Prefix, Equals, "prefix1/")
	c.Assert(*resp.Rules[0].Status, Equals, s3.StatusEnabled)
	c.Assert(*resp.Rules[0].Expiration.Days, Equals, int64(90))
	c.Assert(*resp.Rules[0].Transitions[0].StorageClass, Equals, s3.StorageClassIA)
	c.Assert(*resp.Rules[0].Transitions[0].Days, Equals, int64(30))
	c.Assert(*resp.Rules[0].AbortIncompleteMultipartUpload.DaysAfterInitiation, Equals, int64(60))
	c.Assert(*resp.Rules[1].ID, Equals, "rule2")
	c.Assert(*resp.Rules[1].Filter.And.Prefix, Equals, "prefix2/")
	c.Assert(len(resp.Rules[1].Filter.And.Tags), Equals, 1)
	c.Assert(*resp.Rules[1].Filter.And.Tags[0].Key, Equals, "key1")
	c.Assert(*resp.Rules[1].Filter.And.Tags[0].Value, Equals, "value1")
	c.Assert(*resp.Rules[1].Status, Equals, s3.StatusEnabled)
	c.Assert(*resp.Rules[1].Transitions[0].StorageClass, Equals, s3.StorageClassIA)
	c.Assert(*resp.Rules[1].Transitions[0].Days, Equals, int64(30))
	c.Assert(*resp.Rules[1].Transitions[0].IsAccessTime, Equals, true)
	c.Assert(*resp.Rules[1].Transitions[0].ReturnToStdWhenVisit, Equals, true)
	c.Assert(*resp.Metadata[s3.HTTPHeaderAmzAllowSameActionOverlap], Equals, "true")
	c.Assert(*resp.Rules[2].ID, Equals, "rule3")
	c.Assert(*resp.Rules[2].Filter.Prefix, Equals, "prefix3/")
	c.Assert(*resp.Rules[2].Filter.ObjectSizeGreaterThan, Equals, int64(1024))
	c.Assert(*resp.Rules[2].Filter.ObjectSizeLessThan, Equals, int64(10240))
	c.Assert(*resp.Rules[2].Status, Equals, s3.StatusEnabled)
	c.Assert(*resp.Rules[2].Expiration.Days, Equals, int64(30))
	c.Assert(*resp.Rules[3].ID, Equals, "rule4")
	c.Assert(*resp.Rules[3].Filter.Prefix, Equals, "aaa/")
	c.Assert(len(resp.Rules[3].Filter.Nots.NotList), Equals, 1)
	c.Assert(*resp.Rules[3].Filter.Nots.NotList[0].Prefix, Equals, "aaa/bbb/")
	c.Assert(*resp.Rules[3].Status, Equals, s3.StatusEnabled)
	c.Assert(*resp.Rules[3].Expiration.Days, Equals, int64(30))
	c.Assert(*resp.Rules[4].ID, Equals, "rule5")
	c.Assert(*resp.Rules[4].Filter.Prefix, Equals, "")
	c.Assert(len(resp.Rules[4].Filter.Nots.NotList), Equals, 2)
	c.Assert(*resp.Rules[4].Filter.Nots.NotList[0].Prefix, Equals, "aaa/")
	c.Assert(*resp.Rules[4].Filter.Nots.NotList[0].Tag.Key, Equals, "111")
	c.Assert(*resp.Rules[4].Filter.Nots.NotList[0].Tag.Value, Equals, "222")
	c.Assert(*resp.Rules[4].Filter.Nots.NotList[1].Prefix, Equals, "bbb/")
	c.Assert(*resp.Rules[4].Filter.Nots.NotList[1].Tag.Key, Equals, "333")
	c.Assert(*resp.Rules[4].Filter.Nots.NotList[1].Tag.Value, Equals, "444")
	c.Assert(*resp.Rules[4].Status, Equals, s3.StatusEnabled)
	c.Assert(*resp.Rules[4].Expiration.Days, Equals, int64(30))
	c.Assert(*resp.Rules[5].ID, Equals, "rule6")
	c.Assert(*resp.Rules[5].Filter.And.Prefix, Equals, "aaa/")
	c.Assert(len(resp.Rules[5].Filter.And.Tags), Equals, 2)
	c.Assert(*resp.Rules[5].Filter.And.Tags[0].Key, Equals, "111")
	c.Assert(*resp.Rules[5].Filter.And.Tags[0].Value, Equals, "222")
	c.Assert(*resp.Rules[5].Filter.And.Tags[1].Key, Equals, "333")
	c.Assert(*resp.Rules[5].Filter.And.Tags[1].Value, Equals, "444")
	c.Assert(len(resp.Rules[5].Filter.Nots.NotList), Equals, 2)
	c.Assert(*resp.Rules[5].Filter.Nots.NotList[0].Prefix, Equals, "aaa/bbb/")
	c.Assert(*resp.Rules[5].Filter.Nots.NotList[1].Prefix, Equals, "aaa/ccc/")
	c.Assert(*resp.Rules[5].Status, Equals, s3.StatusEnabled)
	c.Assert(*resp.Rules[5].Expiration.Days, Equals, int64(30))

	// 删除桶生命周期规则
	_, err = client.DeleteBucketLifecycle(&s3.DeleteBucketLifecycleInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}

// TestBucketCors bucket cors
func (s *Ks3utilCommandSuite) TestBucketCors(c *C) {
	// 配置CORS规则
	corsConfiguration := &s3.CORSConfiguration{
		Rules: []*s3.CORSRule{
			{
				AllowedHeaders: []string{
					"*",
				},
				AllowedMethods: []string{
					"PUT", "GET", "HEAD", "DELETE",
				},
				AllowedOrigins: []string{
					"*",
				},
				ExposeHeaders: []string{
					"ETag", "x-kss-meta-test",
				},
				MaxAgeSeconds: aws.Long(100),
			},
			{
				AllowedHeaders: []string{
					"x-kss-meta-test1", "x-kss-meta-test2",
				},
				AllowedMethods: []string{
					"GET", "HEAD",
				},
				AllowedOrigins: []string{
					"https://example1.com", "https://example2.com",
				},
				ExposeHeaders: []string{
					"ETag", "x-kss-acl",
				},
				MaxAgeSeconds: aws.Long(200),
			},
		},
		NonCrossOriginResponseVary: aws.Boolean(true),
	}
	// 设置桶的CORS配置
	_, err := client.PutBucketCORS(&s3.PutBucketCORSInput{
		Bucket:            aws.String(bucket),
		CORSConfiguration: corsConfiguration,
	})
	c.Assert(err, IsNil)

	// 获取桶的CORS配置
	resp, err := client.GetBucketCORS(&s3.GetBucketCORSInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(len(resp.CORSConfiguration.Rules), Equals, 2)
	c.Assert(resp.CORSConfiguration.Rules[0].AllowedHeaders, DeepEquals, []string{"*"})
	c.Assert(resp.CORSConfiguration.Rules[0].AllowedMethods, DeepEquals, []string{"PUT", "GET", "HEAD", "DELETE"})
	c.Assert(resp.CORSConfiguration.Rules[0].AllowedOrigins, DeepEquals, []string{"*"})
	c.Assert(resp.CORSConfiguration.Rules[0].ExposeHeaders, DeepEquals, []string{"ETag", "x-kss-meta-test"})
	c.Assert(*resp.CORSConfiguration.Rules[0].MaxAgeSeconds, Equals, int64(100))
	c.Assert(resp.CORSConfiguration.Rules[1].AllowedHeaders, DeepEquals, []string{"x-kss-meta-test1", "x-kss-meta-test2"})
	c.Assert(resp.CORSConfiguration.Rules[1].AllowedMethods, DeepEquals, []string{"GET", "HEAD"})
	c.Assert(resp.CORSConfiguration.Rules[1].AllowedOrigins, DeepEquals, []string{"https://example1.com", "https://example2.com"})
	c.Assert(resp.CORSConfiguration.Rules[1].ExposeHeaders, DeepEquals, []string{"ETag", "x-kss-acl"})
	c.Assert(*resp.CORSConfiguration.Rules[1].MaxAgeSeconds, Equals, int64(200))
	c.Assert(*resp.CORSConfiguration.NonCrossOriginResponseVary, Equals, true)

	// 删除桶的CORS配置
	_, err = client.DeleteBucketCORS(&s3.DeleteBucketCORSInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}

// TestSetBucketLog bucket log
func (s *Ks3utilCommandSuite) TestSetBucketLog(c *C) {
	logStatus := &s3.BucketLoggingStatus{
		LoggingEnabled: &s3.LoggingEnabled{
			TargetBucket: aws.String(bucket),
			TargetPrefix: aws.String(bucket),
		},
	}
	_, err := client.PutBucketLogging(&s3.PutBucketLoggingInput{
		Bucket:              aws.String(bucket),
		BucketLoggingStatus: logStatus,
	})
	c.Assert(err, IsNil)

	_, err = client.GetBucketLogging(&s3.GetBucketLoggingInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}

// TestBucketMirror bucket mirror
func (s *Ks3utilCommandSuite) TestBucketMirror(c *C) {
	bucketMirror := &s3.BucketMirror{
		Version:          aws.String("V3"),   //回源类型
		UseDefaultRobots: aws.Boolean(false), //是否使用默认的robots.txt，如果为true则会在bucket下生成一个robots.txt。
		//异步回源规则，该字段与sync_mirror_rules必须至少有一个，可同时存在。
		AsyncMirrorRule: &s3.AsyncMirrorRule{
			//一组源站url，数量不超过10个，url必须以http或者https开头，域名部分最多不超过256个字符，path部分最多不超过1024个字符。
			MirrorUrls: []*string{
				aws.String("https://example1.com"),
				aws.String("https://example2.com"),
			},
			SavingSetting: &s3.SavingSetting{
				ACL: aws.String("private"),
			},
			MirrorType: aws.String("V4"),
		},
		//一组同步回源规则，最多可配置20个。该字段与async_mirror_rule必须至少有一个，可同时存在。
		SyncMirrorRules: []*s3.SyncMirrorRules{
			{
				//回源触发条件，可不填，不填表示对该bucket中不存在的object发送get请求时，将会触发回源。
				MatchCondition: s3.MatchCondition{
					//触发回源的http状态码，目前仅支持404一种。
					HTTPCodes: []*string{
						aws.String("404"),
					},
					//当请求的object key的前缀与任意一个key_prefix匹配时触发回源，仅支持一个前缀
					KeyPrefixes: []*string{
						aws.String("abc"),
					},
				},
				//源站url,必须以http或者https开头，域名部分最多不超过256个字符，path部分最多不超过1024个字符。
				MirrorURL: aws.String("https://v-ks-a-i.originalvod.com"),
				//ks3请求源站时的配置，可不填。
				MirrorRequestSetting: &s3.MirrorRequestSetting{
					//ks3请求源站时是否将客户端请求ks3时的query string透传给源站。
					PassQueryString: aws.Boolean(false),
					//设置访问源站时，是否follow 302/301。
					Follow3Xx: aws.Boolean(false),
					//ks3请求源站时的header配置，注意以下的属性有优先级:set_headers > remove_headers > pass_all > pass_headers。
					HeaderSetting: &s3.HeaderSetting{
						//自定义header，这些header的key和value均是固定的，ks3请求源站时会带上这些header。
						SetHeaders: []*s3.SetHeaders{
							{
								Key:   aws.String("a"),
								Value: aws.String("b"),
							},
						},
						//从客户端发给ks3的header中移除以下指定的header，通常与pass_all或者pass_headers配合使用，只能指定header中的key，不能指定value
						RemoveHeaders: []*s3.RemoveHeaders{
							{
								Key: aws.String("c"),
							},
							{
								Key: aws.String("d"),
							},
						},
						//将客户端发给ks3的header全部透传给源站，该字段与pass_headers互斥。
						PassAll: aws.Boolean(false),
						//将客户端发给ks3的header中指定的几个透传给源站，只能指定header中的key，不能指定value。
						PassHeaders: []*s3.PassHeaders{
							{
								Key: aws.String("key"),
							},
						},
					},
				},
				//
				SavingSetting: &s3.SavingSetting{
					ACL: aws.String("private"),
				},
				MirrorType: aws.String("V6"),
			},
		},
	}

	// 设置桶的镜像回源规则
	_, err := client.PutBucketMirror(&s3.PutBucketMirrorInput{
		Bucket:       aws.String(bucket), // Required
		BucketMirror: bucketMirror,
	})
	c.Assert(err, IsNil)

	// 获取桶的镜像回源规则
	resp, err := client.GetBucketMirror(&s3.GetBucketMirrorInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.BucketMirror.Version, Equals, "V3")
	c.Assert(*resp.BucketMirror.UseDefaultRobots, Equals, false)
	c.Assert(len(resp.BucketMirror.AsyncMirrorRule.MirrorUrls), Equals, 2)
	c.Assert(*resp.BucketMirror.AsyncMirrorRule.MirrorUrls[0], Equals, "https://example1.com")
	c.Assert(*resp.BucketMirror.AsyncMirrorRule.MirrorUrls[1], Equals, "https://example2.com")
	c.Assert(*resp.BucketMirror.AsyncMirrorRule.SavingSetting.ACL, Equals, "private")
	c.Assert(*resp.BucketMirror.AsyncMirrorRule.MirrorType, Equals, "V4")
	c.Assert(len(resp.BucketMirror.SyncMirrorRules), Equals, 1)
	c.Assert(*resp.BucketMirror.SyncMirrorRules[0].MatchCondition.HTTPCodes[0], Equals, "404")
	c.Assert(*resp.BucketMirror.SyncMirrorRules[0].MatchCondition.KeyPrefixes[0], Equals, "abc")
	c.Assert(*resp.BucketMirror.SyncMirrorRules[0].MirrorURL, Equals, "https://v-ks-a-i.originalvod.com")
	c.Assert(*resp.BucketMirror.SyncMirrorRules[0].MirrorRequestSetting.PassQueryString, Equals, false)
	c.Assert(*resp.BucketMirror.SyncMirrorRules[0].MirrorRequestSetting.Follow3Xx, Equals, false)
	c.Assert(len(resp.BucketMirror.SyncMirrorRules[0].MirrorRequestSetting.HeaderSetting.SetHeaders), Equals, 1)
	c.Assert(*resp.BucketMirror.SyncMirrorRules[0].MirrorRequestSetting.HeaderSetting.SetHeaders[0].Key, Equals, "a")
	c.Assert(*resp.BucketMirror.SyncMirrorRules[0].MirrorRequestSetting.HeaderSetting.SetHeaders[0].Value, Equals, "b")
	c.Assert(len(resp.BucketMirror.SyncMirrorRules[0].MirrorRequestSetting.HeaderSetting.RemoveHeaders), Equals, 2)
	c.Assert(*resp.BucketMirror.SyncMirrorRules[0].MirrorRequestSetting.HeaderSetting.RemoveHeaders[0].Key, Equals, "c")
	c.Assert(*resp.BucketMirror.SyncMirrorRules[0].MirrorRequestSetting.HeaderSetting.RemoveHeaders[1].Key, Equals, "d")
	c.Assert(*resp.BucketMirror.SyncMirrorRules[0].MirrorRequestSetting.HeaderSetting.PassAll, Equals, false)
	c.Assert(len(resp.BucketMirror.SyncMirrorRules[0].MirrorRequestSetting.HeaderSetting.PassHeaders), Equals, 1)
	c.Assert(*resp.BucketMirror.SyncMirrorRules[0].MirrorRequestSetting.HeaderSetting.PassHeaders[0].Key, Equals, "key")
	c.Assert(*resp.BucketMirror.SyncMirrorRules[0].SavingSetting.ACL, Equals, "private")
	c.Assert(*resp.BucketMirror.SyncMirrorRules[0].MirrorType, Equals, "V6")

	// 删除桶的镜像回源规则
	_, err = client.DeleteBucketMirror(&s3.DeleteBucketMirrorInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}

// TestBucketPolicy bucket policy
func (s *Ks3utilCommandSuite) TestBucketPolicy(c *C) {
	_, err := client.PutBucketPolicy(&s3.PutBucketPolicyInput{
		Bucket: aws.String(bucket),
		Policy: aws.String("{\"Statement\":[{\"Resource\":[\"krn:ksc:ks3:::" + bucket + "/中文22prefix\"],\"Action\":[\"ks3:AbortMultipartUpload\",\"ks3:DeleteObject\"],\"Principal\":{\"KSC\":[\"*\"]},\"Effect\":\"Allow\"}]}"), //项目ID
	})
	c.Assert(err, IsNil)

	_, err = client.GetBucketPolicy(&s3.GetBucketPolicyInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)

	_, err = client.DeleteBucketPolicy(&s3.DeleteBucketPolicyInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}

var bucketTimeout = time.Microsecond * 10

// TestPutBucketPolicyWithContext 通过 context 超时取消桶策略写入（WithContext 版）。
func (s *Ks3utilCommandSuite) TestPutBucketPolicyWithContext(c *C) {
	// 配置Policy规则
	policy := "{\"Statement\":[{\"Resource\":[\"krn:ksc:ks3:::" + bucket + "/中文22prefix\"],\"Action\":[\"ks3:AbortMultipartUpload\",\"ks3:DeleteObject\"],\"Principal\":{\"KSC\":[\"*\"]},\"Effect\":\"Allow\"}]}"
	// 正常写入Policy（不设置超时）
	_, err := client.PutBucketPolicyWithContext(context.Background(), &s3.PutBucketPolicyInput{
		Bucket: aws.String(bucket),
		Policy: aws.String(policy),
	})
	c.Assert(err, IsNil)
	// 读取并校验
	resp, err := client.GetBucketPolicyWithContext(context.Background(), &s3.GetBucketPolicyInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.Policy, Equals, policy)
	// 删除Policy，为取消测试准备干净环境
	_, err = client.DeleteBucketPolicyWithContext(context.Background(), &s3.DeleteBucketPolicyInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	// 设置极短超时触发context取消，期望写入失败
	ctx, cancelFunc := context.WithTimeout(context.Background(), bucketTimeout)
	defer cancelFunc()
	_, err = client.PutBucketPolicyWithContext(ctx, &s3.PutBucketPolicyInput{
		Bucket: aws.String(bucket),
		Policy: aws.String(policy),
	})
	c.Assert(err, NotNil)
	// 验证取消后Policy未被写入，期望读取失败
	resp, err = client.GetBucketPolicyWithContext(context.Background(), &s3.GetBucketPolicyInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, NotNil)
}

// TestBucketDecompressPolicy bucket decompress policy
func (s *Ks3utilCommandSuite) TestBucketDecompressPolicy(c *C) {
	_, err := client.PutBucketDecompressPolicy(&s3.PutBucketDecompressPolicyInput{
		Bucket: aws.String(bucket),
		BucketDecompressPolicy: &s3.BucketDecompressPolicy{
			Rules: []*s3.DecompressPolicyRule{
				{
					Id:                   aws.String("test"),
					Events:               aws.String("ObjectCreated:*"),
					Prefix:               aws.String("prefix"),
					Suffix:               []*string{aws.String(".zip")},
					Overwrite:            aws.Long(0),
					Acl:                  aws.String("public-read"),
					StorageClass:         aws.String("STANDARD"),
					ServerSideEncryption: aws.String("AES256"),
					Callback:             aws.String("http://callback.demo.com"),
					CallbackFormat:       aws.String("JSON"),
					PathPrefix:           aws.String("test/"),
					PathPrefixReplaced:   aws.Long(2),
					PolicyType:           aws.String("decompress"),
				},
			},
		},
	})
	c.Assert(err, IsNil)

	resp, err := client.GetBucketDecompressPolicy(&s3.GetBucketDecompressPolicyInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(len(resp.BucketDecompressPolicy.Rules), Equals, 1)
	c.Assert(*resp.BucketDecompressPolicy.Rules[0].Id, Equals, "test")
	c.Assert(*resp.BucketDecompressPolicy.Rules[0].Events, Equals, "ObjectCreated:*")
	c.Assert(*resp.BucketDecompressPolicy.Rules[0].Prefix, Equals, "prefix")
	c.Assert(*resp.BucketDecompressPolicy.Rules[0].Suffix[0], Equals, ".zip")
	c.Assert(*resp.BucketDecompressPolicy.Rules[0].Overwrite, Equals, int64(0))
	c.Assert(*resp.BucketDecompressPolicy.Rules[0].Callback, Equals, "http://callback.demo.com")
	c.Assert(*resp.BucketDecompressPolicy.Rules[0].CallbackFormat, Equals, "JSON")
	c.Assert(*resp.BucketDecompressPolicy.Rules[0].PathPrefix, Equals, "test/")
	c.Assert(*resp.BucketDecompressPolicy.Rules[0].PathPrefixReplaced, Equals, int64(2))
	c.Assert(*resp.BucketDecompressPolicy.Rules[0].Acl, Equals, "public-read")
	c.Assert(*resp.BucketDecompressPolicy.Rules[0].StorageClass, Equals, "STANDARD")
	c.Assert(*resp.BucketDecompressPolicy.Rules[0].ServerSideEncryption, Equals, "AES256")
	c.Assert(*resp.BucketDecompressPolicy.Rules[0].PolicyType, Equals, "decompress")

	_, err = client.DeleteBucketDecompressPolicy(&s3.DeleteBucketDecompressPolicyInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}

// TestBucketRetention bucket retention
func (s *Ks3utilCommandSuite) TestBucketRetention(c *C) {
	retentionBucket := commonNamePrefix + randLowStr(10)
	s.CreateBucket(retentionBucket, c)
	_, err := client.PutBucketRetention(&s3.PutBucketRetentionInput{
		Bucket: aws.String(retentionBucket),
		RetentionConfiguration: &s3.BucketRetentionConfiguration{
			EnableMultipleVersion: aws.Boolean(true),
			Rule: &s3.RetentionRule{
				Status: aws.String("Enabled"),
				Days:   aws.Long(30),
			},
		},
	})
	c.Assert(err, IsNil)

	resp, err := client.GetBucketRetention(&s3.GetBucketRetentionInput{
		Bucket: aws.String(retentionBucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.RetentionConfiguration.EnableMultipleVersion, Equals, true)
	c.Assert(*resp.RetentionConfiguration.Rule.Status, Equals, "Enabled")
	c.Assert(*resp.RetentionConfiguration.Rule.Days, Equals, int64(30))

	_, err = client.ListRetention(&s3.ListRetentionInput{
		Bucket: aws.String(retentionBucket),
	})
	c.Assert(err, IsNil)
	s.DeleteBucket(retentionBucket, c)
}

// TestBucketReplication bucket replication
func (s *Ks3utilCommandSuite) TestBucketReplication(c *C) {
	c.Skip("Skip TestBucketReplication")
	_, err := client.PutBucketReplication(&s3.PutBucketReplicationInput{
		Bucket: aws.String(bucket),
		ReplicationConfiguration: &s3.ReplicationConfiguration{
			Prefix:                      []*string{aws.String("test/")},
			DeleteMarkerStatus:          aws.String("Disabled"),
			TargetBucket:                aws.String(bucket),
			HistoricalObjectReplication: aws.String("Enabled"),
		},
	})
	c.Assert(err, IsNil)

	resp, err := client.GetBucketReplication(&s3.GetBucketReplicationInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(len(resp.ReplicationConfiguration.Prefix), Equals, 1)
	c.Assert(*resp.ReplicationConfiguration.Prefix[0], Equals, "test/")
	c.Assert(*resp.ReplicationConfiguration.DeleteMarkerStatus, Equals, "Disabled")
	c.Assert(*resp.ReplicationConfiguration.TargetBucket, Equals, bucket)
	c.Assert(*resp.ReplicationConfiguration.HistoricalObjectReplication, Equals, "Enabled")

	_, err = client.DeleteBucketReplication(&s3.DeleteBucketReplicationInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}

func (s *Ks3utilCommandSuite) TestBucketInventory(c *C) {
	c.Skip("Skip TestBucketInventory")
	id := randLowStr(8)
	_, err := client.PutBucketInventory(&s3.PutBucketInventoryInput{
		Bucket: aws.String(bucket),
		Id:     aws.String(id),
		InventoryConfiguration: &s3.InventoryConfiguration{
			Id:        aws.String(id),
			IsEnabled: aws.Boolean(true),
			Filter: &s3.InventoryFilter{
				Prefix: aws.String("abc/"),
			},
			Destination: &s3.Destination{
				KS3BucketDestination: &s3.KS3BucketDestination{
					Format: aws.String("CSV"),
					Bucket: aws.String(bucket),
					Prefix: aws.String("prefix/"),
				},
			},
			Schedule: &s3.Schedule{
				Frequency: aws.String("Once"),
			},
			OptionalFields: &s3.OptionalFields{
				Field: []*string{
					aws.String("Size"),
					aws.String("LastModifiedDate"),
					aws.String("ETag"),
					aws.String("StorageClass"),
					aws.String("IsMultipartUploaded"),
					aws.String("EncryptionStatus"),
				},
			},
		},
	})
	c.Assert(err, IsNil)

	resp, err := client.GetBucketInventory(&s3.GetBucketInventoryInput{
		Bucket: aws.String(bucket),
		Id:     aws.String(id),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.InventoryConfiguration.Id, Equals, id)
	c.Assert(*resp.InventoryConfiguration.IsEnabled, Equals, true)
	c.Assert(*resp.InventoryConfiguration.Filter.Prefix, Equals, "abc/")
	c.Assert(*resp.InventoryConfiguration.Destination.KS3BucketDestination.Format, Equals, "CSV")
	c.Assert(*resp.InventoryConfiguration.Destination.KS3BucketDestination.Bucket, Equals, bucket)
	c.Assert(*resp.InventoryConfiguration.Destination.KS3BucketDestination.Prefix, Equals, "prefix/")
	c.Assert(*resp.InventoryConfiguration.Schedule.Frequency, Equals, "Once")
	c.Assert(len(resp.InventoryConfiguration.OptionalFields.Field), Equals, 6)

	listResp, err := client.ListBucketInventory(&s3.ListBucketInventoryInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(len(listResp.InventoryConfigurationsResult.InventoryConfigurations), Equals, 1)

	_, err = client.DeleteBucketInventory(&s3.DeleteBucketInventoryInput{
		Bucket: aws.String(bucket),
		Id:     aws.String(id),
	})
	c.Assert(err, IsNil)
}

func (s *Ks3utilCommandSuite) TestCreateBucketDataRedundancy(c *C) {
	// 创建bucket，使用数据冗余类型LRS
	bucketName1 := commonNamePrefix + randLowStr(10)
	_, err := client.CreateBucket(&s3.CreateBucketInput{
		Bucket: aws.String(bucketName1),
		CreateBucketConfiguration: &s3.CreateBucketConfiguration{
			DataRedundancyType: aws.String(s3.DataRedundancyTypeLRS),
		},
	})
	c.Assert(err, IsNil)

	// 获取bucket信息
	resp, err := client.HeadBucket(&s3.HeadBucketInput{
		Bucket: aws.String(bucketName1),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.Metadata[s3.HTTPHeaderAmzDataRedundancyType], Equals, s3.DataRedundancyTypeLRS)
	c.Assert(*resp.Metadata[s3.HTTPHeaderAmzZRSSwitchEnable], Equals, "none")

	// 创建bucket，使用数据冗余类型ZRS
	bucketName2 := commonNamePrefix + randLowStr(10)
	_, err = client.CreateBucket(&s3.CreateBucketInput{
		Bucket: aws.String(bucketName2),
		CreateBucketConfiguration: &s3.CreateBucketConfiguration{
			DataRedundancyType: aws.String(s3.DataRedundancyTypeZRS),
		},
	})
	c.Assert(err, IsNil)

	// 获取bucket信息
	resp, err = client.HeadBucket(&s3.HeadBucketInput{
		Bucket: aws.String(bucketName2),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.Metadata[s3.HTTPHeaderAmzDataRedundancyType], Equals, s3.DataRedundancyTypeZRS)
	c.Assert(*resp.Metadata[s3.HTTPHeaderAmzZRSSwitchEnable], Equals, "none")

	// 获取bucket列表
	listResp, err := client.ListBuckets(&s3.ListBucketsInput{})
	c.Assert(err, IsNil)
	for _, bucketInfo := range listResp.Buckets {
		if *bucketInfo.Name == bucketName1 {
			c.Assert(*bucketInfo.DataRedundancyType, Equals, s3.DataRedundancyTypeLRS)
		}

		if *bucketInfo.Name == bucketName2 {
			c.Assert(*bucketInfo.DataRedundancyType, Equals, s3.DataRedundancyTypeZRS)
		}
	}

	// 删除bucket
	s.DeleteBucket(bucketName1, c)
	s.DeleteBucket(bucketName2, c)
}

func (s *Ks3utilCommandSuite) TestBucketDataRedundancySwitch(c *C) {
	// 创建bucket，使用数据冗余类型ZRS
	bucketName := commonNamePrefix + randLowStr(10)
	_, err := client.CreateBucket(&s3.CreateBucketInput{
		Bucket: aws.String(bucketName),
		CreateBucketConfiguration: &s3.CreateBucketConfiguration{
			DataRedundancyType: aws.String(s3.DataRedundancyTypeZRS),
		},
	})
	c.Assert(err, IsNil)

	// 获取bucket信息
	resp, err := client.HeadBucket(&s3.HeadBucketInput{
		Bucket: aws.String(bucketName),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.Metadata[s3.HTTPHeaderAmzDataRedundancyType], Equals, s3.DataRedundancyTypeZRS)
	c.Assert(*resp.Metadata[s3.HTTPHeaderAmzZRSSwitchEnable], Equals, "none")

	// 修改数据冗余类型为LRS
	_, err = client.PutBucketDataRedundancySwitch(&s3.PutBucketDataRedundancySwitchInput{
		Bucket:             aws.String(bucketName),
		DataRedundancyType: aws.String(s3.DataRedundancyTypeLRS),
	})
	c.Assert(err, IsNil)

	// 等待数据冗余类型切换完成
	time.Sleep(time.Second * 120)

	// 获取数据冗余类型
	switchResp, err := client.GetBucketDataRedundancySwitch(&s3.GetBucketDataRedundancySwitchInput{
		Bucket: aws.String(bucketName),
	})
	c.Assert(err, IsNil)
	c.Assert(*switchResp.DataRedundancySwitch.DataRedundancyType, Equals, s3.DataRedundancyTypeLRS)

	// 获取bucket信息
	resp, err = client.HeadBucket(&s3.HeadBucketInput{
		Bucket: aws.String(bucketName),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.Metadata[s3.HTTPHeaderAmzDataRedundancyType], Equals, s3.DataRedundancyTypeZRS)
	c.Assert(*resp.Metadata[s3.HTTPHeaderAmzZRSSwitchEnable], Equals, "false")

	// 修改数据冗余类型为ZRS
	_, err = client.PutBucketDataRedundancySwitch(&s3.PutBucketDataRedundancySwitchInput{
		Bucket:             aws.String(bucketName),
		DataRedundancyType: aws.String(s3.DataRedundancyTypeZRS),
	})
	c.Assert(err, IsNil)

	// 等待数据冗余类型切换完成
	time.Sleep(time.Second * 120)

	// 获取数据冗余类型
	switchResp, err = client.GetBucketDataRedundancySwitch(&s3.GetBucketDataRedundancySwitchInput{
		Bucket: aws.String(bucketName),
	})
	c.Assert(err, IsNil)
	c.Assert(*switchResp.DataRedundancySwitch.DataRedundancyType, Equals, s3.DataRedundancyTypeZRS)

	// 获取bucket信息
	resp, err = client.HeadBucket(&s3.HeadBucketInput{
		Bucket: aws.String(bucketName),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.Metadata[s3.HTTPHeaderAmzDataRedundancyType], Equals, s3.DataRedundancyTypeZRS)
	c.Assert(*resp.Metadata[s3.HTTPHeaderAmzZRSSwitchEnable], Equals, "true")

	// 删除bucket
	s.DeleteBucket(bucketName, c)
}

func (s *Ks3utilCommandSuite) TestBucketQos(c *C) {
	c.Skip("Skip TestBucketQos")
	// 设置桶流控配置
	_, err := client.PutBucketQos(&s3.PutBucketQosInput{
		Bucket: aws.String(bucket),
		BucketQosConfiguration: &s3.BucketQosConfiguration{
			Quotas: []*s3.BucketQosQuota{
				{
					StorageMedium:             aws.String(s3.StorageMediumNormal),
					ExtranetUploadBandwidth:   aws.Long(10),
					IntranetUploadBandwidth:   aws.Long(10),
					ExtranetDownloadBandwidth: aws.Long(10),
					IntranetDownloadBandwidth: aws.Long(10),
					IntranetTotalBandwidth:    aws.Long(10),
					ExtranetTotalBandwidth:    aws.Long(10),
				},
			},
		},
	})
	c.Assert(err, IsNil)

	// 获取桶流控配置
	resp, err := client.GetBucketQos(&s3.GetBucketQosInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(len(resp.BucketQosConfiguration.Quotas), Equals, 1)
	c.Assert(*resp.BucketQosConfiguration.Quotas[0].StorageMedium, Equals, s3.StorageMediumNormal)
	c.Assert(*resp.BucketQosConfiguration.Quotas[0].ExtranetUploadBandwidth, Equals, int64(10))
	c.Assert(*resp.BucketQosConfiguration.Quotas[0].IntranetUploadBandwidth, Equals, int64(10))
	c.Assert(*resp.BucketQosConfiguration.Quotas[0].ExtranetDownloadBandwidth, Equals, int64(10))
	c.Assert(*resp.BucketQosConfiguration.Quotas[0].IntranetDownloadBandwidth, Equals, int64(10))
	c.Assert(*resp.BucketQosConfiguration.Quotas[0].IntranetTotalBandwidth, Equals, int64(10))
	c.Assert(*resp.BucketQosConfiguration.Quotas[0].ExtranetTotalBandwidth, Equals, int64(10))

	// 列举所有桶流控配置，逐字段校验当前桶
	listResp, err := client.ListBucketQos(&s3.ListBucketQosInput{
		MaxResults: aws.Long(100),
	})
	c.Assert(err, IsNil)
	c.Assert(listResp.TotalBandwidthSummary, NotNil)
	c.Assert(listResp.TotalBandwidthSummary.AccountBandwidthLimit, NotNil)
	c.Assert(listResp.TotalBandwidthSummary.OccupyBandwidth, NotNil)
	c.Assert(listResp.IsTruncated, NotNil)
	c.Assert(*listResp.IsTruncated, Equals, false)
	c.Assert(listResp.NextToken, IsNil)
	var listed *s3.BucketQosConfiguration
	for _, cfg := range listResp.BucketQosConfigurations {
		if *cfg.BucketName == bucket {
			listed = cfg
			break
		}
	}
	c.Assert(listed, NotNil)
	c.Assert(len(listed.Quotas), Equals, 1)
	c.Assert(*listed.Quotas[0].StorageMedium, Equals, s3.StorageMediumNormal)
	c.Assert(*listed.Quotas[0].ExtranetUploadBandwidth, Equals, int64(10))
	c.Assert(*listed.Quotas[0].IntranetUploadBandwidth, Equals, int64(10))
	c.Assert(*listed.Quotas[0].ExtranetDownloadBandwidth, Equals, int64(10))
	c.Assert(*listed.Quotas[0].IntranetDownloadBandwidth, Equals, int64(10))
	c.Assert(*listed.Quotas[0].IntranetTotalBandwidth, Equals, int64(10))
	c.Assert(*listed.Quotas[0].ExtranetTotalBandwidth, Equals, int64(10))

	// 删除桶流控配置
	_, err = client.DeleteBucketQos(&s3.DeleteBucketQosInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}

func (s *Ks3utilCommandSuite) TestRequesterQos(c *C) {
	c.Skip("Skip TestRequesterQos")
	// 设置请求者流控配置
	_, err := client.PutRequesterQos(&s3.PutRequesterQosInput{
		Bucket: aws.String(bucket),
		RequesterQosConfiguration: &s3.RequesterQosConfiguration{
			Rules: []*s3.RequesterQosRule{
				{
					UserType: aws.String("User"),
					Krn:      aws.String("12345678/user1"),
					Quotas: []*s3.BucketQosQuota{
						{
							StorageMedium:                   aws.String(s3.StorageMediumNormal),
							ExtranetUploadBandwidth:         aws.Long(1),
							IntranetUploadBandwidth:         aws.Long(1),
							ExtranetDownloadBandwidth:       aws.Long(1),
							IntranetDownloadBandwidth:       aws.Long(1),
							OccupyExtranetUploadBandwidth:   aws.Long(1),
							OccupyIntranetUploadBandwidth:   aws.Long(1),
							OccupyExtranetDownloadBandwidth: aws.Long(1),
							OccupyIntranetDownloadBandwidth: aws.Long(1),
						},
					},
				},
				{
					UserType: aws.String("Role"),
					Krn:      aws.String("12345678/role1"),
					Quotas: []*s3.BucketQosQuota{
						{
							StorageMedium:                   aws.String(s3.StorageMediumNormal),
							ExtranetUploadBandwidth:         aws.Long(1),
							IntranetUploadBandwidth:         aws.Long(1),
							ExtranetDownloadBandwidth:       aws.Long(1),
							IntranetDownloadBandwidth:       aws.Long(1),
							OccupyExtranetUploadBandwidth:   aws.Long(1),
							OccupyIntranetUploadBandwidth:   aws.Long(1),
							OccupyExtranetDownloadBandwidth: aws.Long(1),
							OccupyIntranetDownloadBandwidth: aws.Long(1),
						},
					},
				},
			},
		},
	})
	c.Assert(err, IsNil)

	// 获取请求者流控配置（summary=true 返回预留带宽汇总）
	resp, err := client.GetRequesterQos(&s3.GetRequesterQosInput{
		Bucket:  aws.String(bucket),
		Summary: aws.Boolean(true),
	})
	c.Assert(err, IsNil)
	c.Assert(len(resp.RequesterQosConfiguration.Rules), Equals, 2)
	c.Assert(*resp.RequesterQosConfiguration.Rules[0].UserType, Equals, "User")
	c.Assert(*resp.RequesterQosConfiguration.Rules[0].Krn, Equals, "12345678/user1")
	c.Assert(len(resp.RequesterQosConfiguration.Rules[0].Quotas), Equals, 1)
	c.Assert(*resp.RequesterQosConfiguration.Rules[0].Quotas[0].StorageMedium, Equals, s3.StorageMediumNormal)
	c.Assert(*resp.RequesterQosConfiguration.Rules[0].Quotas[0].ExtranetUploadBandwidth, Equals, int64(1))
	c.Assert(*resp.RequesterQosConfiguration.Rules[0].Quotas[0].IntranetUploadBandwidth, Equals, int64(1))
	c.Assert(*resp.RequesterQosConfiguration.Rules[0].Quotas[0].ExtranetDownloadBandwidth, Equals, int64(1))
	c.Assert(*resp.RequesterQosConfiguration.Rules[0].Quotas[0].IntranetDownloadBandwidth, Equals, int64(1))
	c.Assert(*resp.RequesterQosConfiguration.Rules[0].Quotas[0].OccupyExtranetUploadBandwidth, Equals, int64(1))
	c.Assert(*resp.RequesterQosConfiguration.Rules[0].Quotas[0].OccupyIntranetUploadBandwidth, Equals, int64(1))
	c.Assert(*resp.RequesterQosConfiguration.Rules[0].Quotas[0].OccupyExtranetDownloadBandwidth, Equals, int64(1))
	c.Assert(*resp.RequesterQosConfiguration.Rules[0].Quotas[0].OccupyIntranetDownloadBandwidth, Equals, int64(1))
	c.Assert(*resp.RequesterQosConfiguration.Rules[1].UserType, Equals, "Role")
	c.Assert(*resp.RequesterQosConfiguration.Rules[1].Krn, Equals, "12345678/role1")
	c.Assert(len(resp.RequesterQosConfiguration.Rules[1].Quotas), Equals, 1)
	c.Assert(*resp.RequesterQosConfiguration.Rules[1].Quotas[0].StorageMedium, Equals, s3.StorageMediumNormal)
	c.Assert(*resp.RequesterQosConfiguration.Rules[1].Quotas[0].ExtranetUploadBandwidth, Equals, int64(1))
	c.Assert(*resp.RequesterQosConfiguration.Rules[1].Quotas[0].IntranetUploadBandwidth, Equals, int64(1))
	c.Assert(*resp.RequesterQosConfiguration.Rules[1].Quotas[0].ExtranetDownloadBandwidth, Equals, int64(1))
	c.Assert(*resp.RequesterQosConfiguration.Rules[1].Quotas[0].IntranetDownloadBandwidth, Equals, int64(1))
	c.Assert(*resp.RequesterQosConfiguration.Rules[1].Quotas[0].OccupyExtranetUploadBandwidth, Equals, int64(1))
	c.Assert(*resp.RequesterQosConfiguration.Rules[1].Quotas[0].OccupyIntranetUploadBandwidth, Equals, int64(1))
	c.Assert(*resp.RequesterQosConfiguration.Rules[1].Quotas[0].OccupyExtranetDownloadBandwidth, Equals, int64(1))
	c.Assert(*resp.RequesterQosConfiguration.Rules[1].Quotas[0].OccupyIntranetDownloadBandwidth, Equals, int64(1))

	// 校验预留带宽汇总：两条规则的预留带宽之和
	summary := resp.RequesterQosConfiguration.TotalBandwidthSummary
	c.Assert(summary, NotNil)
	c.Assert(summary.RequesterOccupyBandwidth, NotNil)
	c.Assert(*summary.RequesterOccupyBandwidth.OccupyIntranetDownloadBandwidth, Equals, int64(2))
	c.Assert(*summary.RequesterOccupyBandwidth.OccupyIntranetUploadBandwidth, Equals, int64(2))
	c.Assert(*summary.RequesterOccupyBandwidth.OccupyExtranetDownloadBandwidth, Equals, int64(2))
	c.Assert(*summary.RequesterOccupyBandwidth.OccupyExtranetUploadBandwidth, Equals, int64(2))

	// 删除请求者流控配置
	_, err = client.DeleteRequesterQos(&s3.DeleteRequesterQosInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}

func (s *Ks3utilCommandSuite) TestBucketTagging(c *C) {
	// 设置桶标签
	_, err := client.PutBucketTagging(&s3.PutBucketTaggingInput{
		Bucket: aws.String(bucket),
		Tagging: &s3.Tagging{
			TagSet: []*s3.Tag{
				{
					Key:   aws.String("key1"),
					Value: aws.String("value1"),
				},
				{
					Key:   aws.String("key2"),
					Value: aws.String("value2"),
				},
			},
		},
	})
	c.Assert(err, IsNil)

	// 获取桶标签
	resp, err := client.GetBucketTagging(&s3.GetBucketTaggingInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(len(resp.Tagging.TagSet), Equals, 2)
	c.Assert(*resp.Tagging.TagSet[0].Key, Equals, "key1")
	c.Assert(*resp.Tagging.TagSet[0].Value, Equals, "value1")
	c.Assert(*resp.Tagging.TagSet[1].Key, Equals, "key2")
	c.Assert(*resp.Tagging.TagSet[1].Value, Equals, "value2")

	// 删除桶标签
	_, err = client.DeleteBucketTagging(&s3.DeleteBucketTaggingInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}

func (s *Ks3utilCommandSuite) TestBucketEncryption(c *C) {
	// 设置桶加密配置
	_, err := client.PutBucketEncryption(&s3.PutBucketEncryptionInput{
		Bucket: aws.String(bucket),
		ServerSideEncryptionConfiguration: &s3.ServerSideEncryptionConfiguration{
			Rule: &s3.BucketEncryptionRule{
				ApplyServerSideEncryptionByDefault: &s3.ApplyServerSideEncryptionByDefault{
					SSEAlgorithm: aws.String(s3.AlgorithmAES256),
				},
			},
		},
	})
	c.Assert(err, IsNil)

	// 获取桶加密配置
	resp, err := client.GetBucketEncryption(&s3.GetBucketEncryptionInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.ServerSideEncryptionConfiguration.Rule.ApplyServerSideEncryptionByDefault.SSEAlgorithm, Equals, s3.AlgorithmAES256)

	// 删除桶加密配置
	_, err = client.DeleteBucketEncryption(&s3.DeleteBucketEncryptionInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}

func (s *Ks3utilCommandSuite) TestBucketTransferAcceleration(c *C) {
	// 设置桶传输加速配置
	_, err := client.PutBucketTransferAcceleration(&s3.PutBucketTransferAccelerationInput{
		Bucket: aws.String(bucket),
		TransferAccelerationConfiguration: &s3.TransferAccelerationConfiguration{
			Enabled: aws.Boolean(true),
		},
	})
	c.Assert(err, IsNil)

	// 获取桶传输加速配置
	resp, err := client.GetBucketTransferAcceleration(&s3.GetBucketTransferAccelerationInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.TransferAccelerationConfiguration.Enabled, Equals, true)
}

func (s *Ks3utilCommandSuite) TestBucketVpcAccessBlock(c *C) {
	c.Skip("Skip TestBucketVpcAccessBlock")
	// 设置阻止VPC访问配置
	_, err := client.PutVpcAccessBlock(&s3.PutVpcAccessBlockInput{
		VpcAccessBlockConfiguration: &s3.VpcAccessBlockConfiguration{
			Rules: []*s3.VpcAccessBlockRule{
				{
					RuleID: aws.String("rule-1"),
					Region: aws.String("cn-beijing-6"),
					VPC: &s3.VPC{
						IDs: []string{"vpc-1", "vpc-2"},
					},
					BucketAllowAccess: &s3.BucketAllowAccess{
						Names: []string{"bucket1", "bucket2"},
					},
					Status: aws.String(s3.StatusEnabled),
				},
			},
		},
	})
	c.Assert(err, IsNil)

	// 获取阻止VPC访问配置
	resp, err := client.GetVpcAccessBlock(&s3.GetVpcAccessBlockInput{})
	c.Assert(err, IsNil)
	c.Assert(len(resp.VpcAccessBlockConfiguration.Rules), Equals, 1)
	c.Assert(*resp.VpcAccessBlockConfiguration.Rules[0].RuleID, Equals, "rule-1")
	c.Assert(*resp.VpcAccessBlockConfiguration.Rules[0].Region, Equals, "cn-beijing-6")
	c.Assert(len(resp.VpcAccessBlockConfiguration.Rules[0].VPC.IDs), Equals, 2)
	c.Assert(resp.VpcAccessBlockConfiguration.Rules[0].VPC.IDs[0], Equals, "vpc-1")
	c.Assert(resp.VpcAccessBlockConfiguration.Rules[0].VPC.IDs[1], Equals, "vpc-2")
	c.Assert(len(resp.VpcAccessBlockConfiguration.Rules[0].BucketAllowAccess.Names), Equals, 2)
	c.Assert(resp.VpcAccessBlockConfiguration.Rules[0].BucketAllowAccess.Names[0], Equals, "bucket1")
	c.Assert(resp.VpcAccessBlockConfiguration.Rules[0].BucketAllowAccess.Names[1], Equals, "bucket2")
	c.Assert(*resp.VpcAccessBlockConfiguration.Rules[0].Status, Equals, s3.StatusEnabled)

	// 删除阻止VPC访问配置
	_, err = client.DeleteVpcAccessBlock(&s3.DeleteVpcAccessBlockInput{})
	c.Assert(err, IsNil)
}

func (s *Ks3utilCommandSuite) TestBucketQuota(c *C) {
	c.Skip("Skip TestBucketQuota")
	// 设置桶配额
	_, err := client.PutBucketQuota(&s3.PutBucketQuotaInput{
		Bucket: aws.String(bucket),
		BucketQuota: &s3.BucketQuota{
			StorageQuota: aws.Long(10240000),
			// 设置日流量配额
			Day: &s3.TransferQuota{
				IntranetFlowUp:   aws.Long(10240000),
				IntranetFlowDown: aws.Long(10240000),
				ExtranetFlowUp:   aws.Long(10240000),
				ExtranetFlowDown: aws.Long(10240000),
				CDNFlowUp:        aws.Long(10240000),
				CDNFlowDown:      aws.Long(10240000),
				Put:              aws.Long(10240000),
				Get:              aws.Long(10240000),
				List:             aws.Long(10240000),
			},
			// 设置月流量配额
			Month: &s3.TransferQuota{
				IntranetFlowUp:   aws.Long(10240000),
				IntranetFlowDown: aws.Long(10240000),
				ExtranetFlowUp:   aws.Long(10240000),
				ExtranetFlowDown: aws.Long(10240000),
				CDNFlowUp:        aws.Long(10240000),
				CDNFlowDown:      aws.Long(10240000),
				Put:              aws.Long(10240000),
				Get:              aws.Long(10240000),
				List:             aws.Long(10240000),
			},
		},
	})
	c.Assert(err, IsNil)

	// 等待桶配额生效
	time.Sleep(time.Second * 120)

	// 获取桶配额
	resp, err := client.GetBucketQuota(&s3.GetBucketQuotaInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.BucketQuota.StorageQuota, Equals, int64(10240000))

	// 验证日流量配额
	c.Assert(*resp.BucketQuota.Day.IntranetFlowUp, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Day.IntranetFlowDown, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Day.ExtranetFlowUp, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Day.ExtranetFlowDown, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Day.CDNFlowUp, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Day.CDNFlowDown, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Day.Put, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Day.Get, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Day.List, Equals, int64(10240000))

	// 验证月流量配额
	c.Assert(*resp.BucketQuota.Month.IntranetFlowUp, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Month.IntranetFlowDown, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Month.ExtranetFlowUp, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Month.ExtranetFlowDown, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Month.CDNFlowUp, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Month.CDNFlowDown, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Month.Put, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Month.Get, Equals, int64(10240000))
	c.Assert(*resp.BucketQuota.Month.List, Equals, int64(10240000))

	// 删除桶配额
	_, err = client.DeleteBucketQuota(&s3.DeleteBucketQuotaInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}

func (s *Ks3utilCommandSuite) TestBucketNotification(c *C) {
	c.Skip("Skip TestBucketNotification")
	// 设置桶事件通知规则
	_, err := client.PutBucketNotification(&s3.PutBucketNotificationInput{
		Bucket: aws.String(bucket),
		BucketNotification: &s3.BucketNotification{
			Notifications: []*s3.Notification{
				{
					RuleId: aws.String("test_rule1"),
					Method: aws.String("POST"),
					Events: []string{"ks3:ObjectCreated:PutObject", "ks3:ObjectCreated:PostObject"},
					Resources: []*s3.NotificationResource{
						{
							Prefix: aws.String("prefix1"),
							Suffix: aws.String("suffix1"),
						},
						{
							Prefix: aws.String("prefix2"),
							Suffix: aws.String("suffix2"),
						},
					},
					Destinations: []*s3.NotificationDestination{
						{
							DestType:    aws.String("Endpoint"),
							CallbackUrl: aws.String("http://11.11.11.11:8080"),
						},
					},
					Report: &s3.NotificationReport{
						ReportType: aws.String("failed"),
						Enabled:    aws.Boolean(true),
						Bucket:     aws.String("bucketname"),
						Prefix:     aws.String("prefixname"),
					},
				},
			},
		},
	})
	c.Assert(err, IsNil)

	// 获取桶事件通知规则
	resp, err := client.GetBucketNotification(&s3.GetBucketNotificationInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(len(resp.BucketNotification.Notifications), Equals, 1)
	c.Assert(*resp.BucketNotification.Notifications[0].RuleId, Equals, "test_rule1")
	c.Assert(*resp.BucketNotification.Notifications[0].Method, Equals, "POST")
	c.Assert(len(resp.BucketNotification.Notifications[0].Events), Equals, 2)
	c.Assert(resp.BucketNotification.Notifications[0].Events[0], Equals, "ks3:ObjectCreated:PostObject")
	c.Assert(resp.BucketNotification.Notifications[0].Events[1], Equals, "ks3:ObjectCreated:PutObject")
	c.Assert(len(resp.BucketNotification.Notifications[0].Resources), Equals, 2)
	c.Assert(*resp.BucketNotification.Notifications[0].Resources[0].Prefix, Equals, "prefix1")
	c.Assert(*resp.BucketNotification.Notifications[0].Resources[0].Suffix, Equals, "suffix1")
	c.Assert(*resp.BucketNotification.Notifications[0].Resources[1].Prefix, Equals, "prefix2")
	c.Assert(*resp.BucketNotification.Notifications[0].Resources[1].Suffix, Equals, "suffix2")
	c.Assert(len(resp.BucketNotification.Notifications[0].Destinations), Equals, 1)
	c.Assert(*resp.BucketNotification.Notifications[0].Destinations[0].DestType, Equals, "Endpoint")
	c.Assert(*resp.BucketNotification.Notifications[0].Destinations[0].CallbackUrl, Equals, "http://11.11.11.11:8080")
	c.Assert(*resp.BucketNotification.Notifications[0].Report.ReportType, Equals, "failed")
	c.Assert(*resp.BucketNotification.Notifications[0].Report.Enabled, Equals, true)
	c.Assert(*resp.BucketNotification.Notifications[0].Report.Bucket, Equals, "bucketname")
	c.Assert(*resp.BucketNotification.Notifications[0].Report.Prefix, Equals, "prefixname")

	// 删除桶事件通知规则
	_, err = client.DeleteBucketNotification(&s3.DeleteBucketNotificationInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}

func (s *Ks3utilCommandSuite) TestPublicNetworkBlock(c *C) {
	c.Skip("Skip TestPublicNetworkBlock")
	// 设置公网访问控制配置
	_, err := client.PutPublicNetworkBlock(&s3.PutPublicNetworkBlockInput{
		PublicNetworkBlockConfiguration: &s3.PublicNetworkBlockConfiguration{
			BlockType: aws.String(s3.PublicNetworkBlockTypeAll),
		},
	})
	c.Assert(err, IsNil)

	// 获取公网访问控制配置
	resp, err := client.GetPublicNetworkBlock(&s3.GetPublicNetworkBlockInput{})
	c.Assert(err, IsNil)
	c.Assert(*resp.PublicNetworkBlockConfiguration.BlockType, Equals, s3.PublicNetworkBlockTypeAll)

	// 删除公网访问控制配置
	_, err = client.DeletePublicNetworkBlock(&s3.DeletePublicNetworkBlockInput{})
	c.Assert(err, IsNil)
}

func (s *Ks3utilCommandSuite) TestBucketPublicNetworkBlock(c *C) {
	c.Skip("Skip TestBucketPublicNetworkBlock")
	// 设置存储空间公网访问控制配置
	_, err := client.PutBucketPublicNetworkBlock(&s3.PutBucketPublicNetworkBlockInput{
		Bucket: aws.String(bucket),
		PublicNetworkBlockConfiguration: &s3.PublicNetworkBlockConfiguration{
			BlockType: aws.String(s3.PublicNetworkBlockTypeAll),
		},
	})
	c.Assert(err, IsNil)

	// 获取存储空间公网访问控制配置
	resp, err := client.GetBucketPublicNetworkBlock(&s3.GetBucketPublicNetworkBlockInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.PublicNetworkBlockConfiguration.BlockType, Equals, s3.PublicNetworkBlockTypeAll)

	// 删除存储空间公网访问控制配置
	_, err = client.DeleteBucketPublicNetworkBlock(&s3.DeleteBucketPublicNetworkBlockInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}

// TestBucketWorm 合规保留策略
func (s *Ks3utilCommandSuite) TestBucketWorm(c *C) {
	c.Skip("Skip TestBucketWorm")
	// 新建合规保留策略
	_, err := client.InitiateBucketWorm(&s3.InitiateBucketWormInput{
		Bucket: aws.String(bucket),
		InitiateWormConfiguration: &s3.InitiateWormConfiguration{
			RetentionPeriodInDays: aws.Long(1),
		},
	})
	c.Assert(err, IsNil)

	// 获取合规保留策略信息
	getResp, err := client.GetBucketWorm(&s3.GetBucketWormInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*getResp.WormConfiguration.State, Equals, "InProgress")
	c.Assert(*getResp.WormConfiguration.RetentionPeriodInDays, Equals, int64(1))

	// 删除未锁定的合规保留策略
	_, err = client.AbortBucketWorm(&s3.AbortBucketWormInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)

	// 新建合规保留策略
	_, err = client.InitiateBucketWorm(&s3.InitiateBucketWormInput{
		Bucket: aws.String(bucket),
		InitiateWormConfiguration: &s3.InitiateWormConfiguration{
			RetentionPeriodInDays: aws.Long(1),
		},
	})
	c.Assert(err, IsNil)

	// 获取合规保留策略信息
	getResp, err = client.GetBucketWorm(&s3.GetBucketWormInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*getResp.WormConfiguration.State, Equals, "InProgress")
	c.Assert(*getResp.WormConfiguration.RetentionPeriodInDays, Equals, int64(1))

	wormId := getResp.WormConfiguration.WormId

	// 锁定合规保留策略
	_, err = client.CompleteBucketWorm(&s3.CompleteBucketWormInput{
		Bucket: aws.String(bucket),
		WormId: wormId,
	})
	c.Assert(err, IsNil)

	// 获取合规保留策略信息
	getResp, err = client.GetBucketWorm(&s3.GetBucketWormInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*getResp.WormConfiguration.State, Equals, "Locked")
	c.Assert(*getResp.WormConfiguration.RetentionPeriodInDays, Equals, int64(1))

	// 延长已锁定的合规保留策略
	_, err = client.ExtendBucketWorm(&s3.ExtendBucketWormInput{
		Bucket: aws.String(bucket),
		WormId: wormId,
		ExtendWormConfiguration: &s3.ExtendWormConfiguration{
			RetentionPeriodInDays: aws.Long(2),
		},
	})
	c.Assert(err, IsNil)

	// 获取合规保留策略信息
	getResp, err = client.GetBucketWorm(&s3.GetBucketWormInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*getResp.WormConfiguration.RetentionPeriodInDays, Equals, int64(2))
}

// TestBucketDataAccelerator 加速器配置
func (s *Ks3utilCommandSuite) TestBucketDataAccelerator(c *C) {
	c.Skip("Skip TestBucketDataAccelerator")
	// 创建加速器配置
	_, err := client.PutBucketDataAccelerator(&s3.PutBucketDataAcceleratorInput{
		Bucket: aws.String(bucket),
		DataAcceleratorConfiguration: &s3.DataAcceleratorConfiguration{
			AvailableZone: aws.String("cn-beijing-e"),
			Quota:         aws.Long(100),
			AcceleratePaths: &s3.AcceleratePaths{
				Path: []*s3.Path{
					{
						Prefix:     aws.String("prefix1/"),
						SyncWarmup: aws.Boolean(true),
					},
					{
						Prefix:     aws.String("prefix2/"),
						SyncWarmup: aws.Boolean(false),
					},
				},
			},
		},
	})
	c.Assert(err, IsNil)

	// 获取加速器配置
	getResp, err := client.GetBucketDataAccelerator(&s3.GetBucketDataAcceleratorInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(getResp.DataAcceleratorConfiguration, NotNil)
	c.Assert(*getResp.DataAcceleratorConfiguration.AvailableZone, Equals, "cn-beijing-e")
	c.Assert(*getResp.DataAcceleratorConfiguration.Quota, Equals, int64(100))
	c.Assert(getResp.DataAcceleratorConfiguration.AcceleratePaths, NotNil)
	c.Assert(len(getResp.DataAcceleratorConfiguration.AcceleratePaths.Path), Equals, 2)
	c.Assert(*getResp.DataAcceleratorConfiguration.AcceleratePaths.Path[0].Prefix, Equals, "prefix1/")
	c.Assert(*getResp.DataAcceleratorConfiguration.AcceleratePaths.Path[0].SyncWarmup, Equals, true)
	c.Assert(*getResp.DataAcceleratorConfiguration.AcceleratePaths.Path[1].Prefix, Equals, "prefix2/")
	c.Assert(*getResp.DataAcceleratorConfiguration.AcceleratePaths.Path[1].SyncWarmup, Equals, false)

	// 删除加速器配置
	_, err = client.DeleteBucketDataAccelerator(&s3.DeleteBucketDataAcceleratorInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}

// TestBucketArchiveDirectRead 桶归档直读配置
func (s *Ks3utilCommandSuite) TestBucketArchiveDirectRead(c *C) {
	c.Skip("Skip TestBucketArchiveDirectRead")
	// 开启归档直读
	_, err := client.PutBucketArchiveDirectRead(&s3.PutBucketArchiveDirectReadInput{
		Bucket: aws.String(bucket),
		ArchiveDirectReadConfiguration: &s3.ArchiveDirectReadConfiguration{
			Enabled: aws.Boolean(true),
		},
	})
	c.Assert(err, IsNil)

	// 获取归档直读配置
	resp, err := client.GetBucketArchiveDirectRead(&s3.GetBucketArchiveDirectReadInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.ArchiveDirectReadConfiguration.Enabled, Equals, true)

	// 关闭归档直读
	_, err = client.PutBucketArchiveDirectRead(&s3.PutBucketArchiveDirectReadInput{
		Bucket: aws.String(bucket),
		ArchiveDirectReadConfiguration: &s3.ArchiveDirectReadConfiguration{
			Enabled: aws.Boolean(false),
		},
	})
	c.Assert(err, IsNil)

	// 获取归档直读配置
	resp, err = client.GetBucketArchiveDirectRead(&s3.GetBucketArchiveDirectReadInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.ArchiveDirectReadConfiguration.Enabled, Equals, false)
}

func (s *Ks3utilCommandSuite) TestBucketHttp2(c *C) {
	c.Skip("Skip TestBucketHttp2")
	// 开启HTTP/2
	_, err := client.PutBucketHttp2(&s3.PutBucketHttp2Input{
		Bucket: aws.String(bucket),
		Http2Configuration: &s3.Http2Configuration{
			Status: aws.String(s3.StatusEnabled),
		},
	})
	c.Assert(err, IsNil)

	// 获取HTTP/2配置
	resp, err := client.GetBucketHttp2(&s3.GetBucketHttp2Input{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.Http2Configuration.Status, Equals, s3.StatusEnabled)

	// 关闭HTTP/2
	_, err = client.PutBucketHttp2(&s3.PutBucketHttp2Input{
		Bucket: aws.String(bucket),
		Http2Configuration: &s3.Http2Configuration{
			Status: aws.String(s3.StatusDisabled),
		},
	})
	c.Assert(err, IsNil)

	// 获取HTTP/2配置
	resp, err = client.GetBucketHttp2(&s3.GetBucketHttp2Input{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.Http2Configuration.Status, Equals, s3.StatusDisabled)
}

func (s *Ks3utilCommandSuite) TestBucketWebsite(c *C) {
	// 设置桶静态网站托管配置
	_, err := client.PutBucketWebsite(&s3.PutBucketWebsiteInput{
		Bucket: aws.String(bucket),
		WebsiteConfiguration: &s3.WebsiteConfiguration{
			IndexDocument: &s3.IndexDocument{
				Suffix:        aws.String("index.html"),
				SupportSubDir: aws.Boolean(true),
			},
			ErrorDocument: &s3.ErrorDocument{
				Key:        aws.String("error.html"),
				HttpStatus: aws.Long(404),
			},
			RoutingRules: []*s3.RoutingRule{
				{
					Condition: &s3.Condition{
						KeyPrefixEquals:             aws.String("docs/"),
						HttpErrorCodeReturnedEquals: aws.Long(404),
					},
					Redirect: &s3.Redirect{
						Protocol:             aws.String("https"),
						HostName:             aws.String("www.example.com"),
						HttpRedirectCode:     aws.Long(302),
						ReplaceKeyPrefixWith: aws.String("documents/"),
						PassQueryString:      aws.Boolean(true),
					},
				},
			},
		},
	})
	c.Assert(err, IsNil)

	// 获取桶静态网站托管配置
	resp, err := client.GetBucketWebsite(&s3.GetBucketWebsiteInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
	c.Assert(*resp.WebsiteConfiguration.IndexDocument.Suffix, Equals, "index.html")
	c.Assert(*resp.WebsiteConfiguration.IndexDocument.SupportSubDir, Equals, true)
	c.Assert(*resp.WebsiteConfiguration.ErrorDocument.Key, Equals, "error.html")
	c.Assert(*resp.WebsiteConfiguration.ErrorDocument.HttpStatus, Equals, int64(404))
	c.Assert(len(resp.WebsiteConfiguration.RoutingRules), Equals, 1)
	c.Assert(*resp.WebsiteConfiguration.RoutingRules[0].Condition.KeyPrefixEquals, Equals, "docs/")
	c.Assert(*resp.WebsiteConfiguration.RoutingRules[0].Redirect.HostName, Equals, "www.example.com")
	c.Assert(*resp.WebsiteConfiguration.RoutingRules[0].Redirect.PassQueryString, Equals, true)

	// 删除桶静态网站托管配置
	_, err = client.DeleteBucketWebsite(&s3.DeleteBucketWebsiteInput{
		Bucket: aws.String(bucket),
	})
	c.Assert(err, IsNil)
}
