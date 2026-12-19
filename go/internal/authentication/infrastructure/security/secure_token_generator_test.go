package security

import (
	"bytes"
	"errors"
	"io"
	"regexp"
	"testing"
)

var uuidV4Pattern = regexp.MustCompile(
	`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`,
)

type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }

func TestSecureTokenGenerator_Generate(t *testing.T) {
	t.Run("UUID v4形式", testGenerateUUIDv4Format)
	t.Run("バージョンとバリアントのビットが設定される", testGenerateSetsVersionAndVariantBits)
	t.Run("2回呼ぶと異なる値", testGenerateDiffersEachCall)
	t.Run("乱数源の失敗はエラーを返す", testGenerateRandomSourceFailure)
}

// UUID v4形式
func testGenerateUUIDv4Format(t *testing.T) {
	g := NewSecureTokenGenerator()

	for range 100 {
		got, err := g.Generate()
		if err != nil {
			t.Fatalf("Generate() error = %v", err)
		}
		if !uuidV4Pattern.MatchString(got) {
			t.Fatalf("Generate() = %q, want UUID v4形式", got)
		}
	}
}

// バージョンとバリアントのビットが設定される
func testGenerateSetsVersionAndVariantBits(t *testing.T) {
	tests := []struct {
		name   string
		random byte
		want   string
	}{
		{"すべて0のバイト列", 0x00, "00000000-0000-4000-8000-000000000000"},
		{"すべて1のバイト列", 0xff, "ffffffff-ffff-4fff-bfff-ffffffffffff"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewSecureTokenGenerator()
			g.random = bytes.NewReader(bytes.Repeat([]byte{tt.random}, 16))

			got, err := g.Generate()
			if err != nil {
				t.Fatalf("Generate() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Generate() = %q, want %q", got, tt.want)
			}
		})
	}
}

// 2回呼ぶと異なる値
func testGenerateDiffersEachCall(t *testing.T) {
	g := NewSecureTokenGenerator()

	first, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	second, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	if first == second {
		t.Errorf("Generate() = %q が2回続けて同じ値", first)
	}
}

// 乱数源の失敗はエラーを返す
func testGenerateRandomSourceFailure(t *testing.T) {
	boom := errors.New("boom")

	tests := []struct {
		name   string
		random io.Reader
	}{
		{"読み取りの失敗", failingReader{err: boom}},
		{"16バイトに満たない", bytes.NewReader(make([]byte, 8))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewSecureTokenGenerator()
			g.random = tt.random

			got, err := g.Generate()
			if err == nil {
				t.Fatalf("Generate() = %q, want エラー", got)
			}
			if got != "" {
				t.Errorf("Generate() = %q, want エラー時は空文字", got)
			}
		})
	}
}
