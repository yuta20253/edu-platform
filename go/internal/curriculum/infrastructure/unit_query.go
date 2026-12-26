package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

const unitWithCourseColumns = "units.id, units.course_id, units.unit_name, units.deleted_at," +
	" units.created_at, units.updated_at, courses.level_number, courses.level_name"

const joinCourses = "JOIN courses ON courses.id = units.course_id"

// ErrUnitNotFound は、単元の該当が無いエラーです。
var ErrUnitNotFound = errors.New("単元が見つかりません")

// CountUnitsByIDs は、ids に一致する単元の件数を返します。論理削除済みも数えます。
func CountUnitsByIDs(ctx context.Context, db *gorm.DB, unitIDs []uint) (int64, error) {
	var n int64
	err := gormtx.DBFromContext(ctx, db).
		Model(&UnitRow{}).
		Where("id IN ?", unitIDs).
		Count(&n).Error
	if err != nil {
		return 0, fmt.Errorf("単元の件数の取得に失敗しました: %w", err)
	}

	return n, nil
}

// unitsWithCourse は、単元とコースを結合する検索の土台を返します。
func unitsWithCourse(ctx context.Context, db *gorm.DB) *gorm.DB {
	return gormtx.DBFromContext(ctx, db).
		Table("units").
		Select(unitWithCourseColumns).
		Joins(joinCourses)
}

// FindUnitsByIDs は、ids に一致する単元を、コースのレベルとあわせて返します。
// 論理削除済みも返します。
func FindUnitsByIDs(
	ctx context.Context, db *gorm.DB, unitIDs []uint,
) ([]UnitWithCourseRow, error) {
	var rows []UnitWithCourseRow
	err := unitsWithCourse(ctx, db).Where("units.id IN ?", unitIDs).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("単元の取得に失敗しました: %w", err)
	}

	return rows, nil
}

// FindUnitByID は、単元を1件、コースのレベルとあわせて返します。論理削除済みも返します。
// 該当が無ければ ErrUnitNotFound を返します。
func FindUnitByID(ctx context.Context, db *gorm.DB, unitID uint) (*UnitWithCourseRow, error) {
	var row UnitWithCourseRow
	err := unitsWithCourse(ctx, db).Where("units.id = ?", unitID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUnitNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("単元の取得に失敗しました: %w", err)
	}

	return &row, nil
}

// FindUnitsByCourseID は、コースの論理削除されていない単元を id の昇順で返します。
func FindUnitsByCourseID(ctx context.Context, db *gorm.DB, courseID uint) ([]UnitRow, error) {
	var rows []UnitRow
	err := gormtx.DBFromContext(ctx, db).
		Where("course_id = ? AND deleted_at IS NULL", courseID).
		Order("id ASC").
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("コースの単元の取得に失敗しました: %w", err)
	}

	return rows, nil
}

// idCount は、識別子ごとの集計の1行です。
type idCount struct {
	ID    uint
	Count int64
}

func countMap(rows []idCount) map[uint]int64 {
	counts := make(map[uint]int64, len(rows))
	for _, r := range rows {
		counts[r.ID] = r.Count
	}

	return counts
}

// CountUnitsGroupedByCourseID は、コースごとの論理削除されていない単元の件数を返します。
// 単元が無いコースは含みません。
func CountUnitsGroupedByCourseID(
	ctx context.Context, db *gorm.DB, courseIDs []uint,
) (map[uint]int64, error) {
	var rows []idCount
	err := gormtx.DBFromContext(ctx, db).
		Table("units").
		Select("course_id AS id, COUNT(*) AS count").
		Where("course_id IN ? AND deleted_at IS NULL", courseIDs).
		Group("course_id").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("コースごとの単元数の取得に失敗しました: %w", err)
	}

	return countMap(rows), nil
}

// notDeleted は、Preload に使う、論理削除されていない行を order の順で取る条件を返します。
func notDeleted(order string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("deleted_at IS NULL").Order(order)
	}
}

// FindUnitForDetail は、courseID のコースに属する単元を、コース・科目・問題・選択肢・ヒント・解説と
// あわせて返します。該当が無ければ found は false です。
// 単元とコースは論理削除済みでも返し、問題と子の行は論理削除されていないものだけを返します。
func FindUnitForDetail(
	ctx context.Context, db *gorm.DB, courseID, unitID uint,
) (*UnitDetailRow, bool, error) {
	var row UnitDetailRow
	err := gormtx.DBFromContext(ctx, db).
		Table("units").
		Select("units.id, units.course_id, units.unit_name, courses.subject_id,"+
			" subjects.name AS subject_name, courses.level_name, courses.level_number").
		Joins(joinCourses).
		Joins(joinSubjects).
		Where("units.id = ? AND units.course_id = ?", unitID, courseID).
		Preload("Questions", notDeleted("id ASC")).
		Preload("Questions.Choices", notDeleted("choice_number ASC, id ASC")).
		Preload("Questions.Hints", notDeleted("step_number ASC, id ASC")).
		Preload("Questions.Explanations", notDeleted("id ASC")).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("単元の詳細の取得に失敗しました: %w", err)
	}

	return &row, true, nil
}

// FindCourseAndUnitIDsBySubjectID は、教科に属する論理削除されていないコースと、
// その論理削除されていない単元の識別子を返します。該当が無ければ空のスライスです。
func FindCourseAndUnitIDsBySubjectID(
	ctx context.Context, db *gorm.DB, subjectID uint,
) ([]uint, []uint, error) {
	conn := gormtx.DBFromContext(ctx, db)

	courseIDs := []uint{}
	err := conn.Table("courses").
		Where("subject_id = ? AND deleted_at IS NULL", subjectID).
		Order("id ASC").
		Pluck("id", &courseIDs).Error
	if err != nil {
		return nil, nil, fmt.Errorf("教科のコースの取得に失敗しました: %w", err)
	}

	unitIDs := []uint{}
	err = conn.Table("units").
		Where("course_id IN ? AND deleted_at IS NULL", courseIDs).
		Order("id ASC").
		Pluck("id", &unitIDs).Error
	if err != nil {
		return nil, nil, fmt.Errorf("教科の単元の取得に失敗しました: %w", err)
	}

	return courseIDs, unitIDs, nil
}

// activeUnits は、単元もコースも論理削除されていない単元の検索の土台を返します。
func activeUnits(ctx context.Context, db *gorm.DB) *gorm.DB {
	return gormtx.DBFromContext(ctx, db).
		Table("units").
		Joins(joinCourses).
		Where("units.deleted_at IS NULL AND courses.deleted_at IS NULL")
}

// CountActiveUnits は、単元もコースも論理削除されていない単元の件数を返します。
func CountActiveUnits(ctx context.Context, db *gorm.DB) (int64, error) {
	var n int64
	if err := activeUnits(ctx, db).Count(&n).Error; err != nil {
		return 0, fmt.Errorf("単元の総数の取得に失敗しました: %w", err)
	}

	return n, nil
}

// FindUnitIDsWithQuestions は、論理削除されていない問題を持つ、有効な単元の識別子を返します。
func FindUnitIDsWithQuestions(ctx context.Context, db *gorm.DB) ([]uint, error) {
	ids := []uint{}
	err := activeUnits(ctx, db).
		Joins("JOIN questions ON questions.unit_id = units.id").
		Where("questions.deleted_at IS NULL").
		Distinct().
		Order("units.id ASC").
		Pluck("units.id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("問題を持つ単元の取得に失敗しました: %w", err)
	}

	return ids, nil
}
