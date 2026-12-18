package valueobject_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

func TestNewStudentNumber(t *testing.T) {
	tests := []struct {
		name       string
		raw        string
		wantSchool string
		wantErr    bool
	}{
		{name: "学校コード-コード本体の形式なら生成できる", raw: "ABC123-XYZ789", wantSchool: "ABC123"},
		{name: "英大文字のみでも生成できる", raw: "ABC-XYZ", wantSchool: "ABC"},
		{name: "数字のみでも生成できる", raw: "123-456", wantSchool: "123"},
		{name: "空文字はエラーになる", raw: "", wantErr: true},
		{name: "ハイフンが無いとエラーになる", raw: "ABC123", wantErr: true},
		{name: "ハイフンが2つ以上あるとエラーになる", raw: "ABC-123-XYZ", wantErr: true},
		{name: "学校コードが空だとエラーになる", raw: "-XYZ", wantErr: true},
		{name: "コード本体が空だとエラーになる", raw: "ABC-", wantErr: true},
		{name: "英小文字を含むとエラーになる", raw: "abc-XYZ", wantErr: true},
		{name: "記号を含むとエラーになる", raw: "AB_C-XYZ", wantErr: true},
		{name: "全角文字を含むとエラーになる", raw: "ＡＢＣ-XYZ", wantErr: true},
		{name: "空白を含むとエラーになる", raw: "ABC -XYZ", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := valueobject.NewStudentNumber(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("NewStudentNumber(%q) error = nil, want error", tt.raw)
				}

				return
			}

			if err != nil {
				t.Fatalf("NewStudentNumber(%q) error = %v, want nil", tt.raw, err)
			}

			if got.String() != tt.raw {
				t.Errorf("String() = %q, want %q", got.String(), tt.raw)
			}

			if got.SchoolCode() != tt.wantSchool {
				t.Errorf("SchoolCode() = %q, want %q", got.SchoolCode(), tt.wantSchool)
			}
		})
	}
}

func TestStudentNumber_MatchesSchoolCode(t *testing.T) {
	sn, err := valueobject.NewStudentNumber("ABC123-XYZ789")
	if err != nil {
		t.Fatalf("NewStudentNumber() error = %v", err)
	}

	tests := []struct {
		name       string
		schoolCode string
		want       bool
	}{
		{name: "学校コードが一致する", schoolCode: "ABC123", want: true},
		{name: "学校コードが一致しない", schoolCode: "ABC124", want: false},
		{name: "空文字は一致しない", schoolCode: "", want: false},
		{name: "コード本体とは一致しない", schoolCode: "XYZ789", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sn.MatchesSchoolCode(tt.schoolCode); got != tt.want {
				t.Errorf("MatchesSchoolCode(%q) = %v, want %v", tt.schoolCode, got, tt.want)
			}
		})
	}
}
