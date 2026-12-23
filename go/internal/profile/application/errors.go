package application

import "errors"

// 入力の検証で返すエラーです。メッセージは、Rails現行の full_messages と同じです。
var (
	ErrNameBlank          = errors.New("氏名を入力してください")
	ErrNameKanaBlank      = errors.New("氏名カナを入力してください")
	ErrInvalidNameKana    = errors.New("氏名カナはカタカナで入力してください")
	ErrInvalidPhoneNumber = errors.New("電話番号が不正です")
	ErrInvalidGender      = errors.New("性別は一覧にありません")
	ErrAddressNotFound    = errors.New("住所が不正です。")
	ErrBirthdayInFuture   = errors.New("生年月日は未来日付にできません。")
	// ErrNameKanaTooLong は、氏名カナが nameKanaMaxLength 文字を超えたときのエラーです。
	ErrNameKanaTooLong = errors.New("氏名カナは100文字以内で入力してください")
	// ErrHighSchoolBlank は、教員・生徒で高校が未設定のときのエラーです。
	ErrHighSchoolBlank = errors.New("高校を入力してください")
	// ErrGradeBlank は、生徒で学年が未設定のときのエラーです。
	ErrGradeBlank = errors.New("学年を入力してください")
	// ErrSchoolClassGradeMismatch は、学級の学年とユーザーの学年が異なるときのエラーです。
	ErrSchoolClassGradeMismatch = errors.New("学級の学年が一致しません")
)
