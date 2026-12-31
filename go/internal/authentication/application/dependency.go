// Package application は authentication Context のアプリケーション層です。
//
// 本ファイルは authentication Context が他Contextから受け取る参照手段のインターフェースと、
// 受け渡し用の型を宣言します。ルート直下に置くと、ルートが application/ を import し、
// application/dto が型のためにルートを import する循環になるため、application/ に置きます。
package application

import (
	"context"
	"time"
)

// ProfileReader は profile が管理する氏名・個人情報・住所を参照します。
type ProfileReader interface {
	// FindProfileSummary は、profile が管理するプロフィールの概要を返します。
	//
	// 概要:
	// 氏名・個人情報・住所・profile_completed を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userID: ユーザーの識別子
	//
	// 戻り値:
	//   - ProfileSummary: プロフィールの概要
	//   - error: 失敗の内容
	FindProfileSummary(ctx context.Context, userID uint) (ProfileSummary, error)
}

// TeacherPermissionReader は teacher-permission が管理する教員の権限設定を参照します。
type TeacherPermissionReader interface {
	// FindTeacherPermission は、教員の権限設定を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - teacherID: 教員の識別子
	//
	// 戻り値:
	//   - *TeacherPermissionSummary: 権限設定。設定が存在しない場合は nil
	//   - error: 失敗の内容
	FindTeacherPermission(ctx context.Context, teacherID uint) (*TeacherPermissionSummary, error)
}

// HighSchoolDirectory は master-data が管理する高校を参照します。
type HighSchoolDirectory interface {
	// ExistsHighSchool は、指定した高校が存在するかを返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - id: 高校の識別子
	//
	// 戻り値:
	//   - bool: 存在すれば真
	//   - error: 失敗の内容
	ExistsHighSchool(ctx context.Context, id uint) (bool, error)
	// FindHighSchoolByID は、指定した高校を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - id: 高校の識別子
	//
	// 戻り値:
	//   - HighSchoolSummary: 高校
	//   - bool: 存在しない場合は偽
	//   - error: 失敗の内容
	FindHighSchoolByID(ctx context.Context, id uint) (HighSchoolSummary, bool, error)
}

// GradeDirectory は master-data が管理する学年を参照します。
type GradeDirectory interface {
	// ExistsGradeInHighSchool は、指定した学年が指定した高校に属するかを返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - highSchoolID: 高校の識別子
	//   - gradeID: 学年の識別子
	//
	// 戻り値:
	//   - bool: 属していれば真
	//   - error: 失敗の内容
	ExistsGradeInHighSchool(ctx context.Context, highSchoolID, gradeID uint) (bool, error)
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
	FindGradeByID(ctx context.Context, id uint) (GradeSummary, bool, error)
}

// TeacherPermissionSummary は教員の権限設定です。
type TeacherPermissionSummary struct {
	ID                  uint
	GradeScope          string // all_grades / own_grade
	ManageOtherTeachers bool
}

// ProfileSummary は氏名・個人情報・住所の参照結果です。
type ProfileSummary struct {
	Name             string
	NameKana         string
	PersonalInfoID   *uint // user_personal_infosのid。個人情報が未登録の場合はnil
	PhoneNumber      *string
	Birthday         *time.Time
	Gender           *string
	Address          *AddressView
	ProfileCompleted bool
}

// AddressView は住所の参照結果です。
type AddressView struct {
	ID             uint
	PostalCode     string
	City           string
	Town           *string
	PrefectureID   *uint   // 都道府県が未設定の住所ではnil
	PrefectureName *string // 同上
}

// HighSchoolSummary は高校の参照結果です。
type HighSchoolSummary struct {
	ID   uint
	Name string
	// SchoolCode は、master-dataのSchoolCodeがnilの場合は空文字（空文字は学校コード不一致として扱う）
	SchoolCode string
	CSVManaged bool
}

// GradeSummary は学年の参照結果です。
type GradeSummary struct {
	ID          uint
	Year        int
	DisplayName string
}
