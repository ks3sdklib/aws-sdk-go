package restjson_test

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/ks3sdklib/aws-sdk-go/aws"
	"github.com/ks3sdklib/aws-sdk-go/internal/protocol/restjson"
)

// testPayload 是请求/响应中作为 JSON body 的 payload 结构体。
type testPayload struct {
	Name *string `locationName:"name" type:"string"`
	Size *int64  `locationName:"size" type:"integer"`
}

// testInput 请求参数：通过 SDKShapeTraits 的 payload 标签指定序列化字段。
type testInput struct {
	Payload *testPayload `type:"structure"`

	metadataTestInput `json:"-" xml:"-"`
}

type metadataTestInput struct {
	SDKShapeTraits bool `type:"structure" payload:"Payload"`
}

// testOutput 响应数据：payload 字段需由调用方预分配。
type testOutput struct {
	Payload *testPayload `type:"structure"`

	metadataTestOutput `json:"-" xml:"-"`
}

type metadataTestOutput struct {
	SDKShapeTraits bool `type:"structure" payload:"Payload"`
}

func newTestService() *aws.Service {
	svc := &aws.Service{
		Config:      aws.DefaultConfig.Merge(&aws.Config{}),
		ServiceName: "test",
	}
	svc.Initialize()
	return svc
}

func TestBuildSerializesPayload(t *testing.T) {
	svc := newTestService()
	req := aws.NewRequest(svc, &aws.Operation{Name: "Operation"}, &testInput{
		Payload: &testPayload{Name: aws.String("foo"), Size: aws.Long(5)},
	}, nil)

	restjson.Build(req)
	if req.Error != nil {
		t.Fatalf("Build error: %v", req.Error)
	}

	body, err := io.ReadAll(req.HTTPRequest.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if want := `{"name":"foo","size":5}`; string(body) != want {
		t.Errorf("body = %s, want %s", body, want)
	}
}

func TestUnmarshalDecodesPayload(t *testing.T) {
	svc := newTestService()
	out := &testOutput{Payload: &testPayload{}}
	req := aws.NewRequest(svc, &aws.Operation{Name: "Operation"}, &testInput{}, out)
	req.HTTPResponse = &http.Response{
		StatusCode: 200,
		Body:       io.NopCloser(bytes.NewReader([]byte(`{"name":"foo","size":5}`))),
		Header:     http.Header{},
	}

	restjson.Unmarshal(req)
	if req.Error != nil {
		t.Fatalf("Unmarshal error: %v", req.Error)
	}
	if out.Payload == nil || out.Payload.Name == nil || *out.Payload.Name != "foo" {
		t.Errorf("Payload.Name = %v, want foo", out.Payload)
	}
	if out.Payload.Size == nil || *out.Payload.Size != 5 {
		t.Errorf("Payload.Size = %v, want 5", out.Payload)
	}
}
