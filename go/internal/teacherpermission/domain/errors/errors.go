// Package errors は teacher-permission Context の Domain Error（センチネルエラー）を定義します。
package errors

import "errors"

// Domain Error。HTTPステータス・ログレベルは持たず、UseCaseが AppError へ変換します。
var (
	// ErrPermissionDenied は、更新者が manage_other_teachers 権限を持たないことを表します。
	ErrPermissionDenied = errors.New("他教員を編集する権限がありません")
	// ErrSelfUpdateNotAllowed は、更新者が更新対象本人であることを表します。
	ErrSelfUpdateNotAllowed = errors.New("自分自身は更新できません")
	// ErrLastActiveTeacherProtected は、更新対象が校内で最後の有効教員であることを表します。
	ErrLastActiveTeacherProtected = errors.New("最後の教員は更新できません")
	// ErrInvalidGradeScope は、grade_scope が own_grade・all_grades のいずれでもないことを表します。
	ErrInvalidGradeScope = errors.New("grade_scopeが不正です")
)
