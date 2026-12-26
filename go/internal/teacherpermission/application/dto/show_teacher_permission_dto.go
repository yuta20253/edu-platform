package dto

// ShowTeacherPermissionQuery は、指定した教員の権限詳細の取得の入力です。
type ShowTeacherPermissionQuery struct {
	RequestingTeacher RequestingTeacher
	TeacherID         uint
}

// ShowTeacherPermissionResult は、指定した教員の権限詳細です。
type ShowTeacherPermissionResult struct {
	Permission TeacherPermissionSummary
}
