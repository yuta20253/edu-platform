package valueobject_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/valueobject"
)

func TestNewAccountLinkResult(t *testing.T) {
	tests := []struct {
		name        string
		raw         string
		wantSuccess bool
		wantErr     bool
	}{
		{name: "success", raw: "success", wantSuccess: true},
		{name: "failed", raw: "failed"},
		{name: "空文字", raw: "", wantErr: true},
		{name: "大文字", raw: "SUCCESS", wantErr: true},
		{name: "定義の無い値", raw: "pending", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := valueobject.NewAccountLinkResult(tt.raw)

			if tt.wantErr {
				if err == nil {
					t.Errorf("error = nil, want error")
				}

				return
			}
			if err != nil || got.String() != tt.raw || got.IsSuccess() != tt.wantSuccess {
				t.Errorf("NewAccountLinkResult(%q) = %q, %v", tt.raw, got.String(), err)
			}
		})
	}

	t.Run("成功と失敗の生成", func(t *testing.T) {
		success := valueobject.NewAccountLinkResultSuccess()
		failed := valueobject.NewAccountLinkResultFailed()

		if success.String() != "success" || !success.IsSuccess() {
			t.Errorf("NewAccountLinkResultSuccess() = %q", success.String())
		}
		if failed.String() != "failed" || failed.IsSuccess() {
			t.Errorf("NewAccountLinkResultFailed() = %q", failed.String())
		}
	})
}
