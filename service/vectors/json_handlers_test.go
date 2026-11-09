package vectors

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/internal/apierr"
)

// TestUnmarshalJSONError 校验向量服务错误响应解析：JSON 体取 message/fieldList，空体与非 JSON 回退状态码。
func TestUnmarshalJSONError(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		statusCode int
		status     string
		header     http.Header
		wantCode   string
		wantMsg    string
		wantStatus int
		wantReqID  string
	}{
		{
			name:       "JSON 带 fieldList",
			body:       `{"message":"topK is out of range.","fieldList":[{"message":"topK is out of range.","path":"/topK"}]}`,
			statusCode: 400,
			status:     "400 Bad Request",
			header: http.Header{
				"X-Kss-Error-Code": {"ValidationException"},
				"X-Amz-Request-Id": {"req-1"},
			},
			wantCode:   "ValidationException",
			wantMsg:    `topK is out of range., fieldList: [{"message":"topK is out of range.","path":"/topK"}]`,
			wantStatus: 400,
			wantReqID:  "req-1",
		},
		{
			name:       "空 body 回退状态码",
			body:       "",
			statusCode: 404,
			status:     "404 Not Found",
			header:     http.Header{},
			wantCode:   "404 Not Found",
			wantStatus: 404,
		},
		{
			name:       "HTML 网关页取 title",
			body:       `<html><head><title>502 Bad Gateway</title></head></html>`,
			statusCode: 502,
			status:     "502 Bad Gateway",
			header:     http.Header{},
			wantCode:   "502 Bad Gateway",
			wantMsg:    "502 Bad Gateway",
			wantStatus: 502,
		},
		{
			name:       "HTML 无 title 回退状态码文本",
			body:       `<html><body>oops</body></html>`,
			statusCode: 503,
			status:     "503 Service Unavailable",
			header:     http.Header{},
			wantCode:   "503 Service Unavailable",
			wantMsg:    "Service Unavailable",
			wantStatus: 503,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := &aws.Request{
				HTTPResponse: &http.Response{
					Status:     c.status,
					StatusCode: c.statusCode,
					Header:     c.header,
					Body:       io.NopCloser(strings.NewReader(c.body)),
				},
			}
			unmarshalJSONError(req)

			if req.Error == nil {
				t.Fatal("expected error, got nil")
			}
			reqErr, ok := req.Error.(*apierr.RequestError)
			if !ok {
				t.Fatalf("error type = %T, want *apierr.RequestError", req.Error)
			}
			if got := reqErr.Code(); got != c.wantCode {
				t.Errorf("Code() = %q, want %q", got, c.wantCode)
			}
			if c.wantMsg != "" && reqErr.Message() != c.wantMsg {
				t.Errorf("Message() = %q, want %q", reqErr.Message(), c.wantMsg)
			}
			if got := reqErr.StatusCode(); got != c.wantStatus {
				t.Errorf("StatusCode() = %d, want %d", got, c.wantStatus)
			}
			if got := reqErr.RequestID(); got != c.wantReqID {
				t.Errorf("RequestID() = %q, want %q", got, c.wantReqID)
			}
		})
	}
}

// TestUnmarshalVectorBucketPolicyBody 验证 GetVectorBucketPolicy 对对象/字符串两种 policy 形态都返回纯 JSON 文本。
func TestUnmarshalVectorBucketPolicyBody(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"对象", `{"policy":{"Version":"2008-10-17"}}`, `{"Version":"2008-10-17"}`},
		{"字符串", `{"policy":"{\"Version\":\"2008-10-17\"}"}`, `{"Version":"2008-10-17"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out := &GetVectorBucketPolicyOutput{}
			req := &aws.Request{
				HTTPResponse: &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(c.body))},
				Data:         out,
			}
			unmarshalVectorBucketPolicyBody(req)
			if req.Error != nil {
				t.Fatalf("unexpected error: %v", req.Error)
			}
			if out.Policy != c.want {
				t.Errorf("Policy = %q, want %q", out.Policy, c.want)
			}
		})
	}
}
