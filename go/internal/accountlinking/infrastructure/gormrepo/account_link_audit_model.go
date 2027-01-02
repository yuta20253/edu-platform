// Package gormrepo は account-linking Context の Repository のGORM実装を提供します。
package gormrepo

import "time"

// AccountLinkAuditModel は account_link_audits テーブルの1行です。
type AccountLinkAuditModel struct {
	ID            uint      `gorm:"primaryKey"`
	UserID        uint      `gorm:"column:user_id"`
	MergedUserID  uint      `gorm:"column:merged_user_id"`
	StudentNumber string    `gorm:"column:student_number"`
	HighSchoolID  uint      `gorm:"column:high_school_id"`
	GradeID       uint      `gorm:"column:grade_id"`
	SchoolClassID *uint     `gorm:"column:school_class_id"`
	Result        string    `gorm:"column:result"`
	CreatedAt     time.Time `gorm:"column:created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
}

// TableName は、構造体名から導かれる名前ではなく account_link_audits を指します。
func (AccountLinkAuditModel) TableName() string { return "account_link_audits" }
