package bill

import (
	"testing"

	"github.com/ks3sdklib/aws-sdk-go/aws"
)

func TestValidateBillTime(t *testing.T) {
	// 非法位数：设置 Error，不构建请求
	bad := &QueryKs3DataInput{StartTime: aws.String("202509"), EndTime: aws.String("20250902")}
	req := &aws.Request{Params: bad}
	validateBillTime(req)
	if req.Error == nil {
		t.Fatal("expected error for illegal digit count")
	}

	// 8 位补全、12 位原样：原地改写输入字段
	in := &QueryKs3CapacityInput{StartTime: aws.String("20250901"), EndTime: aws.String("202509020000")}
	req = &aws.Request{Params: in}
	validateBillTime(req)
	if req.Error != nil {
		t.Fatalf("unexpected error: %v", req.Error)
	}
	if aws.ToString(in.StartTime) != "202509010000" || aws.ToString(in.EndTime) != "202509020000" {
		t.Fatalf("not normalized: start=%q end=%q", aws.ToString(in.StartTime), aws.ToString(in.EndTime))
	}
}

func TestNormalizeBillTime(t *testing.T) {
	cases := []struct {
		name    string
		input   *string
		start   bool
		want    *string
		wantErr bool
	}{
		{"nil", nil, true, nil, false},
		{"empty", aws.String(""), false, aws.String(""), false},
		{"8 位开始时间补 0000", aws.String("20250901"), true, aws.String("202509010000"), false},
		{"8 位结束时间补 2359", aws.String("20250902"), false, aws.String("202509022359"), false},
		{"12 位原样", aws.String("202509010000"), true, aws.String("202509010000"), false},
		{"非法位数报错", aws.String("202509"), false, aws.String("202509"), true},
		{"去空格后补位", aws.String(" 20250901 "), true, aws.String("202509010000"), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := normalizeBillTime(c.input, c.start)
			if (err != nil) != c.wantErr {
				t.Fatalf("normalizeBillTime(%q, %v) err = %v, wantErr %v", aws.ToString(c.input), c.start, err, c.wantErr)
			}
			if c.want == nil {
				if got != nil {
					t.Fatalf("normalizeBillTime(%q) = %q, want nil", aws.ToString(c.input), aws.ToString(got))
				}
				return
			}
			if aws.ToString(got) != aws.ToString(c.want) {
				t.Errorf("normalizeBillTime(%q, %v) = %q, want %q", aws.ToString(c.input), c.start, aws.ToString(got), aws.ToString(c.want))
			}
		})
	}
}
