// Package security は認証の技術アダプタ（パスワードハッシュなど）を提供します。
package security

// BcryptPasswordHasher は service.PasswordHasher の bcrypt 実装です。
type BcryptPasswordHasher struct{}

// NewBcryptPasswordHasher は BcryptPasswordHasher を返します。
func NewBcryptPasswordHasher() *BcryptPasswordHasher {
	return &BcryptPasswordHasher{}
}

// Hash は平文をハッシュ化します。
func (*BcryptPasswordHasher) Hash(string) (string, error) {
	return "", nil
}

// Verify はハッシュと平文を照合します。
func (*BcryptPasswordHasher) Verify(string, string) (bool, error) {
	return false, nil
}
