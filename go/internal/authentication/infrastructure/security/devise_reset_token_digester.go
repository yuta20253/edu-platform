package security

import (
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// Devise が保存するダイジェストと同じ値にするための、鍵の導出の条件です。
// 鍵の導出の SHA1 と反復回数は Rails 現行との互換のためで、変えると発行済みのトークンを照会できません。
const (
	deviseResetTokenSalt = "Devise reset_password_token"
	deviseKeyIterations  = 1 << 16
	deviseKeyLength      = 64
)

// DeviseResetTokenDigester は、Devise と同じ方法でリセットトークンのダイジェストを算出します。
type DeviseResetTokenDigester struct {
	key []byte
}

// NewDeviseResetTokenDigester は、secretKeyBase から鍵を導出して DeviseResetTokenDigester を返します。
// secretKeyBase が Rails の値と違うと、Rails が発行したトークンを照会できません。
func NewDeviseResetTokenDigester(secretKeyBase string) (*DeviseResetTokenDigester, error) {
	key, err := pbkdf2.Key(
		sha1.New, secretKeyBase, []byte(deviseResetTokenSalt), deviseKeyIterations, deviseKeyLength,
	)
	if err != nil {
		return nil, fmt.Errorf("リセットトークン用の鍵の導出に失敗しました: %w", err)
	}

	return &DeviseResetTokenDigester{key: key}, nil
}

// Digest は、rawToken の HMAC-SHA256 を16進小文字で返します。
//
// 引数:
//   - rawToken: トークンの生の値
//
// 戻り値:
//   - string: ダイジェスト
func (d *DeviseResetTokenDigester) Digest(rawToken string) string {
	mac := hmac.New(sha256.New, d.key)
	mac.Write([]byte(rawToken))

	return hex.EncodeToString(mac.Sum(nil))
}
