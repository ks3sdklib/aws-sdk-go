package xmlutil

import (
	"encoding/xml"
	"strings"
	"testing"
)

// TestUnmarshalXMLMapInterfaceValue 验证 map[string]interface{} 的 value 能按文本解析。
func TestUnmarshalXMLMapInterfaceValue(t *testing.T) {
	var out struct {
		Params map[string]interface{} `locationName:"params" type:"map"`
	}
	src := `<root><params><entry><key>f</key><value>mp4</value></entry><entry><key>w</key><value>1280</value></entry></params></root>`
	if err := UnmarshalXML(&out, xml.NewDecoder(strings.NewReader(src)), ""); err != nil {
		t.Fatalf("UnmarshalXML failed: %v", err)
	}
	if out.Params["f"] != "mp4" {
		t.Errorf("Params[f] = %#v (%T), want mp4", out.Params["f"], out.Params["f"])
	}
	if out.Params["w"] != "1280" {
		t.Errorf("Params[w] = %#v (%T), want 1280", out.Params["w"], out.Params["w"])
	}
}
