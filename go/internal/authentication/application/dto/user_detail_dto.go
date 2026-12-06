// Package dto は authentication Context のUseCaseの入出力（Command・Query・Result）を定義します。
package dto

import "github.com/yuta20253/edu-platform/go/internal/authentication/application"

// UserDetail はログイン・登録・GET /api/v1/me が返すユーザー情報一式です。
type UserDetail struct {
	AccountID uint
	Email     string
	RoleID    uint
	RoleName  string
	// AccountLinked は生徒のみ account.StudentNumber != nil。生徒以外は nil です。
	AccountLinked *bool
	HighSchool    *application.HighSchoolSummary
	Grade         *application.GradeSummary
	Profile       application.ProfileSummary
	// TeacherPermission は教員のみ。権限設定が無い場合・教員以外は nil です。
	TeacherPermission *application.TeacherPermissionSummary
}
