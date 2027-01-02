package gormrepo

import "time"

// UserModel は users テーブルのうち、アカウント連携が読み書きする列です。
// 統合先の取得と更新は識別子だけで対象を決め、未削除の条件が要るクエリで deleted_at を明示するため、
// DeletedAt は gorm.DeletedAt ではなく *time.Time とします。
type UserModel struct {
	ID                    uint       `gorm:"primaryKey"`
	Name                  *string    `gorm:"column:name"`
	NameKana              *string    `gorm:"column:name_kana"`
	UserRoleID            *uint      `gorm:"column:user_role_id"`
	DeletedAt             *time.Time `gorm:"column:deleted_at"`
	HighSchoolID          *uint      `gorm:"column:high_school_id"`
	GradeID               *uint      `gorm:"column:grade_id"`
	SchoolClassID         *uint      `gorm:"column:school_class_id"`
	PasswordResetRequired bool       `gorm:"column:password_reset_required"`
	StudentNumber         *string    `gorm:"column:student_number"`
	UpdatedAt             time.Time  `gorm:"column:updated_at"`
}

// TableName は、構造体名から導かれる user_models ではなく users を指します。
func (UserModel) TableName() string { return "users" }
