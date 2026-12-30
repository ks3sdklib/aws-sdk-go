package s3

import (
	"context"
	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/aws/awserr"
)

type DeleteObjectsInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`

	// 待删除对象的列表。
	Delete *Delete `locationName:"Delete" type:"structure" required:"true"`

	// 是否在响应中返回每个对象的删除结果。
	IsReTurnResults *bool `type:"boolean"  required:"true"`

	ContentType *string `location:"header" locationName:"Content-Type" type:"string"`

	// 扩展请求头，用于设置其它字段未覆盖的请求头。
	ExtendHeaders map[string]*string `location:"extendHeaders" type:"map"`

	// 扩展查询参数，用于设置其它字段未覆盖的查询参数。
	ExtendQueryParams map[string]*string `location:"extendQueryParams" type:"map"`

	metadataDeleteObjectsInput `json:"-" xml:"-"`
}

type metadataDeleteObjectsInput struct {
	SDKShapeTraits bool `type:"structure" payload:"Delete"`
}

type Delete struct {
	// 待删除的对象列表。
	Objects []*ObjectIdentifier `locationName:"Object" type:"list" flattened:"true" required:"true"`

	// 是否启用静默模式，添加该元素时必须设为 true。
	Quiet *bool `type:"boolean"`

	metadataDelete `json:"-" xml:"-"`
}

type metadataDelete struct {
	SDKShapeTraits bool `type:"structure"`
}

type ObjectIdentifier struct {
	// 要删除的对象 Key。
	Key *string `type:"string" required:"true"`

	metadataObjectIdentifier `json:"-" xml:"-"`
}

type metadataObjectIdentifier struct {
	SDKShapeTraits bool `type:"structure"`
}

type DeleteObjectsOutput struct {
	Deleted []*DeletedObject `type:"list" flattened:"true"`

	Errors []*Error `locationName:"Error" type:"list" flattened:"true"`

	ErrorsCount *int64 `locationName:"ErrorsCount" type:"integer"`

	Metadata map[string]*string `location:"headers"  type:"map"`

	StatusCode *int64 `location:"statusCode" type:"integer"`

	metadataDeleteObjectsOutput `json:"-" xml:"-"`
}

type metadataDeleteObjectsOutput struct {
	SDKShapeTraits bool `type:"structure"`
}

type DeletedObject struct {
	// 对象 Key。
	Key *string `type:"string"`

	metadataDeletedObject `json:"-" xml:"-"`
}

type metadataDeletedObject struct {
	SDKShapeTraits bool `type:"structure"`
}

type Error struct {
	Code *string `type:"string"`

	// 对象 Key。
	Key *string `type:"string"`

	Message *string `type:"string"`

	metadataError `json:"-" xml:"-"`
}

type metadataError struct {
	SDKShapeTraits bool `type:"structure"`
}

func (c *S3) DeleteObjectsRequest(input *DeleteObjectsInput) (req *aws.Request, output *DeleteObjectsOutput) {
	op := &aws.Operation{
		Name:       "DeleteObjects",
		HTTPMethod: "POST",
		HTTPPath:   "/{Bucket}?delete",
	}

	if input == nil {
		input = &DeleteObjectsInput{}
	}

	req = c.newRequest(op, input, output)
	output = &DeleteObjectsOutput{}
	req.Data = output
	return
}

func (c *S3) DeleteObjects(input *DeleteObjectsInput) (*DeleteObjectsOutput, error) {
	return c.DeleteObjectsWithContext(context.Background(), input)
}

func (c *S3) DeleteObjectsWithContext(ctx aws.Context, input *DeleteObjectsInput) (*DeleteObjectsOutput, error) {
	output := &DeleteObjectsOutput{}
	if input == nil {
		input = &DeleteObjectsInput{}
	}
	returnResults := input.IsReTurnResults != nil && *input.IsReTurnResults
	if input.Delete != nil {
		for _, t := range input.Delete.Objects {
			if t == nil || t.Key == nil {
				continue
			}
			if _, delErr := c.DeleteObjectWithContext(ctx, &DeleteObjectInput{Bucket: input.Bucket, Key: t.Key}); delErr != nil {
				// 删除失败始终记录到 Errors，避免不设 IsReTurnResults 时静默丢失。
				e := &Error{Key: t.Key}
				if aerr, ok := delErr.(awserr.Error); ok {
					e.Code = aws.String(aerr.Code())
					e.Message = aws.String(aerr.Message())
				} else {
					e.Message = aws.String(delErr.Error())
				}
				output.Errors = append(output.Errors, e)
			} else if returnResults {
				output.Deleted = append(output.Deleted, &DeletedObject{Key: t.Key})
			}
		}
	}
	output.ErrorsCount = aws.Long(int64(len(output.Errors)))
	return output, nil
}

type DeleteBucketPrefixInput struct {
	// 存储桶名称。
	Bucket *string `location:"uri" locationName:"Bucket" type:"string" required:"true"`
	// 对象前缀。
	Prefix *string `type:"string"  required:"true"`
	// 每次列举的最大数量。
	MaxKeys *int64 `type:"integer" required:"true"`
	// 是否返回删除结果。
	IsReTurnResults *bool `type:"boolean" required:"true"`
}

// DeleteBucketPrefix 删除桶中所有具有指定前缀的对象。
func (c *S3) DeleteBucketPrefix(input *DeleteBucketPrefixInput) (*DeleteObjectsOutput, error) {
	return c.DeleteBucketPrefixWithContext(context.Background(), input)
}

func (c *S3) DeleteBucketPrefixWithContext(ctx aws.Context, input *DeleteBucketPrefixInput) (*DeleteObjectsOutput, error) {
	output := &DeleteObjectsOutput{}
	if input == nil {
		input = &DeleteBucketPrefixInput{}
	}
	marker := aws.String("")
	maxKeys := aws.Long(100)
	if input.MaxKeys != nil {
		maxKeys = input.MaxKeys
	}
	returnResults := input.IsReTurnResults != nil && *input.IsReTurnResults
	for {
		resp, err := c.ListObjectsWithContext(ctx, &ListObjectsInput{
			Bucket:  input.Bucket,
			Prefix:  input.Prefix,
			Marker:  marker,
			MaxKeys: maxKeys,
		})
		if err != nil {
			return output, err
		}
		for _, t := range resp.Contents {
			if t == nil || t.Key == nil {
				continue
			}
			if _, delErr := c.DeleteObjectWithContext(ctx, &DeleteObjectInput{Bucket: input.Bucket, Key: t.Key}); delErr != nil {
				// 删除失败始终记录到 Errors，避免不设 IsReTurnResults 时静默丢失。
				e := &Error{Key: t.Key}
				if aerr, ok := delErr.(awserr.Error); ok {
					e.Code = aws.String(aerr.Code())
					e.Message = aws.String(aerr.Message())
				} else {
					e.Message = aws.String(delErr.Error())
				}
				output.Errors = append(output.Errors, e)
			} else if returnResults {
				output.Deleted = append(output.Deleted, &DeletedObject{Key: t.Key})
			}
		}
		// 非截断、IsTruncated 缺失或空页时结束，避免越界与死循环。
		if resp.IsTruncated == nil || !*resp.IsTruncated || len(resp.Contents) == 0 {
			break
		}
		marker = resp.Contents[len(resp.Contents)-1].Key
	}
	output.ErrorsCount = aws.Long(int64(len(output.Errors)))
	return output, nil
}
