package valueobject_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

func TestNewEmail(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "正しい形式なら生成できる", raw: "user@example.com", want: "user@example.com"},
		{name: "前後の空白が取り除かれる", raw: "  user@example.com\t", want: "user@example.com"},
		{name: "小文字に統一される", raw: "User@Example.COM", want: "user@example.com"},
		{name: "空文字はエラーになる", raw: "", wantErr: true},
		{name: "空白のみはエラーになる", raw: "   ", wantErr: true},
		{name: "@を含まないとエラーになる", raw: "user.example.com", wantErr: true},
		{name: "途中に空白を含むとエラーになる", raw: "us er@example.com", wantErr: true},
		{name: "@のみはエラーになる", raw: "@", wantErr: true},
		{name: "@の前が空だとエラーになる", raw: "@example.com", wantErr: true},
		{name: "@の後ろが空だとエラーになる", raw: "user@", wantErr: true},
		{name: "@が連続するとエラーになる", raw: "user@@example.com", wantErr: true},
		{name: "@が複数あるとエラーになる", raw: "user@example@com", wantErr: true},
		{name: "途中に改行を含むとエラーになる", raw: "us\ner@example.com", wantErr: true},
		{name: "途中に垂直タブを含むとエラーになる", raw: "us\ver@example.com", wantErr: true},
		{name: "途中に改ページを含むとエラーになる", raw: "us\fer@example.com", wantErr: true},
		// Ruby の \s は ASCII の空白だけにマッチするため、Rails（Devise）はこれらを有効なメールアドレスとして扱う
		{name: "途中のNBSPは空白とみなさない", raw: "us\u00a0er@example.com", want: "us\u00a0er@example.com"},
		{
			name: "前後のNBSPは取り除かない", raw: "\u00a0user@example.com\u00a0",
			want: "\u00a0user@example.com\u00a0",
		},
		{name: "全角空白は空白とみなさない", raw: "user\u3000@example.com", want: "user\u3000@example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := valueobject.NewEmail(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("NewEmail(%q) error = nil, want error", tt.raw)
				}

				return
			}

			if err != nil {
				t.Fatalf("NewEmail(%q) error = %v, want nil", tt.raw, err)
			}

			if got.String() != tt.want {
				t.Errorf("String() = %q, want %q", got.String(), tt.want)
			}
		})
	}
}
