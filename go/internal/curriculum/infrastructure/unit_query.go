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

// CountUnitsByIDs は、ids に一致する単元の件数を返します。
//
// 概要:
// 論理削除済みも数えます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - unitIDs: 単元の識別子の集合
//
// 戻り値:
//   - int64: 単元の件数
//   - error: 失敗の内容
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
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//
// 戻り値:
//   - *gorm.DB: 検索の土台
func unitsWithCourse(ctx context.Context, db *gorm.DB) *gorm.DB {
	return gormtx.DBFromContext(ctx, db).
		Table("units").
		Select(unitWithCourseColumns).
		Joins(joinCourses)
}

// FindUnitsByIDs は、ids に一致する単元を、コースのレベルとあわせて返します。
//
// 概要:
// 論理削除済みも返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - unitIDs: 単元の識別子の集合
//
// 戻り値:
//   - []UnitWithCourseRow: 単元の行
//   - error: 失敗の内容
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

// FindUnitByID は、単元を1件、コースのレベルとあわせて返します。
//
// 概要:
// 論理削除済みも返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - unitID: 単元の識別子
//
// 戻り値:
//   - *UnitWithCourseRow: 単元の行
//   - error: 失敗の内容
//
// エラー:
//   - ErrUnitNotFound: 該当が無い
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
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - courseID: コースの識別子
//
// 戻り値:
//   - []UnitRow: 単元の行
//   - error: 失敗の内容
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

// notDeleted は、Preload に使う、論理削除されていない行を order の順で取る条件を返します。
//
// 引数:
//   - order: 並び順
//
// 戻り値:
//   - func(*gorm.DB) *gorm.DB: Preload の条件
func notDeleted(order string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("deleted_at IS NULL").Order(order)
	}
}

// FindUnitForDetail は、courseID のコースに属する単元を、関連する行とあわせて返します。
//
// 概要:
// コース・科目・問題・選択肢・ヒント・解説とあわせて返します。
// 単元とコースは論理削除済みでも返し、問題と子の行は論理削除されていないものだけを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - courseID: コースの識別子
//   - unitID: 単元の識別子
//
// 戻り値:
//   - *UnitDetailRow: 単元の行
//   - bool: 該当が無ければ偽
//   - error: 失敗の内容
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
