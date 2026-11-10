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

// body 与 header 均无 EC 时，Error() 不包含 ec。
func TestUnmarshalError_NoEC(t *testing.T) {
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

// ks3bill JSON 路径解析 code/message/requestId。
func TestUnmarshalError_Ks3BillJson(t *testing.T) {
	body := `{"Code":"AccessDenied","Message":"denied","RequestId":"req-bill-1"}`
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
	assert.Equal(t, "AccessDenied", err.Code())
	assert.Equal(t, "denied", err.Message())
	assert.Equal(t, "req-bill-1", err.RequestID())
	assert.NotContains(t, err.Error(), "ec:")
}

// 媒体处理返回 JSON 错误（code 为字符串、errorCode 为数字）时解析出 code/message/requestId。
func TestUnmarshalError_JsonBody(t *testing.T) {
	body := `{"requestId":"fcmea020kcmoal7s7dib5h6llme0kqn4","errorCode":400,"code":"BadRequest","message":"Cannot get image format and/or dimensions"}`
	r := &aws.Request{
		HTTPRequest: &http.Request{Method: "GET"},
		HTTPResponse: &http.Response{
			StatusCode: 400,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       ioutil.NopCloser(bytes.NewReader([]byte(body))),
		},
	}
	query.UnmarshalError(r)

	err, ok := r.Error.(*apierr.RequestError)
	assert.True(t, ok)
	assert.Equal(t, "BadRequest", err.Code())
	assert.Equal(t, "Cannot get image format and/or dimensions", err.Message())
	assert.Equal(t, "fcmea020kcmoal7s7dib5h6llme0kqn4", err.RequestID())
	assert.Equal(t, 400, err.StatusCode())
}

// JSON 错误体无 requestId 时从响应头 X-Kss-Request-Id 获取。
func TestUnmarshalError_JsonBody_HeaderRequestIdFallback(t *testing.T) {
	body := `{"code":"BadRequest","message":"error"}`
	r := &aws.Request{
		HTTPRequest: &http.Request{Method: "GET"},
		HTTPResponse: &http.Response{
			StatusCode: 400,
			Header:     http.Header{"Content-Type": []string{"application/json"}, "X-Kss-Request-Id": []string{"req-json-789"}},
			Body:       ioutil.NopCloser(bytes.NewReader([]byte(body))),
		},
	}
	query.UnmarshalError(r)

	err, ok := r.Error.(*apierr.RequestError)
	assert.True(t, ok)
	assert.Equal(t, "req-json-789", err.RequestID())
}

// Content-Type 为空但 body 以 { 开头时，按内容识别为 JSON 解析。
func TestUnmarshalError_JsonBody_EmptyContentType(t *testing.T) {
	body := `{"requestId":"req-empty-ct","code":"BadRequest","message":"Cannot get image format and/or dimensions"}`
	r := &aws.Request{
		HTTPRequest: &http.Request{Method: "GET"},
		HTTPResponse: &http.Response{
			StatusCode: 400,
			Header:     http.Header{},
			Body:       ioutil.NopCloser(bytes.NewReader([]byte(body))),
		},
	}
	query.UnmarshalError(r)

	err, ok := r.Error.(*apierr.RequestError)
	assert.True(t, ok)
	assert.Equal(t, "BadRequest", err.Code())
	assert.Equal(t, "Cannot get image format and/or dimensions", err.Message())
	assert.Equal(t, "req-empty-ct", err.RequestID())
}

// JSON Content-Type 且 body 为空/非法时，仍返回 RequestError 并保留状态码与 request id。
func TestUnmarshalError_EmptyOrInvalidJSONBody(t *testing.T) {
	for _, c := range []struct {
		name string
		body string
	}{
		{"empty", ""},
		{"invalid", "{invalid"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := &aws.Request{
				HTTPRequest: &http.Request{Method: "GET"},
				HTTPResponse: &http.Response{
					StatusCode: 502,
					Header: http.Header{
						"Content-Type":     {"application/json"},
						"X-Kss-Request-Id": {"req-502"},
					},
					Body: ioutil.NopCloser(bytes.NewReader([]byte(c.body))),
				},
			}
			query.UnmarshalError(r)

			err, ok := r.Error.(*apierr.RequestError)
			assert.True(t, ok, "error type = %T, want *apierr.RequestError", r.Error)
			assert.Equal(t, 502, err.StatusCode())
			assert.Equal(t, "req-502", err.RequestID())
		})
	}
}
