package gormrepo

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/plugin/optimisticlock"

	"github.com/yuta20253/edu-platform/go/internal/shared/domainerror"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/valueobject"
)

// teacherRoleName は、教員を表す user_roles.name の整数です。
// Railsのenumは admin=0・student=1・teacher=2・guardian=3 です。
const teacherRoleName = 2

// grade_scope 列の整数と、valueobject.GradeScope の文字列の対応です（Railsのenumと一致させる）。
const (
	gradeScopeOwnGrade  = 0
	gradeScopeAllGrades = 1
)

type teacherPermissionRepository struct {
	db *gorm.DB
}

// NewTeacherPermissionRepository は TeacherPermissionRepository を返します。
func NewTeacherPermissionRepository(db *gorm.DB) repository.TeacherPermissionRepository {
	return &teacherPermissionRepository{db: db}
}

// teacherRow は、users を起点に teacher_permissions を左結合した1行です。
// 権限レコードが無い教員では、PermissionID 以降が nil になります。
type teacherRow struct {
	UserID              uint
	Name                *string
	NameKana            *string
	HighSchoolID        uint
	PermissionID        *uint
	GradeScope          *int
	ManageOtherTeachers *bool
	LockVersion         *int
}

const teacherRowColumns = "users.id AS user_id, users.name, users.name_kana, " +
	"users.high_school_id, teacher_permissions.id AS permission_id, " +
	"teacher_permissions.grade_scope, teacher_permissions.manage_other_teachers, " +
	"teacher_permissions.lock_version"

// activeTeachers は、同校の有効な教員の users を起点に、teacher_permissions を左結合したクエリです。
// deleted_at の絞り込みはGORMの論理削除に頼らず、明示します。
func (r *teacherPermissionRepository) activeTeachers(
	ctx context.Context, highSchoolID uint,
) *gorm.DB {
	return gormtx.DBFromContext(ctx, r.db).Table("users").
		Joins("JOIN user_roles ON user_roles.id = users.user_role_id").
		Joins("LEFT JOIN teacher_permissions ON teacher_permissions.user_id = users.id").
		Where("users.high_school_id = ?", highSchoolID).
		Where("users.deleted_at IS NULL").
		Where("user_roles.name = ?", teacherRoleName)
}

// ListBySchool は、同校の有効な教員を name_kana 昇順で返します。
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

// FindByTeacherID は、同校の有効な教員を返します。見つからなければ nil, nil です。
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

// Update は、grade_scope・manage_other_teachers を更新します。
// 列を Select で明示するのは、structの Updates がゼロ値（own_grade=0・false）を更新しないためです。
// lock_version は optimisticlock.Version が WHERE の条件に加え、成功時に1つ進めます。
// Select で列を絞ると進める式まで除かれるため、lock_version も Select に含めます（値は式で上書きされます）。
func (r *teacherPermissionRepository) Update(
	ctx context.Context,
	permission *entity.TeacherPermission,
) error {
	scope, err := toGradeScopeColumn(permission.GradeScope)
	if err != nil {
		return err
	}

	m := TeacherPermissionModel{
		ID:                  permission.ID,
		GradeScope:          scope,
		ManageOtherTeachers: permission.ManageOtherTeachers.CanManage(),
		LockVersion:         optimisticlock.Version{Int64: int64(permission.LockVersion), Valid: true},
	}

	result := gormtx.DBFromContext(ctx, r.db).
		Model(&m).
		Select("grade_scope", "manage_other_teachers", "lock_version").
		Updates(m)
	if result.Error != nil {
		return fmt.Errorf("教員の権限の更新に失敗しました: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return domainerror.ErrOptimisticLockConflict
	}

	return nil
}

// findModel は、teacher_permissions を user_id で1件取得します。無ければ nil です。
// users と結合しないため、所属校・有効性を問いません。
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

// FindGradeScopeByTeacherID は、所属校を問わず grade_scope を返します。
func (r *teacherPermissionRepository) FindGradeScopeByTeacherID(
	ctx context.Context,
	teacherID uint,
) (*valueobject.GradeScope, error) {
	m, err := r.findModel(ctx, teacherID)
	if err != nil || m == nil {
		return nil, err
	}

	scope, err := toGradeScope(m.GradeScope)
	if err != nil {
		return nil, err
	}

	return &scope, nil
}

// FindManageOtherTeachersByTeacherID は、所属校を問わず manage_other_teachers を返します。
func (r *teacherPermissionRepository) FindManageOtherTeachersByTeacherID(
	ctx context.Context,
	teacherID uint,
) (bool, error) {
	m, err := r.findModel(ctx, teacherID)
	if err != nil || m == nil {
		return false, err
	}

	return m.ManageOtherTeachers, nil
}

// FindPermissionByTeacherID は、所属校を問わず権限を返します。
func (r *teacherPermissionRepository) FindPermissionByTeacherID(
	ctx context.Context,
	teacherID uint,
) (*repository.PermissionRef, error) {
	m, err := r.findModel(ctx, teacherID)
	if err != nil || m == nil {
		return nil, err
	}

	scope, err := toGradeScope(m.GradeScope)
	if err != nil {
		return nil, err
	}

	return &repository.PermissionRef{
		ID:                  m.ID,
		GradeScope:          scope,
		ManageOtherTeachers: valueobject.NewManageOtherTeachersFlag(m.ManageOtherTeachers),
	}, nil
}

// toRecord は、結合した1行を TeacherPermissionRecord へ変換します。
func toRecord(row teacherRow) (repository.TeacherPermissionRecord, error) {
	record := repository.TeacherPermissionRecord{
		TeacherID:       row.UserID,
		TeacherName:     deref(row.Name),
		TeacherNameKana: deref(row.NameKana),
	}

	if row.PermissionID == nil {
		return record, nil
	}

	permission, err := toEntity(row)
	if err != nil {
		return repository.TeacherPermissionRecord{}, err
	}

	record.Permission = permission

	return record, nil
}

// toEntity は、権限レコードのある行を entity.TeacherPermission へ変換します。
func toEntity(row teacherRow) (*entity.TeacherPermission, error) {
	column := 0
	if row.GradeScope != nil {
		column = *row.GradeScope
	}

	scope, err := toGradeScope(column)
	if err != nil {
		return nil, err
	}

	manage := row.ManageOtherTeachers != nil && *row.ManageOtherTeachers

	permission, err := entity.NewTeacherPermission(
		*row.PermissionID, row.UserID, row.HighSchoolID,
		scope, valueobject.NewManageOtherTeachersFlag(manage),
	)
	if err != nil {
		return nil, fmt.Errorf("教員の権限(user_id=%d)を組み立てられません: %w", row.UserID, err)
	}

	if row.LockVersion != nil {
		permission.LockVersion = *row.LockVersion
	}

	return permission, nil
}

func toGradeScope(column int) (valueobject.GradeScope, error) {
	switch column {
	case gradeScopeOwnGrade:
		return valueobject.NewGradeScope("own_grade")
	case gradeScopeAllGrades:
		return valueobject.NewGradeScope("all_grades")
	default:
		return valueobject.GradeScope{}, fmt.Errorf("未知のgrade_scopeの値です: %d", column)
	}
}

func toGradeScopeColumn(scope valueobject.GradeScope) (int, error) {
	switch scope.String() {
	case "own_grade":
		return gradeScopeOwnGrade, nil
	case "all_grades":
		return gradeScopeAllGrades, nil
	default:
		return 0, fmt.Errorf("未知のgrade_scopeです: %q", scope.String())
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
