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
	// FindProfileSummary はprofileが管理する氏名・個人情報・住所・profile_completedを返す。
	FindProfileSummary(ctx context.Context, userID uint) (ProfileSummary, error)
}

// TeacherPermissionReader は teacher-permission が管理する教員の権限設定を参照します。
type TeacherPermissionReader interface {
	// FindTeacherPermission は、教員の権限設定を返す。設定が存在しない場合は(nil, nil)を返す。
	FindTeacherPermission(ctx context.Context, teacherID uint) (*TeacherPermissionSummary, error)
}

// HighSchoolDirectory は master-data が管理する高校を参照します。
type HighSchoolDirectory interface {
	ExistsHighSchool(ctx context.Context, id uint) (bool, error)
	FindHighSchoolByID(ctx context.Context, id uint) (HighSchoolSummary, bool, error)
}

// GradeDirectory は master-data が管理する学年を参照します。
type GradeDirectory interface {
	// ExistsGradeInHighSchool は、指定した学年が指定した高校に属するかを返す。
	ExistsGradeInHighSchool(ctx context.Context, highSchoolID, gradeID uint) (bool, error)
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
