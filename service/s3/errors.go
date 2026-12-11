package s3

const (
	// ErrCodeBucketAlreadyExists 存储桶名称已被占用，请更换名称后重试。
	ErrCodeBucketAlreadyExists = "BucketAlreadyExists"

	// ErrCodeBucketAlreadyOwnedByYou 存储桶已存在且归当前用户所有；北京地域重建时返回 200 OK 并重置该桶 ACL，其余地域返回此错误。
	ErrCodeBucketAlreadyOwnedByYou = "BucketAlreadyOwnedByYou"

	// ErrCodeInvalidObjectState 对象已归档，恢复前无法访问。
	ErrCodeInvalidObjectState = "InvalidObjectState"

	// ErrCodeNoSuchBucket 指定的存储桶不存在。
	ErrCodeNoSuchBucket = "NoSuchBucket"

	// ErrCodeNoSuchKey 指定的对象 Key 不存在。
	ErrCodeNoSuchKey = "NoSuchKey"

	// ErrCodeNoSuchUpload 指定的分块上传不存在。
	ErrCodeNoSuchUpload = "NoSuchUpload"

	// ErrCodeObjectAlreadyInActiveTierError 对象已处于活跃存储层，不允许对其执行该操作。
	ErrCodeObjectAlreadyInActiveTierError = "ObjectAlreadyInActiveTierError"

	// ErrCodeObjectNotInActiveTierError COPY 操作的源对象仅存储在归档存储中，不在活跃存储层。
	ErrCodeObjectNotInActiveTierError = "ObjectNotInActiveTierError"
)
