package query

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/internal/apierr"
	"io"
	"regexp"
	"strconv"
	"strings"
)

type XmlErrorResponse struct {
	XMLName    xml.Name `xml:"Error"`
	Code       string   `xml:"Code"`
	StatusCode int      `xml:"StatusCode"`
	Message    string   `xml:"Message"`
	Resource   string   `xml:"Resource"`
	RequestID  string   `xml:"RequestId"`
	EC         string   `xml:"EC"`
}

type Ks3BillJsonErrorResponse struct {
	XMLName   xml.Name `xml:"Error"`
	Code      string   `xml:"Code"`
	Message   string   `xml:"Message"`
	RequestID string   `xml:"RequestId"`
}

type Ks3BillXmlErrorResponse struct {
	XMLName   xml.Name        `xml:"ErrorResponse"`
	RequestID string          `xml:"RequestId"`
	Error     Ks3BillXmlError `xml:"Error"`
}

type Ks3BillXmlError struct {
	XMLName xml.Name `xml:"Error"`
	Code    string   `xml:"Code"`
	Message string   `xml:"Message"`
}

// jsonErrorResponse KS3 JSON 格式的错误响应。
type jsonErrorResponse struct {
	Code      string      `json:"code"`
	ErrorCode interface{} `json:"errorCode"`
	Message   string      `json:"message"`
	RequestID string      `json:"requestId"`
	EC        string      `json:"ec"`
}

// UnmarshalError unmarshal an error response for an AWS Query service.
func UnmarshalError(r *aws.Request) {
	defer r.HTTPResponse.Body.Close()

	body, err := io.ReadAll(r.HTTPResponse.Body)
	if err != nil {
		r.Error = apierr.New("Unmarshal", "failed to read body", err)
		return
	}

	contentType := r.HTTPResponse.Header.Get("Content-Type")

	if r.RequestType == "ks3bill" {
		r.Error = parseKs3BillError(body, r, contentType)
		return
	}

	// 按响应内容分发：JSON -> HTML -> XML
	switch {
	case isJSON(contentType, body):
		r.Error = parseJSONError(body, r)
	case isHTML(contentType, body):
		r.Error = parseHTMLError(body, r)
	default:
		r.Error = parseXMLError(body, r)
	}
}

// isJSON 判断响应是否为 JSON 格式。
func isJSON(contentType string, body []byte) bool {
	if bytes.HasPrefix(body, []byte("{")) || bytes.HasPrefix(body, []byte("[")) || bytes.HasPrefix(body, []byte("\"")) {
		return true
	}
	return strings.Contains(contentType, "application/json")
}

// isHTML 判断响应是否为 HTML 格式。
func isHTML(contentType string, body []byte) bool {
	if bytes.HasPrefix(bytes.TrimSpace(body), []byte("<html")) || bytes.HasPrefix(bytes.TrimSpace(body), []byte("<!DOCTYPE html")) {
		return true
	}
	return strings.Contains(contentType, "text/html")
}

// parseKs3BillError 解析计费类（ks3bill）错误响应，按 Content-Type 区分 XML 与 JSON。
func parseKs3BillError(body []byte, r *aws.Request, contentType string) error {
	if strings.Contains(contentType, "application/xml") {
		resp := &Ks3BillXmlErrorResponse{}
		err := xml.Unmarshal(body, &resp)
		if err != nil && err != io.EOF {
			return apierr.New("Unmarshal", "failed to decode ks3bill xml error response", err)
		}
		return apierr.NewRequestError(apierr.New(resp.Error.Code, resp.Error.Message, nil), r.HTTPResponse.StatusCode, resp.RequestID, "")
	}

	resp := &Ks3BillJsonErrorResponse{}
	err := json.Unmarshal(body, &resp)
	if err != nil && err != io.EOF {
		return apierr.New("Unmarshal", "failed to decode ks3bill json error response", err)
	}
	return apierr.NewRequestError(apierr.New(resp.Code, resp.Message, nil), r.HTTPResponse.StatusCode, resp.RequestID, "")
}

// parseJSONError 解析 JSON 格式的错误响应。
func parseJSONError(body []byte, r *aws.Request) error {
	requestID := r.HTTPResponse.Header.Get("X-Kss-Request-Id")
	ec := r.HTTPResponse.Header.Get("x-kss-ec")

	// 空 body：以状态码文本作为错误码，保留 5xx 重试行为。
	if len(bytes.TrimSpace(body)) == 0 {
		return apierr.NewRequestError(
			apierr.New(r.HTTPResponse.Status, "", nil),
			r.HTTPResponse.StatusCode, requestID, ec,
		)
	}

	resp := &jsonErrorResponse{}
	// 非法 JSON：返回 RequestError，保留状态码与 RequestID。
	if err := json.Unmarshal(body, &resp); err != nil {
		return apierr.NewRequestError(
			apierr.New("Unmarshal", "failed to decode query JSON error response", err),
			r.HTTPResponse.StatusCode, requestID, ec,
		)
	}

	// code 优先取 code，其次 errorCode
	code := resp.Code
	if code == "" {
		if s, ok := resp.ErrorCode.(string); ok {
			code = s
		} else if f, ok := resp.ErrorCode.(float64); ok {
			code = strconv.FormatFloat(f, 'f', -1, 64)
		}
	}
	// body 中的 request id 优先，缺失时使用 header。
	if resp.RequestID != "" {
		requestID = resp.RequestID
	}
	if resp.EC != "" {
		ec = resp.EC
	}
	return apierr.NewRequestError(apierr.New(code, resp.Message, nil), r.HTTPResponse.StatusCode, requestID, ec)
}

// parseHTMLError 解析 HTML 格式的错误响应，从 title 提取错误码。
func parseHTMLError(body []byte, r *aws.Request) error {
	re := regexp.MustCompile(`<title>(.*?)</title>`)
	matches := re.FindStringSubmatch(string(body))

	title := ""
	if len(matches) > 1 {
		title = matches[1]
	}

	ec := r.HTTPResponse.Header.Get("x-kss-ec")
	return apierr.NewRequestError(apierr.New(title, "", nil), r.HTTPResponse.StatusCode, "", ec)
}

// parseXMLError 解析 XML 格式的错误响应。
func parseXMLError(body []byte, r *aws.Request) error {
	resp := &XmlErrorResponse{}
	err := xml.Unmarshal(body, &resp)
	resp.StatusCode = r.HTTPResponse.StatusCode

	// head请求无法从body中获取request id，如果是head请求，则从header中获取
	if resp.RequestID == "" && r.HTTPRequest.Method == "HEAD" {
		resp.RequestID = r.HTTPResponse.Header.Get("X-Kss-Request-Id")
	}

	if err != nil && err != io.EOF {
		return apierr.New("Unmarshal", "failed to decode query XML error response", err)
	}
	ec := resp.EC
	if ec == "" {
		ec = r.HTTPResponse.Header.Get("x-kss-ec")
	}
	return apierr.NewRequestError(apierr.New(resp.Code, resp.Message, nil), r.HTTPResponse.StatusCode, resp.RequestID, ec)
}
