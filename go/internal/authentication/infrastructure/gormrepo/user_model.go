// Package gormrepo は authentication Context が所有する users・user_roles のGORM実装を提供します。
package gormrepo

import "time"

// UserModel は users テーブルの1行です（既存の users テーブルのうち、認証が使う列）。
// 本Contextは users の削除操作を持たず、他の経路で論理削除された行も参照するため、
// DeletedAt は gorm.DeletedAt ではなく *time.Time とし、除外が必要なクエリで
// deleted_at IS NULL を明示します。
type UserModel struct {
	ID                    uint       `gorm:"primaryKey"`
	Email                 string     `gorm:"column:email"`
	EncryptedPassword     string     `gorm:"column:encrypted_password"`
	ResetPasswordToken    *string    `gorm:"column:reset_password_token"`
	ResetPasswordSentAt   *time.Time `gorm:"column:reset_password_sent_at"`
	Name                  *string    `gorm:"column:name"`
	NameKana              *string    `gorm:"column:name_kana"`
	UserRoleID            *uint      `gorm:"column:user_role_id"`
	JTI                   string     `gorm:"column:jti"`
	DeletedAt             *time.Time `gorm:"column:deleted_at"`
	HighSchoolID          *uint      `gorm:"column:high_school_id"`
	GradeID               *uint      `gorm:"column:grade_id"`
	PasswordResetRequired bool       `gorm:"column:password_reset_required"`
	ActivatedAt           *time.Time `gorm:"column:activated_at"`
	StudentNumber         *string    `gorm:"column:student_number"`
	CreatedAt             time.Time  `gorm:"column:created_at"`
	UpdatedAt             time.Time  `gorm:"column:updated_at"`
}

// TableName は、構造体名から導かれる user_models ではなく users を指します。
func (UserModel) TableName() string { return "users" }

// UserRoleModel は user_roles テーブルの1行です。
// Name は役割を表す整数（admin=0・student=1・teacher=2・guardian=3）です。
type UserRoleModel struct {
	ID   uint  `gorm:"primaryKey"`
	Name int32 `gorm:"column:name"`
}

// TableName は、user_roles を指します。
func (UserRoleModel) TableName() string { return "user_roles" }
