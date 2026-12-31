// Package application は teacher-permission Context が他Contextから受け取る参照手段と、
// 他Contextへ渡す型を宣言します。
// ルート直下に置くと、ルートが application 配下を import し、application 配下がルートを
// import する循環になるため、ここに置きます。
package application

import "context"

// UserDirectory は user Context が公開する参照操作のうち、本Contextが利用するものです。
// 教員の有効状態・ロール・所属校は user Context が正として管理します。
type UserDirectory interface {
	// GetUserAttributes は、指定したユーザーの基本属性を取得します。
	//
	// 概要:
	// 無効化済みのユーザーも返り、無効化状態は属性として含まれます。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userIDs: ユーザーの識別子の一覧
	//
	// 戻り値:
	//   - []UserAttributes: ユーザーの基本属性の一覧
	//   - error: 失敗の内容
	GetUserAttributes(ctx context.Context, userIDs []uint) ([]UserAttributes, error)

	// CountActiveTeachers は、除外対象を除いた同校の有効な教員の人数を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - highSchoolID: 高校の識別子
	//   - excludeUserID: 数えないユーザーの識別子
	//
	// 戻り値:
	//   - int: 有効な教員の人数
	//   - error: 失敗の内容
	CountActiveTeachers(ctx context.Context, highSchoolID, excludeUserID uint) (int, error)
}

// GradeDirectory は master-data が管理する学年を参照します。一覧の current_user.grade に使います。
type GradeDirectory interface {
	// FindGradeByID は、指定した学年を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - id: 学年の識別子
	//
	// 戻り値:
	//   - GradeSummary: 学年
	//   - bool: 存在しない場合は偽
	//   - error: 失敗の内容
	FindGradeByID(ctx context.Context, id uint) (grade GradeSummary, found bool, err error)
}

// GradeSummary は master-data から受け取る学年の属性です。
type GradeSummary struct {
	ID          uint
	Year        int
	DisplayName string
}

// UserAttributes は user Context から受け取るユーザーの基本属性です。
type UserAttributes struct {
	UserID       uint
	Name         string
	NameKana     string
	HighSchoolID *uint // 所属校が未設定の場合はnil
	Role         string
	Deactivated  bool // deleted_at が設定されている（無効化済み）
	// GradeID は学年が未設定の場合はnilです。
	// FindGradeRestriction が、own_grade の教員自身の担当学年を返すために使います。
	GradeID *uint
}

// TeacherPermissionView は他Contextへ公開する FindTeacherPermission の戻り値です。
type TeacherPermissionView struct {
	ID                  uint   // teacher_permissions.id
	GradeScope          string // all_grades / own_grade
	ManageOtherTeachers bool
}
