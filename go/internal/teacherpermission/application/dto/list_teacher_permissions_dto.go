package dto

import "github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"

// ListTeacherPermissionsQuery は、同校の教員の権限一覧の取得の入力です。
type ListTeacherPermissionsQuery struct {
	RequestingTeacher RequestingTeacher
	// Page が1未満の場合は1ページ目として扱います。
	Page    int
	PerPage int
}

// ListTeacherPermissionsResult は、同校の教員の権限一覧です。
type ListTeacherPermissionsResult struct {
	CurrentUser CurrentUserSummary
	Permissions []TeacherPermissionSummary
	CurrentPage int
	TotalPages  int
	TotalCount  int
	PerPage     int
}

// CurrentUserSummary は、操作者自身の情報です。
type CurrentUserSummary struct {
	ID       uint
	Name     string
	NameKana string
	// Grade は学年が未設定の場合、または見つからない場合はnilです。
	Grade *application.GradeSummary
	// Permission は権限レコードが無ければnilです。版は出力しないため、LockVersion は使いません。
	Permission *PermissionSummary
}
