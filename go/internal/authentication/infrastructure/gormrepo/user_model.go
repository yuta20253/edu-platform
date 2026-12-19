// Package gormrepo は authentication Context が所有する users・user_roles のGORM実装を提供します。
package gormrepo

import "time"

// UserModel は users テーブルの1行です。
type UserModel struct {
	ID                    uint `gorm:"primaryKey"`
	Email                 string
	EncryptedPassword     string
	ResetPasswordToken    *string
	ResetPasswordSentAt   *time.Time
	Name                  *string
	NameKana              *string
	UserRoleID            *uint
	JTI                   string `gorm:"column:jti"`
	DeletedAt             *time.Time
	HighSchoolID          *uint
	GradeID               *uint
	PasswordResetRequired bool
	ActivatedAt           *time.Time
	StudentNumber         *string
	CreatedAt             time.Time
	UpdatedAt             time.Time
}
