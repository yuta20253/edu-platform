package gormrepo

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// roleNumberGuardian は user_roles.name の guardian の整数です。guardian はログイン等の対象外ですが、
// 「ロールが無い」とは区別するため、属性の読み取りではロール名を返します。
const roleNumberGuardian int32 = 3

type passwordUpdateAttributesRepository struct {
	db *gorm.DB
}

// NewPasswordUpdateAttributesRepository は PasswordUpdateAttributesRepository を返します。
func NewPasswordUpdateAttributesRepository(
	db *gorm.DB,
) repository.PasswordUpdateAttributesRepository {
	return &passwordUpdateAttributesRepository{db: db}
}

// passwordUpdateAttributesRow は、users と参照先を結合した1行です。
type passwordUpdateAttributesRow struct {
	Name               *string
	NameKana           *string
	StudentNumber      *string
	GradeID            *uint
	RoleNumber         *int32
	HighSchoolID       *uint
	SchoolClassGradeID *uint
}

// FindPasswordUpdateAttributes は、アカウントの属性を1回のクエリで読みます。
//
// 概要:
// 高校・学年の有無は、users の外部キーが参照先の存在を保証するため、列が NULL でないかで判断します。
// リセットトークンでの検索に合わせ、退会済みを除外しません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - accountID: アカウントの識別子
//
// 戻り値:
//   - repository.PasswordUpdateAttributes: アカウントの属性
//   - error: 失敗の内容
func (r *passwordUpdateAttributesRepository) FindPasswordUpdateAttributes(
	ctx context.Context,
	accountID uint,
) (repository.PasswordUpdateAttributes, error) {
	var row passwordUpdateAttributesRow

	err := gormtx.DBFromContext(ctx, r.db).Table("users").
		Select("users.name, users.name_kana, users.student_number, users.grade_id, "+
			"users.high_school_id, user_roles.name AS role_number, "+
			"school_classes.grade_id AS school_class_grade_id").
		Joins("LEFT JOIN user_roles ON user_roles.id = users.user_role_id").
		Joins("LEFT JOIN school_classes ON school_classes.id = users.school_class_id").
		Where("users.id = ?", accountID).
		Take(&row).Error
	if err != nil {
		return repository.PasswordUpdateAttributes{},
			fmt.Errorf("ユーザーの属性の取得に失敗しました: %w", err)
	}

	return repository.PasswordUpdateAttributes{
		Name:               stringValue(row.Name),
		NameKana:           stringValue(row.NameKana),
		RoleName:           attributeRoleName(row.RoleNumber),
		HighSchoolExists:   row.HighSchoolID != nil,
		GradeExists:        row.GradeID != nil,
		GradeID:            row.GradeID,
		SchoolClassGradeID: row.SchoolClassGradeID,
		StudentNumber:      row.StudentNumber,
	}, nil
}

// attributeRoleName は、user_roles.name の整数をロール名にします。
//
// 引数:
//   - number: user_roles.name の整数
//
// 戻り値:
//   - *string: ロール名。ロールが無いか、定義の無い整数なら nil
func attributeRoleName(number *int32) *string {
	if number == nil {
		return nil
	}

	if *number == roleNumberGuardian {
		name := "guardian"

		return &name
	}

	name, ok := roleName(*number)
	if !ok {
		return nil
	}

	return &name
}

func stringValue(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
