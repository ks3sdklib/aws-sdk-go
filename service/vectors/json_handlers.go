package vectors

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"

	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/internal/apierr"
	"github.com/ks3sdklib/aws-sdk-go/internal/protocol/json/jsonutil"
)

// htmlTitleRegexp 匹配 HTML 错误页的 <title>。
var htmlTitleRegexp = regexp.MustCompile(`<title>(.*?)</title>`)

// buildJSONBody 将 Input 序列化为 JSON 请求体并设 Content-Type 头。
func buildJSONBody(r *aws.Request) {
	if !r.ParamsFilled() {
		return
	}
	buf, err := json.Marshal(r.Params)
	if err != nil {
		r.Error = apierr.New("Marshal", "failed encoding vectors request", err)
		return
	}
	r.SetBufferBody(buf)
	r.HTTPRequest.Header.Set("Content-Type", "application/json")
	sum := sha256.Sum256(buf)
	r.HTTPRequest.Header.Set("X-Amz-Content-Sha256", hex.EncodeToString(sum[:]))
}

// unmarshalJSONBody 将响应体解析到 Output 结构体。
func unmarshalJSONBody(r *aws.Request) {
	if !r.DataFilled() || r.HTTPResponse == nil || r.HTTPResponse.Body == nil {
		return
	}
	defer r.HTTPResponse.Body.Close()
	if err := jsonutil.UnmarshalJSON(r.Data, r.HTTPResponse.Body); err != nil {
		r.Error = apierr.NewRequestError(
			apierr.New("Unmarshal", "failed decoding vectors response", err),
			r.HTTPResponse.StatusCode,
			r.HTTPResponse.Header.Get("X-Amz-Request-Id"),
			"",
		)
	}
}

// vectorsErrorResponse 是向量桶错误响应的 JSON 结构。
type vectorsErrorResponse struct {
	Message   string        `json:"message"`
	FieldList []interface{} `json:"fieldList"`
}

// unmarshalJSONError 解析错误响应体。
func unmarshalJSONError(r *aws.Request) {
	defer r.HTTPResponse.Body.Close()
	bodyBytes, err := io.ReadAll(r.HTTPResponse.Body)
	if err != nil {
		r.Error = apierr.NewRequestError(
			apierr.New("Unmarshal", "failed reading vectors error response", err),
			r.HTTPResponse.StatusCode,
			r.HTTPResponse.Header.Get("X-Amz-Request-Id"),
			"",
		)
		return
	}

	code := r.HTTPResponse.Header.Get("X-Kss-Error-Code")
	if code == "" {
		code = r.HTTPResponse.Status
	}
	requestID := r.HTTPResponse.Header.Get("X-Amz-Request-Id")

	if len(bodyBytes) == 0 {
		r.Error = apierr.NewRequestError(
			apierr.New(code, r.HTTPResponse.Status, nil),
			r.HTTPResponse.StatusCode, requestID, "",
		)
		return
	}

	var jsonErr vectorsErrorResponse
	if err := json.Unmarshal(bodyBytes, &jsonErr); err != nil {
		// 非 JSON 错误体（如网关 HTML 页）：从 <title> 提取错误信息，无 title 时回退状态码文本。
		msg := http.StatusText(r.HTTPResponse.StatusCode)
		if m := htmlTitleRegexp.FindSubmatch(bodyBytes); len(m) > 1 && len(m[1]) > 0 {
			msg = string(m[1])
		}
		r.Error = apierr.NewRequestError(
			apierr.New(code, msg, nil),
			r.HTTPResponse.StatusCode, requestID, "",
		)
		return
	}

	msg := jsonErr.Message
	if len(jsonErr.FieldList) > 0 {
		flBytes, _ := json.Marshal(jsonErr.FieldList)
		msg = fmt.Sprintf("%s, fieldList: %s", msg, string(flBytes))
	}
	r.Error = apierr.NewRequestError(
		apierr.New(code, msg, nil),
		r.HTTPResponse.StatusCode, requestID, "",
	)
}
