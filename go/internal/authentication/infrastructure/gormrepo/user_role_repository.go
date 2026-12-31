package gormrepo

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// user_roles.name の整数です。guardian（3）は対象外のため定義しません。
const (
	roleNumberAdmin   int32 = 0
	roleNumberStudent int32 = 1
	roleNumberTeacher int32 = 2
)

// roleNumber は、ロール名から user_roles.name の整数を返します。
//
// 引数:
//   - name: ロール名
//
// 戻り値:
//   - int32: 整数
//   - bool: 対象外のロール名は偽
func roleNumber(name string) (number int32, ok bool) {
	switch name {
	case "admin":
		return roleNumberAdmin, true
	case "student":
		return roleNumberStudent, true
	case "teacher":
		return roleNumberTeacher, true
	default:
		return 0, false
	}
}

// roleName は、user_roles.name の整数からロール名を返します。
//
// 引数:
//   - number: user_roles.name の整数
//
// 戻り値:
//   - string: ロール名
//   - bool: 対象外の整数は偽
func roleName(number int32) (name string, ok bool) {
	switch number {
	case roleNumberAdmin:
		return "admin", true
	case roleNumberStudent:
		return "student", true
	case roleNumberTeacher:
		return "teacher", true
	default:
		return "", false
	}
}

type userRoleRepository struct {
	db *gorm.DB
}

// NewUserRoleRepository は user_roles を読む UserRoleRepository を返します。
func NewUserRoleRepository(db *gorm.DB) repository.UserRoleRepository {
	return &userRoleRepository{db: db}
}

// FindByName は、ロール名からIDを返します。
//
// 概要:
// student・teacher・admin 以外は found が偽です。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - name: ロール名
//
// 戻り値:
//   - uint: ID
//   - bool: 該当が無ければ偽
//   - error: 失敗の内容
func (r *userRoleRepository) FindByName(ctx context.Context, name string) (uint, bool, error) {
	number, ok := roleNumber(name)
	if !ok {
		return 0, false, nil
	}

	var model UserRoleModel

	err := gormtx.DBFromContext(ctx, r.db).Where("name = ?", number).Take(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("ロールの検索に失敗しました: %w", err)
	}

	return model.ID, true, nil
}

// FindByID は、IDからロール名を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: ロールの識別子
//
// 戻り値:
//   - string: ロール名
//   - bool: 存在しない場合と、student・teacher・admin 以外は偽
//   - error: 失敗の内容
func (r *userRoleRepository) FindByID(ctx context.Context, id uint) (string, bool, error) {
	var model UserRoleModel

	err := gormtx.DBFromContext(ctx, r.db).Where("id = ?", id).Take(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("ロールの検索に失敗しました: %w", err)
	}

	name, ok := roleName(model.Name)

	return name, ok, nil
}
