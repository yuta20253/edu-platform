package gormrepo

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
)

type teacherPermissionRepository struct {
	db *gorm.DB
	// teacherRoleName は、教員を表す user_roles.name の整数です。user Context が定義する値を受け取ります。
	teacherRoleName int32
}

// NewTeacherPermissionRepository は TeacherPermissionRepository を返します。
// teacherRoleName は、教員を表す user_roles.name の整数です。
func NewTeacherPermissionRepository(
	db *gorm.DB,
	teacherRoleName int32,
) repository.TeacherPermissionRepository {
	return &teacherPermissionRepository{db: db, teacherRoleName: teacherRoleName}
}

// activeTeachers は、同校の有効な教員の users を起点に、teacher_permissions を左結合したクエリを返します。
//
// 概要:
// deleted_at の絞り込みはGORMの論理削除に頼らず、明示します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - highSchoolID: 高校の識別子
//
// 戻り値:
//   - *gorm.DB: 組み立てたクエリ
func (r *teacherPermissionRepository) activeTeachers(
	ctx context.Context, highSchoolID uint,
) *gorm.DB {
	return gormtx.DBFromContext(ctx, r.db).Table("users").
		Joins("JOIN user_roles ON user_roles.id = users.user_role_id").
		Joins("LEFT JOIN teacher_permissions ON teacher_permissions.user_id = users.id").
		Where("users.high_school_id = ?", highSchoolID).
		Where("users.deleted_at IS NULL").
		Where("user_roles.name = ?", r.teacherRoleName)
}

// ListBySchool は、同校の有効な教員を name_kana 昇順で返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - highSchoolID: 高校の識別子
//   - page: ページ番号。1未満は1として扱います
//   - perPage: 1ページの件数
//
// 戻り値:
//   - []repository.TeacherPermissionRecord: 指定したページの教員と権限の記録
//   - int: 総件数
//   - error: 失敗の内容
func (r *teacherPermissionRepository) ListBySchool(
	ctx context.Context,
	highSchoolID uint,
	page, perPage int,
) ([]repository.TeacherPermissionRecord, int, error) {
	var total int64
	if err := r.activeTeachers(ctx, highSchoolID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("教員の権限の総件数の取得に失敗しました: %w", err)
	}

	if page < 1 {
		page = 1
	}

	var rows []teacherRow
	err := r.activeTeachers(ctx, highSchoolID).
		Select(teacherRowColumns).
		Order("users.name_kana ASC, users.id ASC").
		Offset((page - 1) * perPage).Limit(perPage).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, fmt.Errorf("教員の権限一覧の取得に失敗しました: %w", err)
	}

	records := make([]repository.TeacherPermissionRecord, 0, len(rows))
	for _, row := range rows {
		record, err := toRecord(row)
		if err != nil {
			return nil, 0, err
		}

		records = append(records, record)
	}

	return records, int(total), nil
}

// FindByTeacherID は、同校の有効な教員を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - highSchoolID: 高校の識別子
//   - teacherID: 教員の識別子
//
// 戻り値:
//   - *repository.TeacherPermissionRecord: 教員と権限の記録。見つからなければ nil
//   - error: 失敗の内容
func (r *teacherPermissionRepository) FindByTeacherID(
	ctx context.Context,
	highSchoolID, teacherID uint,
) (*repository.TeacherPermissionRecord, error) {
	var rows []teacherRow
	err := r.activeTeachers(ctx, highSchoolID).
		Where("users.id = ?", teacherID).
		Select(teacherRowColumns).
		Limit(1).
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("教員の権限の取得に失敗しました: %w", err)
	}

	if len(rows) == 0 {
		return nil, nil
	}

	record, err := toRecord(rows[0])
	if err != nil {
		return nil, err
	}

	return &record, nil
}

// findModel は、teacher_permissions を user_id で1件取得します。
//
// 概要:
// users と結合しないため、所属校・有効性を問いません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - teacherID: 教員の識別子
//
// 戻り値:
//   - *TeacherPermissionModel: 取得した行。無ければ nil
//   - error: 失敗の内容
func (r *teacherPermissionRepository) findModel(
	ctx context.Context,
	teacherID uint,
) (*TeacherPermissionModel, error) {
	var models []TeacherPermissionModel
	err := gormtx.DBFromContext(ctx, r.db).
		Where("user_id = ?", teacherID).
		Limit(1).
		Find(&models).Error
	if err != nil {
		return nil, fmt.Errorf("教員の権限の取得に失敗しました: %w", err)
	}

	if len(models) == 0 {
		return nil, nil
	}

	return &models[0], nil
}
