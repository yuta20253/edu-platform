// Package request は teacher-permission Context のリクエストの型を定義します。
package request

// UpdateTeacherPermissionRequest は、権限更新のリクエストボディです。
// teacher_permission キーが無い場合は、Handlerが400にするため binding を付けません。
type UpdateTeacherPermissionRequest struct {
	TeacherPermission *UpdateTeacherPermissionBody `json:"teacher_permission"`
}

// UpdateTeacherPermissionBody は、teacher_permission キーの中身です。
type UpdateTeacherPermissionBody struct {
	GradeScope string `json:"grade_scope" binding:"required"`
	// ManageOtherTeachers は、未送信と false を区別するためポインタにします。
	ManageOtherTeachers *bool `json:"manage_other_teachers" binding:"required"`
	// LockVersion は、binding を付けません。未送信（nil）はUseCaseが、権限判定の後に422にします。
	LockVersion *int `json:"lock_version"`
}
