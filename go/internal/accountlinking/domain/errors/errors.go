// Package errors は account-linking Context の Domain Error（センチネルエラー）を定義します。
package errors

import "errors"

// Domain Error。HTTPステータス・ログレベルは持たず、UseCaseが AppError へ変換します。
var (
	// ErrInvalidStudentNumberFormat は、生徒番号の書式が不正（未指定を含む）であることを表します。
	ErrInvalidStudentNumberFormat = errors.New("不正な生徒番号です")
	// ErrMergeCandidateNotFound は、生徒番号に一致するアカウントが無いことを表します。
	// 存在の有無を推測されないよう、利用開始済みの場合も含む文言にしています。
	ErrMergeCandidateNotFound = errors.New(
		"見つからないか、すでに使用されています。心当たりがある場合は学校へお問い合わせください")
	// ErrAlreadyLinked は、操作者が既に生徒番号を持つことを表します。
	ErrAlreadyLinked = errors.New("既に紐付けられています")
	// ErrAlreadyUsed は、統合対象が利用開始済みであることを表します。
	ErrAlreadyUsed = errors.New("既に利用されているアカウントです")
	// ErrDifferentSchool は、統合対象の所属高校が操作者と異なることを表します。
	ErrDifferentSchool = errors.New("生徒コードが正しくありません")
	// ErrHasUsageData は、統合対象に利用データがあることを表します。
	ErrHasUsageData = errors.New("統合できません")
	// ErrNameBlank は、氏名が空であることを表します。
	ErrNameBlank = errors.New("名前を入力してください")
	// ErrNameKanaBlank は、氏名カナが空であることを表します。
	ErrNameKanaBlank = errors.New("氏名カナを入力してください")
	// ErrNameKanaTooLong は、氏名カナが長すぎることを表します。
	ErrNameKanaTooLong = errors.New("氏名カナは100文字以内で入力してください")
	// ErrUserRoleBlank は、ロールが未設定であることを表します。
	ErrUserRoleBlank = errors.New("ロールを入力してください")
	// ErrHighSchoolBlank は、高校が未設定であることを表します。
	ErrHighSchoolBlank = errors.New("高校を入力してください")
	// ErrGradeBlank は、学年が未設定であることを表します。
	ErrGradeBlank = errors.New("学年を入力してください")
	// ErrSchoolClassGradeMismatch は、クラスの学年が学年と一致しないことを表します。
	ErrSchoolClassGradeMismatch = errors.New("学級の学年が一致しません")
)
