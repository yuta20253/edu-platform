package service

// PasswordHasher はパスワードのハッシュ化と照合を行います。実装は infrastructure/security にあります。
// 利用側（domain/service）で定義します（コーディング規約「7. インターフェース」）。
type PasswordHasher interface {
	// Hash は、平文のパスワードをハッシュ化します。
	//
	// 引数:
	//   - raw: 平文のパスワード
	//
	// 戻り値:
	//   - string: ハッシュ
	//   - error: 失敗の内容
	Hash(raw string) (string, error)
	// Verify は、ハッシュと平文を照合します。
	//
	// 引数:
	//   - hash: ハッシュ
	//   - raw: 平文のパスワード
	//
	// 戻り値:
	//   - bool: 一致すれば真
	//   - error: 失敗の内容
	Verify(hash, raw string) (bool, error)
}
