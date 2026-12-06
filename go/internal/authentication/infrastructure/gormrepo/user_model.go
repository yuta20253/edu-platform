// Package gormrepo は authentication Context が所有する users・user_roles のGORM実装を提供します。
package gormrepo

import "time"

// UserModel は users テーブルの1行です（既存の users テーブルのカラムに合わせます）。
// 本Contextは users の削除操作を持たず、他の経路で論理削除された行も参照するため、
// DeletedAt は gorm.DeletedAt ではなく *time.Time とします（Gorm規約「0. 本プロジェクトでの採用方針」）。
type UserModel struct {
	ID                  uint       `gorm:"primaryKey;type:bigint"`
	Email               string     `gorm:"size:255;not null;uniqueIndex:index_users_on_email"`
	EncryptedPassword   string     `gorm:"size:255;not null"`
	ResetPasswordToken  *string    `gorm:"size:255;uniqueIndex:index_users_on_reset_password_token"`
	ResetPasswordSentAt *time.Time `gorm:"type:datetime(6)"`
	RememberCreatedAt   *time.Time `gorm:"type:datetime(6)"`
	Name                *string    `gorm:"size:100"`
	NameKana            *string    `gorm:"size:100"`
	UserRoleID          *uint      `gorm:"type:bigint"`

	JTI string `gorm:"column:jti;size:255;not null;uniqueIndex:index_users_on_jti"`

	DeletedAt             *time.Time `gorm:"type:datetime(6)"`
	HighSchoolID          *uint      `gorm:"type:bigint"`
	AddressID             *uint      `gorm:"type:bigint"`
	GradeID               *uint      `gorm:"type:bigint"`
	PasswordResetRequired bool       `gorm:"not null;default:false"`
	ActivatedAt           *time.Time `gorm:"type:datetime(6)"`
	SchoolClassID         *uint      `gorm:"type:bigint"`
	StudentNumber         *string    `gorm:"size:255;uniqueIndex:index_users_on_student_number"`
	CreatedAt             time.Time  `gorm:"type:datetime(6);not null"`
	UpdatedAt             time.Time  `gorm:"type:datetime(6);not null"`
}

// TableName はテーブル名を返します。構造体名から導かれる user_models ではなく users を指します。
func (UserModel) TableName() string { return "users" }

// UserRoleModel は user_roles テーブルの1行です。
// Name は役割を表す整数（admin=0 / student=1 / teacher=2 / guardian=3）です。
// 0（admin）を作成できるよう、スキーマのデフォルト値はタグに書きません（本Contextは読み取りのみ）。
type UserRoleModel struct {
	ID        uint      `gorm:"primaryKey;type:bigint"`
	Name      int32     `gorm:"not null;uniqueIndex:index_user_roles_on_name"`
	CreatedAt time.Time `gorm:"type:datetime(6);not null"`
	UpdatedAt time.Time `gorm:"type:datetime(6);not null"`
}

// TableName はテーブル名を返します。
func (UserRoleModel) TableName() string { return "user_roles" }
