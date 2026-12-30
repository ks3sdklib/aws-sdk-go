package s3

import (
	"crypto/md5"
	"encoding/base64"
	"io"
	"net/url"
	"os"
	"strings"
)

// GetBase64MD5Str 计算字符串 MD5 摘要的 Base64 编码值。
func GetBase64MD5Str(str string) string {
	hash := md5.New()
	hash.Write([]byte(str))
	md5Hash := hash.Sum(nil)
	base64Str := base64.StdEncoding.EncodeToString(md5Hash)
	return base64Str
}

// GetBase64Str 将字符串编码为 Base64。
func GetBase64Str(str string) string {
	return base64.StdEncoding.EncodeToString([]byte(str))
}

// GetURLSafeBase64Str 计算 URL 安全 Base64 字符串（- 替换 +、_ 替换 /，去末尾 =）。
func GetURLSafeBase64Str(str string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(str))
}

// GetBase64FileMD5Str 计算文件内容 MD5 摘要的 Base64 编码值。
func GetBase64FileMD5Str(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	md5Hash := hash.Sum(nil)

	// 将 MD5 哈希值转换为 Base64 格式。
	base64Str := base64.StdEncoding.EncodeToString(md5Hash)

	return base64Str, err
}

// BuildCopySource 构建拷贝源。
func BuildCopySource(bucket *string, key *string) string {
	if bucket == nil || key == nil {
		return ""
	}
	// QueryEscape 将空格编码为 "+"、斜杠编码为 "%2F"，需还原为路径编码
	escapedKey := strings.ReplaceAll(url.QueryEscape(*key), "+", "%20")
	escapedKey = strings.ReplaceAll(escapedKey, "%2F", "/")
	copySource := "/" + *bucket + "/" + escapedKey
	// 连续斜杠只保留第一个作为分隔符，其余编码为 %2F
	return strings.ReplaceAll(copySource, "//", "/%2F")
}

// GetCannedACL 获取访问控制权限。
func GetCannedACL(Grants []*Grant) string {
	allUsersPermissions := map[string]*string{}
	for _, value := range Grants {
		if value.Grantee.URI != nil && *value.Grantee.URI == AllUsersUri {
			allUsersPermissions[*value.Permission] = value.Permission
		}
	}
	_, read := allUsersPermissions["READ"]
	_, write := allUsersPermissions["WRITE"]
	if read && write {
		return ACLPublicReadWrite
	} else if read {
		return ACLPublicRead
	} else {
		return ACLPrivate
	}
}

// FileExists 判断指定文件是否存在。
func FileExists(filename string) bool {
	info, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}

// DirExists 判断指定目录是否存在。
func DirExists(dir string) bool {
	info, err := os.Stat(dir)
	if os.IsNotExist(err) {
		return false
	}
	return info.IsDir()
}

// Min 返回两个整数中的较小值。
func Min(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// IsV4Signature 判断签名器是否为 V4 或 V4_UNSIGNED_PAYLOAD_SIGNER。
func IsV4Signature(signer string) bool {
	return signer == "V4" || signer == "V4_UNSIGNED_PAYLOAD_SIGNER"
}

func IsEmpty(s *string) bool {
	return s == nil || *s == ""
}
