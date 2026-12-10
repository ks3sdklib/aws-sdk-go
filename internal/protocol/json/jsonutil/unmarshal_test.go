package jsonutil

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

// TestUnmarshalMapInterface 验证 map[string]interface{} 的 value 能按 JSON 原始类型解析，
// 支持字符串与数字混合（如视频处理 params：f/vcodec 为字符串、w/h 为数字）。
func TestUnmarshalMapInterface(t *testing.T) {
	// 模拟视频处理参数的混型结构：字符串 + 数字
	src := `{
		"f": "mp4",
		"vcodec": "h264",
		"acodec": "aac",
		"w": 1280,
		"h": 720
	}`

	var data interface{}
	if err := json.Unmarshal([]byte(src), &data); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	var out map[string]interface{}
	rv := reflect.ValueOf(&out).Elem()
	if err := unmarshalAny(rv, data, ""); err != nil {
		t.Fatalf("unmarshalAny failed: %v", err)
	}

	cases := []struct {
		key  string
		want interface{}
	}{
		{"f", "mp4"},
		{"vcodec", "h264"},
		{"acodec", "aac"},
		{"w", float64(1280)},
		{"h", float64(720)},
	}
	for _, c := range cases {
		got, ok := out[c.key]
		if !ok {
			t.Errorf("key %q missing", c.key)
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("key %q = %#v (%T), want %#v (%T)", c.key, got, got, c.want, c.want)
		}
	}
}

// payloadResult 是带 payload trait 的 SDK Output 形态：嵌入的 metadata 结构体
// 携带 SDKShapeTraits 字段（含 payload trait），unmarshalAny 读取该 tag 后将整个
// JSON body 反序列化到 payload 字段。Params 是 map[string]interface{}，value 含字符串和数字。
type payloadResult struct {
	AsyncProcessResult  *asyncResultNested `locationName:"AsyncProcessResult" type:"structure"`
	payloadResultTraits `json:"-" xml:"-"`
}

type payloadResultTraits struct {
	SDKShapeTraits bool `type:"structure" payload:"AsyncProcessResult"`
}

type asyncResultNested struct {
	Params map[string]interface{} `locationName:"params" type:"map"`
}

// TestUnmarshalJSONPayloadInterfaceMap 验证经 UnmarshalJSON 入口 + payload trait
// 的完整链路：JSON body → payload 字段 → Params(map[string]interface{})，字符串与
// 数字 value 均正确解析（对应视频处理 GetAsyncProcess 响应）。
func TestUnmarshalJSONPayloadInterfaceMap(t *testing.T) {
	src := `{
		"requestId": "abc123",
		"params": {
			"f": "mp4",
			"w": 1280
		}
	}`

	var out payloadResult
	if err := UnmarshalJSON(&out, bytes.NewReader([]byte(src))); err != nil {
		t.Fatalf("UnmarshalJSON failed: %v", err)
	}

	if out.AsyncProcessResult == nil {
		t.Fatal("AsyncProcessResult is nil")
	}
	params := out.AsyncProcessResult.Params
	if params == nil {
		t.Fatal("Params is nil")
	}
	if v, ok := params["f"]; !ok || v != "mp4" {
		t.Errorf("params[f] = %#v, want mp4", v)
	}
	if v, ok := params["w"]; !ok || v != float64(1280) {
		t.Errorf("params[w] = %#v, want 1280", v)
	}
}

// numStrResult 模拟 maxResults 为 JSON 数字、字段声明为 *string 的响应。
type numStrResult struct {
	MaxResults *string `locationName:"maxResults" type:"string"`
	RequestId  *string `locationName:"requestId" type:"string"`
}

// payloadNumStr 包裹 numStrResult，带 payload trait。
type payloadNumStr struct {
	Result              *numStrResult `locationName:"Result" type:"structure"`
	payloadNumStrTraits `json:"-" xml:"-"`
}
type payloadNumStrTraits struct {
	SDKShapeTraits bool `type:"structure" payload:"Result"`
}

// TestUnmarshalJSONNumberToString 验证 JSON 数字能反序列化到 *string 字段，
// 整数不输出多余小数点（10 而非 10.0）。
func TestUnmarshalJSONNumberToString(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"整数", `{"maxResults":10}`, "10"},
		{"大整数", `{"maxResults":1000}`, "1000"},
		{"小数", `{"maxResults":10.5}`, "10.5"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out payloadNumStr
			if err := UnmarshalJSON(&out, bytes.NewReader([]byte(c.src))); err != nil {
				t.Fatalf("UnmarshalJSON failed: %v", err)
			}
			if out.Result == nil || out.Result.MaxResults == nil {
				t.Fatal("MaxResults is nil")
			}
			if *out.Result.MaxResults != c.want {
				t.Errorf("MaxResults = %q, want %q", *out.Result.MaxResults, c.want)
			}
		})
	}
}

// float32Holder 用于测试 float32 反序列化。
type float32Holder struct {
	Values []float32 `locationName:"values" type:"list"`
	Single *float32  `locationName:"single" type:"float32"`
}

// TestUnmarshalFloat32 验证 JSON number 能反序列化到 float32 / *float32 字段。
func TestUnmarshalFloat32(t *testing.T) {
	var out float32Holder
	if err := UnmarshalJSON(&out, bytes.NewReader([]byte(`{"values":[1.5,2.25,3],"single":4.5}`))); err != nil {
		t.Fatalf("UnmarshalJSON failed: %v", err)
	}
	want := []float32{1.5, 2.25, 3}
	if !reflect.DeepEqual(out.Values, want) {
		t.Errorf("Values = %v, want %v", out.Values, want)
	}
	if out.Single == nil || *out.Single != 4.5 {
		t.Errorf("Single = %v, want 4.5", out.Single)
	}
}

// TestUnmarshalNestedMapAndList 验证 map[string]interface{} 的 value 为嵌套对象/数组时保留原始值。
func TestUnmarshalNestedMapAndList(t *testing.T) {
	var out struct {
		M map[string]interface{} `locationName:"m" type:"map"`
	}
	src := `{"m":{"s":"x","n":1,"b":true,"obj":{"k":"v"},"arr":[1,"two"]}}`
	if err := UnmarshalJSON(&out, bytes.NewReader([]byte(src))); err != nil {
		t.Fatalf("UnmarshalJSON failed: %v", err)
	}
	if out.M["s"] != "x" {
		t.Errorf("M[s] = %#v, want x", out.M["s"])
	}
	if out.M["n"] != float64(1) {
		t.Errorf("M[n] = %#v, want 1", out.M["n"])
	}
	if out.M["b"] != true {
		t.Errorf("M[b] = %#v, want true", out.M["b"])
	}
	obj, ok := out.M["obj"].(map[string]interface{})
	if !ok || obj["k"] != "v" {
		t.Errorf("M[obj] = %#v, want map[k:v]", out.M["obj"])
	}
	arr, ok := out.M["arr"].([]interface{})
	if !ok || len(arr) != 2 || arr[0] != float64(1) || arr[1] != "two" {
		t.Errorf("M[arr] = %#v, want [1 two]", out.M["arr"])
	}
}

// capacityBucket 模拟容量接口的桶结构：固定字段 + 动态存储类型 key。
type capacityBucket struct {
	Name           *string                      `locationName:"Name" type:"string"`
	StartTime      *string                      `locationName:"StartTime" type:"string"`
	EndTime        *string                      `locationName:"EndTime" type:"string"`
	StorageClasses map[string]*storageClassSize `locationName:"-" type:"map"`
}

type storageClassSize struct {
	TotalSize *string `locationName:"TotalSize" type:"string"`
	AddSize   *string `locationName:"AddSize" type:"string"`
	DelSize   *string `locationName:"DelSize" type:"string"`
}

// TestUnmarshalCatchAllMap 验证 locationName:"-" 通配字段收集未匹配的动态 key（如动态存储类型）。
func TestUnmarshalCatchAllMap(t *testing.T) {
	src := `{
		"Name": "b1",
		"StartTime": "2025-11-01 00:00:00",
		"EndTime": "2025-11-01 23:59:59",
		"STANDARD": {"TotalSize": "100", "AddSize": "10", "DelSize": "5"},
		"STANDARD_IA": {"TotalSize": "200", "AddSize": "20", "DelSize": "15"}
	}`
	var out capacityBucket
	if err := UnmarshalJSON(&out, bytes.NewReader([]byte(src))); err != nil {
		t.Fatalf("UnmarshalJSON failed: %v", err)
	}
	if out.Name == nil || *out.Name != "b1" {
		t.Errorf("Name = %v, want b1", out.Name)
	}
	if len(out.StorageClasses) != 2 {
		t.Fatalf("StorageClasses len = %d, want 2", len(out.StorageClasses))
	}
	if sc := out.StorageClasses["STANDARD"]; sc == nil || sc.TotalSize == nil || *sc.TotalSize != "100" {
		t.Errorf("STANDARD = %#v, want TotalSize 100", out.StorageClasses["STANDARD"])
	}
	if sc := out.StorageClasses["STANDARD_IA"]; sc == nil || sc.DelSize == nil || *sc.DelSize != "15" {
		t.Errorf("STANDARD_IA = %#v, want DelSize 15", out.StorageClasses["STANDARD_IA"])
	}
}
