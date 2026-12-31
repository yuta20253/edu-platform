package security

import (
	"crypto/rand"
	"fmt"
	"io"
)

// uuidBytes は UUID のバイト数です。
const uuidBytes = 16

// SecureTokenGenerator は、暗号論的な乱数から UUID v4 形式の文字列を生成します。
// セッション識別子（jti）や、リセットトークンの生の値に使います。
type SecureTokenGenerator struct {
	// random は乱数源です。本番では crypto/rand、テストでは差し替えます。
	random io.Reader
}

// NewSecureTokenGenerator は crypto/rand を乱数源とする SecureTokenGenerator を返します。
func NewSecureTokenGenerator() *SecureTokenGenerator {
	return &SecureTokenGenerator{random: rand.Reader}
}

// Generate は、UUID v4 形式（8-4-4-4-12 桁の16進数、小文字）の文字列を返します。
//
// 戻り値:
//   - string: トークン
//   - error: 失敗の内容
//
// エラー:
//   - 乱数の取得のエラー: 乱数源から読み取れない
func (g *SecureTokenGenerator) Generate() (string, error) {
	var b [uuidBytes]byte
	if _, err := io.ReadFull(g.random, b[:]); err != nil {
		return "", fmt.Errorf("乱数の取得に失敗しました: %w", err)
	}

	b[6] = b[6]&0x0f | 0x40 // バージョン4
	b[8] = b[8]&0x3f | 0x80 // バリアント（RFC 4122）

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
