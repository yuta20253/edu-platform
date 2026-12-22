// Package errors は authentication Context の Domain Error（センチネルエラー）を定義します。
package errors

import "errors"

// Domain Error。HTTPステータス・ログレベルは持たず、UseCaseが AppError へ変換します。
var (
	// ErrInvalidCredentials はメールアドレスまたはパスワードが不一致であることを表します。
	ErrInvalidCredentials = errors.New("メールアドレスまたはパスワードが違います")
	// ErrAccountNotFound は一致するアカウントが無い（退会済みを含む）ことを表します。
	ErrAccountNotFound = errors.New("アカウントが見つかりません")
	// ErrInvalidRole は指定されたロール名が存在しない（guardianを含む）ことを表します。
	ErrInvalidRole = errors.New("無効なユーザーロールです")
	// ErrAccountRoleMissing はアカウントにロールが無いことを表します。
	ErrAccountRoleMissing = errors.New("ロールを入力してください")
	// ErrEmailAlreadyTaken は登録時にメールアドレスが既存ユーザーと重複することを表します。
	ErrEmailAlreadyTaken = errors.New("メールアドレスはすでに存在します")
	// ErrHighSchoolNotFound は指定された高校が実在しないことを表します。
	ErrHighSchoolNotFound = errors.New("学校が見つかりません")
	// ErrGradeNotFound は指定された学年が、選択した高校に属さない（実在しない）ことを表します。
	ErrGradeNotFound = errors.New("学年が見つかりません")
	// ErrRegistrationRequirementNotMet はロール別必須項目の欠如を表します。
	ErrRegistrationRequirementNotMet = errors.New("ロールに必要な項目が入力されていません")
	// ErrPasswordConfirmationMismatch はパスワードと確認用パスワードが一致しないことを表します。
	ErrPasswordConfirmationMismatch = errors.New("パスワード（確認）がパスワードと一致しません")
	// ErrPasswordTooShort はパスワードが6文字未満であることを表します。
	ErrPasswordTooShort = errors.New("パスワードは6文字以上で入力してください")
	// ErrPasswordTooLong はパスワードが128文字超であることを表します。
	ErrPasswordTooLong = errors.New("パスワードは128文字以内で入力してください")
	// ErrResetTokenNotFound はリセットトークンに一致するアカウントが存在しないことを表します。
	ErrResetTokenNotFound = errors.New("リセットトークンが正しくありません")
	// ErrResetTokenExpired はリセットトークンが有効期限切れであることを表します。
	ErrResetTokenExpired = errors.New("リセットトークンの有効期限が切れています")
	// ErrResetTokenNotIssued はリセットトークンが発行されていない状態での消費操作を表します。
	ErrResetTokenNotIssued = errors.New("リセットトークンが発行されていません")
	// ErrProvisionalAccountNotFound は生徒コードに一致する仮アカウントが無いことを表します。
	ErrProvisionalAccountNotFound = errors.New("生徒コードに一致するアカウントが見つかりません")
	// ErrProvisionalAccountAlreadyActivated は生徒コードのアカウントが有効化済みであることを表します。
	ErrProvisionalAccountAlreadyActivated = errors.New("このアカウントは既に有効化されています")
	// ErrStudentNumberSchoolMismatch は生徒コードの学校コードまたは仮アカウントの所属高校が
	// 選択高校と不一致であることを表します。
	ErrStudentNumberSchoolMismatch = errors.New("生徒コードと選択した高校が一致しません")
)
