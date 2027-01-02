package valueobject_test

import (
	"errors"
	"testing"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/valueobject"
)

func TestNewStudentNumber(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantErr bool
	}{
		{name: "英大文字と数字のハイフン区切り", raw: "ABC123-XYZ789"},
		{name: "1文字ずつ", raw: "A-1"},
		{name: "空文字", raw: "", wantErr: true},
		{name: "ハイフンなし", raw: "ABC123", wantErr: true},
		{name: "小文字", raw: "abc-123", wantErr: true},
		{name: "前が空", raw: "-123", wantErr: true},
		{name: "後ろが空", raw: "ABC-", wantErr: true},
		{name: "ハイフンが2つ", raw: "A-B-C", wantErr: true},
		{name: "末尾に改行", raw: "ABC-123\n", wantErr: true},
		{name: "前後の空白", raw: " ABC-123 ", wantErr: true},
		{name: "全角文字", raw: "ＡＢＣ-123", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := valueobject.NewStudentNumber(tt.raw)

			if tt.wantErr {
				if !errors.Is(err, domainerrors.ErrInvalidStudentNumberFormat) {
					t.Errorf("error = %v, want ErrInvalidStudentNumberFormat", err)
				}

				return
			}
			if err != nil || got.String() != tt.raw {
				t.Errorf("NewStudentNumber(%q) = %q, %v", tt.raw, got.String(), err)
			}
		})
	}
}
