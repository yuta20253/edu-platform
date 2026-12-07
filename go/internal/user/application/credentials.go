package application

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/shared/password"
)

// temporaryPasswordBytes は仮パスワードの乱数のバイト数です（128bit。16バイトの乱数をhexにした値を仮パスワードにします）。
const temporaryPasswordBytes = 16

// credentials は作成時に設定する仮パスワードのハッシュと jti です。
type credentials struct {
	encryptedPassword string
	jti               string
}

// newCredentials は仮パスワード（128bitの乱数）を発行してハッシュ化し、jti（UUID v4）を生成します。
func newCredentials() (credentials, error) {
	raw := make([]byte, temporaryPasswordBytes)
	if _, err := rand.Read(raw); err != nil {
		return credentials{}, apperror.NewInternal(fmt.Errorf("仮パスワードの生成に失敗しました: %w", err))
	}

	hashed, err := password.Hash(hex.EncodeToString(raw))
	if err != nil {
		return credentials{}, apperror.NewInternal(err)
	}

	jti, err := newUUIDv4()
	if err != nil {
		return credentials{}, apperror.NewInternal(err)
	}

	return credentials{encryptedPassword: hashed, jti: jti}, nil
}

// newUUIDv4 はUUID v4の文字列を生成します。
func newUUIDv4() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("jtiの生成に失敗しました: %w", err)
	}

	b[6] = (b[6] & 0x0f) | 0x40 // バージョン4
	b[8] = (b[8] & 0x3f) | 0x80 // バリアント（RFC 4122）

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
