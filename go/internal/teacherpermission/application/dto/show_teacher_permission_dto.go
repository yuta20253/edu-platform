// Package dto は teacher-permission Context のUseCaseの入出力を定義します。
package dto

// RequestingTeacher は、リクエストした教師です。所属校は持たず、UseCaseが解決します。
type RequestingTeacher struct {
	// TeacherID は current user のアカウントIDです。
	TeacherID uint
}

// ShowTeacherPermissionQuery は、指定した教員の権限詳細の取得の入力です。
type ShowTeacherPermissionQuery struct {
	RequestingTeacher RequestingTeacher
	TeacherID         uint
}

// ShowTeacherPermissionResult は、指定した教員の権限詳細です。
type ShowTeacherPermissionResult struct {
	Permission TeacherPermissionSummary
}

// TeacherPermissionSummary は、教員1人の権限の出力です。一覧・詳細・更新で共通です。
type TeacherPermissionSummary struct {
	TeacherID       uint
	TeacherName     string
	TeacherNameKana string
	// Permission は権限レコードが無い教員ではnilです。
	Permission *PermissionSummary
}

// PermissionSummary は、権限レコードの内容です。
type PermissionSummary struct {
	ID                  uint
	GradeScope          string // own_grade / all_grades
	ManageOtherTeachers bool
	// LockVersion は、更新リクエストが送り返す版です。
	LockVersion int
}
