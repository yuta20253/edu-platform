package service

// PasswordHasher はパスワードのハッシュ化と照合を行います。実装は infrastructure/security にあります。
// 利用側（domain/service）で定義します（コーディング規約「7. インターフェース」）。
type PasswordHasher interface {
	Hash(raw string) (string, error)
	Verify(hash, raw string) (bool, error)
}
