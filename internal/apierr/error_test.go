package apierr_test

import (
	"testing"

	"github.com/ks3sdklib/aws-sdk-go/internal/apierr"
	"github.com/stretchr/testify/assert"
)

// EC 为空时 Error() 与改动前逐字节一致。
func TestRequestError_ECEmpty_BackwardCompatible(t *testing.T) {
	err := apierr.NewRequestError(apierr.New("Code", "Msg", nil), 404, "req-id", "")
	expected := "Code: Msg\n\tstatus code: 404, request id: [req-id]"
	assert.Equal(t, expected, err.Error())
}

// EC 非空时 Error() 末尾追加 ", ec: xxx"。
func TestRequestError_ECNonEmpty(t *testing.T) {
	err := apierr.NewRequestError(apierr.New("Code", "Msg", nil), 404, "req-id", "0026-00001")
	expected := "Code: Msg\n\tstatus code: 404, ec: 0026-00001, request id: [req-id]"
	assert.Equal(t, expected, err.Error())
}
