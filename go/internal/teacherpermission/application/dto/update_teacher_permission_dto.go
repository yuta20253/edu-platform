package dto

// OperatorKind は、更新の操作者の種別です。
type OperatorKind int

// 操作者の種別です。
const (
	OperatorKindTeacher OperatorKind = iota + 1
	OperatorKindAdmin
)

// Operator は、更新の操作者です。所属校は持たず、操作者が教師の場合にUseCaseが解決します。
type Operator struct {
	Kind OperatorKind
	// UserID は操作者のアカウントIDです。
	UserID uint
}

// UpdateTeacherPermissionCommand は、教員の権限の更新の入力です。
type UpdateTeacherPermissionCommand struct {
	Operator            Operator
	TeacherID           uint
	GradeScope          string
	ManageOtherTeachers bool
	// LockVersion は、取得時の版です。必須で、未送信（nil）の場合はUseCaseが拒否します。
	LockVersion *int
	// RequestError は、本文の形の誤り（teacher_permission キーの欠落など）です。
	// 権限判定の後、lock_version の確認の位置で返します（Rails現行の params.expect の位置）。
	RequestError error
	// FieldError は、grade_scope・manage_other_teachers の形の誤り（欠落・型違い）です。
	// 自己更新・最後の教員の判定の後に返します（Rails現行のフォームの検証の位置）。
	FieldError error
}

// UpdateTeacherPermissionResult は、更新後の権限です。LockVersion は更新後の値です。
type UpdateTeacherPermissionResult struct {
	Permission TeacherPermissionSummary
}
