package valueobject_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

func TestNewRawPassword(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantErr bool
	}{
		{name: "入力があれば生成できる", raw: "password"},
		{name: "6文字未満でも生成できる（文字数は検証しない）", raw: "abc"},
		{name: "129文字でも生成できる（文字数は検証しない）", raw: strings.Repeat("a", 129)},
		{name: "未入力はエラーになる", raw: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := valueobject.NewRawPassword(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewRawPassword(%q) error = %v, wantErr %v", tt.raw, err, tt.wantErr)
			}

			if err == nil && got.Reveal() != tt.raw {
				t.Errorf("Reveal() = %q, want %q", got.Reveal(), tt.raw)
			}
		})
	}
}

func TestRawPassword_ValidateLength(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantErr error
	}{
		{name: "6文字ちょうどは通る", raw: "abcdef"},
		{name: "128文字ちょうどは通る", raw: strings.Repeat("a", 128)},
		{name: "5文字は短すぎる", raw: "abcde", wantErr: errors.ErrPasswordTooShort},
		{name: "129文字は長すぎる", raw: strings.Repeat("a", 129), wantErr: errors.ErrPasswordTooLong},
		{name: "全角6文字は通る（文字数で数える）", raw: "あいうえおか"},
		{name: "全角129文字は長すぎる", raw: strings.Repeat("あ", 129), wantErr: errors.ErrPasswordTooLong},
		{name: "全角5文字は短すぎる（バイト数ではない）", raw: "あいうえお",
			wantErr: errors.ErrPasswordTooShort},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := valueobject.NewRawPassword(tt.raw)
			if err != nil {
				t.Fatalf("NewRawPassword() error = %v", err)
			}

			got := p.ValidateLength()
			if got != tt.wantErr {
				t.Errorf("ValidateLength() = %v, want %v", got, tt.wantErr)
			}
		})
	}
}

func TestRawPassword_Matches(t *testing.T) {
	tests := []struct {
		name         string
		password     string
		confirmation string
		want         bool
	}{
		{name: "同じ値なら一致する", password: "secret1", confirmation: "secret1", want: true},
		{name: "異なる値なら一致しない", password: "secret1", confirmation: "secret2", want: false},
		{name: "大文字小文字は区別される", password: "secret1", confirmation: "Secret1", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := valueobject.NewRawPassword(tt.password)
			c, _ := valueobject.NewRawPassword(tt.confirmation)

			if got := p.Matches(c); got != tt.want {
				t.Errorf("Matches() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRawPassword_DoesNotLeakPlaintextWhenFormatted(t *testing.T) {
	const secret = "s3cret-passw0rd"

	password, err := valueobject.NewRawPassword(secret)
	if err != nil {
		t.Fatalf("NewRawPassword() error = %v", err)
	}

	type command struct {
		Email    string
		Password valueobject.RawPassword
	}

	var logged bytes.Buffer
	slog.New(slog.NewTextHandler(&logged, nil)).Info("login", slog.Any("password", password),
		slog.Any("cmd", command{Email: "user@example.com", Password: password}))

	outputs := map[string]string{
		"%v":         fmt.Sprintf("%v", password),
		"%s":         fmt.Sprintf("[%s]", password),
		"%+v":        fmt.Sprintf("%+v", password),
		"%#v":        fmt.Sprintf("%#v", password),
		"構造体の%+v":    fmt.Sprintf("%+v", command{Email: "user@example.com", Password: password}),
		"slog（テキスト）": logged.String(),
	}

	for name, got := range outputs {
		if strings.Contains(got, secret) {
			t.Errorf("%s の出力に平文が含まれています: %q", name, got)
		}
	}
}

func TestRawPassword_RevealReturnsPlaintext(t *testing.T) {
	password, err := valueobject.NewRawPassword("plain-text")
	if err != nil {
		t.Fatalf("NewRawPassword() error = %v", err)
	}

	if got := password.Reveal(); got != "plain-text" {
		t.Errorf("Reveal() = %q, want %q", got, "plain-text")
	}
}
