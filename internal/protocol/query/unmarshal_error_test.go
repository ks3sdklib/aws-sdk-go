package query_test

import (
	"bytes"
	"io/ioutil"
	"net/http"
	"testing"

	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/internal/apierr"
	"github.com/ks3sdklib/aws-sdk-go/internal/protocol/query"
	"github.com/stretchr/testify/assert"
)

// XML 错误体带 <EC> 标签时解析出 EC。
func TestUnmarshalError_XmlBodyEC(t *testing.T) {
	body := `<?xml version="1.0" encoding="UTF-8"?><Error><Code>AccessDenied</Code><Message>Permission denied</Message><RequestId>req-123</RequestId><EC>0026-00001</EC></Error>`
	r := &aws.Request{
		HTTPRequest: &http.Request{Method: "GET"},
		HTTPResponse: &http.Response{
			StatusCode: 403,
			Header:     http.Header{},
			Body:       ioutil.NopCloser(bytes.NewReader([]byte(body))),
		},
	}
	query.UnmarshalError(r)

	err, ok := r.Error.(*apierr.RequestError)
	assert.True(t, ok)
	assert.Contains(t, err.Error(), "ec: 0026-00001")
}

// XML 无 <EC> 但响应头带 x-kss-ec 时 header 兜底。
func TestUnmarshalError_HeaderECFallback(t *testing.T) {
	body := `<?xml version="1.0" encoding="UTF-8"?><Error><Code>AccessDenied</Code><Message>Permission denied</Message><RequestId>req-123</RequestId></Error>`
	r := &aws.Request{
		HTTPRequest: &http.Request{Method: "GET"},
		HTTPResponse: &http.Response{
			StatusCode: 403,
			Header:     http.Header{"X-Kss-Ec": []string{"0026-00002"}},
			Body:       ioutil.NopCloser(bytes.NewReader([]byte(body))),
		},
	}
	query.UnmarshalError(r)

	err, ok := r.Error.(*apierr.RequestError)
	assert.True(t, ok)
	assert.Contains(t, err.Error(), "ec: 0026-00002")
}

// body EC 优先于 header EC。
func TestUnmarshalError_BodyECPriority(t *testing.T) {
	body := `<?xml version="1.0" encoding="UTF-8"?><Error><Code>AccessDenied</Code><Message>Permission denied</Message><RequestId>req-123</RequestId><EC>body-ec</EC></Error>`
	r := &aws.Request{
		HTTPRequest: &http.Request{Method: "GET"},
		HTTPResponse: &http.Response{
			StatusCode: 403,
			Header:     http.Header{"X-Kss-Ec": []string{"header-ec"}},
			Body:       ioutil.NopCloser(bytes.NewReader([]byte(body))),
		},
	}
	query.UnmarshalError(r)

	err, ok := r.Error.(*apierr.RequestError)
	assert.True(t, ok)
	assert.Contains(t, err.Error(), "ec: body-ec")
	assert.NotContains(t, err.Error(), "header-ec")
}

// 都没有时 Error() 与改动前逐字节一致，不含 ec。
func TestUnmarshalError_NoEC_BackwardCompatible(t *testing.T) {
	body := `<?xml version="1.0" encoding="UTF-8"?><Error><Code>NoSuchKey</Code><Message>The specified key does not exist.</Message><RequestId>req-456</RequestId></Error>`
	r := &aws.Request{
		HTTPRequest: &http.Request{Method: "GET"},
		HTTPResponse: &http.Response{
			StatusCode: 404,
			Header:     http.Header{},
			Body:       ioutil.NopCloser(bytes.NewReader([]byte(body))),
		},
	}
	query.UnmarshalError(r)

	err, ok := r.Error.(*apierr.RequestError)
	assert.True(t, ok)
	expected := "NoSuchKey: The specified key does not exist.\n\tstatus code: 404, request id: [req-456]"
	assert.Equal(t, expected, err.Error())
	assert.NotContains(t, err.Error(), "ec:")
}

// HEAD 请求 body 为空，EC 从响应头 x-kss-ec 获取。
func TestUnmarshalError_HEADRequest_HeaderEC(t *testing.T) {
	r := &aws.Request{
		HTTPRequest: &http.Request{Method: "HEAD"},
		HTTPResponse: &http.Response{
			StatusCode: 403,
			Header:     http.Header{"X-Kss-Ec": []string{"0026-00003"}, "X-Kss-Request-Id": []string{"req-head-789"}},
			Body:       ioutil.NopCloser(bytes.NewReader([]byte(""))),
		},
	}
	query.UnmarshalError(r)

	err, ok := r.Error.(*apierr.RequestError)
	assert.True(t, ok)
	assert.Contains(t, err.Error(), "ec: 0026-00003")
}

// ks3bill JSON 路径 EC 解析。
func TestUnmarshalError_Ks3BillJsonEC(t *testing.T) {
	body := `{"Code":"AccessDenied","Message":"denied","RequestId":"req-bill-1","EC":"bill-ec-001"}`
	r := &aws.Request{
		RequestType: "ks3bill",
		HTTPRequest: &http.Request{Method: "GET"},
		HTTPResponse: &http.Response{
			StatusCode: 403,
			Header:     http.Header{},
			Body:       ioutil.NopCloser(bytes.NewReader([]byte(body))),
		},
	}
	query.UnmarshalError(r)

	err, ok := r.Error.(*apierr.RequestError)
	assert.True(t, ok)
	assert.Contains(t, err.Error(), "ec: bill-ec-001")
}
