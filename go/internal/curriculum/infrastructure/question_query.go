package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

const joinUnits = "JOIN units ON units.id = questions.unit_id"

// FindQuestionsByUnitID は、単元の問題を、選択肢・ヒントとあわせて返します。
// いずれも論理削除されていないものだけを返します。
func FindQuestionsByUnitID(
	ctx context.Context, db *gorm.DB, unitID uint,
) ([]QuestionRow, error) {
	notDeletedRows := func(db *gorm.DB) *gorm.DB { return db.Where("deleted_at IS NULL") }

	var rows []QuestionRow
	err := gormtx.DBFromContext(ctx, db).
		Where("unit_id = ? AND deleted_at IS NULL", unitID).
		Preload("Choices", notDeletedRows).
		Preload("Hints", notDeletedRows).
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("単元の問題の取得に失敗しました: %w", err)
	}

	return rows, nil
}

// takeOne は、query に一致する1件を返します。該当が無ければ found は false です。
func takeOne[T any](query *gorm.DB) (*T, bool, error) {
	var row T
	err := query.Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	return &row, true, nil
}

// FindQuestionChoice は、問題の論理削除されていない選択肢を1件返します。
func FindQuestionChoice(
	ctx context.Context, db *gorm.DB, questionID, questionChoiceID uint,
) (*QuestionChoiceRow, bool, error) {
	row, found, err := takeOne[QuestionChoiceRow](gormtx.DBFromContext(ctx, db).Where(
		"id = ? AND question_id = ? AND deleted_at IS NULL", questionChoiceID, questionID))
	if err != nil {
		return nil, false, fmt.Errorf("選択肢の取得に失敗しました: %w", err)
	}

	return row, found, nil
}

// FindQuestionInUnit は、単元に属する論理削除されていない問題の、コースの識別子と正解を返します。
func FindQuestionInUnit(
	ctx context.Context, db *gorm.DB, unitID, questionID uint,
) (*AnswerTargetRow, bool, error) {
	row, found, err := takeOne[AnswerTargetRow](gormtx.DBFromContext(ctx, db).
		Table("questions").
		Select("units.course_id, questions.correct_answer").
		Joins(joinUnits).
		Where("questions.id = ? AND questions.unit_id = ?", questionID, unitID).
		Where("questions.deleted_at IS NULL"))
	if err != nil {
		return nil, false, fmt.Errorf("単元の問題の確認に失敗しました: %w", err)
	}

	return row, found, nil
}

// FindQuestionIncludingDeleted は、問題を1件返します。論理削除済みも返します。
func FindQuestionIncludingDeleted(
	ctx context.Context, db *gorm.DB, questionID uint,
) (*QuestionRow, bool, error) {
	row, found, err := takeOne[QuestionRow](
		gormtx.DBFromContext(ctx, db).Where("id = ?", questionID))
	if err != nil {
		return nil, false, fmt.Errorf("問題の取得に失敗しました: %w", err)
	}

	return row, found, nil
}

// CountActiveQuestions は、論理削除されていない問題の総数を返します。単元・コースの削除は見ません。
func CountActiveQuestions(ctx context.Context, db *gorm.DB) (int64, error) {
	var n int64
	err := gormtx.DBFromContext(ctx, db).
		Model(&QuestionRow{}).
		Where("deleted_at IS NULL").
		Count(&n).Error
	if err != nil {
		return 0, fmt.Errorf("問題の総数の取得に失敗しました: %w", err)
	}

	return n, nil
}

// CountQuestionsByUnitIDs は、単元の集合に属する、論理削除されていない問題の件数を返します。
func CountQuestionsByUnitIDs(ctx context.Context, db *gorm.DB, unitIDs []uint) (int64, error) {
	var n int64
	err := gormtx.DBFromContext(ctx, db).
		Model(&QuestionRow{}).
		Where("unit_id IN ? AND deleted_at IS NULL", unitIDs).
		Count(&n).Error
	if err != nil {
		return 0, fmt.Errorf("単元の問題数の取得に失敗しました: %w", err)
	}

	return n, nil
}

// FindCourseSubjects は、コースの所属する教科を返します。論理削除済みのコースも返します。
// courseIDs が空なら問い合わせません。
func FindCourseSubjects(
	ctx context.Context, db *gorm.DB, courseIDs []uint,
) ([]CourseSubjectRow, error) {
	if len(courseIDs) == 0 {
		return []CourseSubjectRow{}, nil
	}

	var rows []CourseSubjectRow
	err := gormtx.DBFromContext(ctx, db).
		Table("courses").
		Select("courses.id AS course_id, subjects.id AS subject_id, subjects.name AS subject_name").
		Joins("JOIN subjects ON subjects.id = courses.subject_id").
		Where("courses.id IN ?", courseIDs).
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("コースの教科の取得に失敗しました: %w", err)
	}

	return rows, nil
}

// CountQuestionsGroupedByCourseID は、コースごとの問題の件数を返します。
// 論理削除された単元・問題は数えません。問題が無いコースは含みません。
func CountQuestionsGroupedByCourseID(
	ctx context.Context, db *gorm.DB, courseIDs []uint,
) (map[uint]int64, error) {
	var rows []idCount
	err := gormtx.DBFromContext(ctx, db).
		Table("questions").
		Select("units.course_id AS id, COUNT(*) AS count").
		Joins(joinUnits).
		Where("units.course_id IN ?", courseIDs).
		Where("units.deleted_at IS NULL AND questions.deleted_at IS NULL").
		Group("units.course_id").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("コースごとの問題数の取得に失敗しました: %w", err)
	}

	return countMap(rows), nil
}

// CountQuestionsGroupedByUnitID は、単元ごとの論理削除されていない問題の件数を返します。
// 問題が無い単元は含みません。
func CountQuestionsGroupedByUnitID(
	ctx context.Context, db *gorm.DB, unitIDs []uint,
) (map[uint]int64, error) {
	var rows []idCount
	err := gormtx.DBFromContext(ctx, db).
		Table("questions").
		Select("unit_id AS id, COUNT(*) AS count").
		Where("unit_id IN ? AND deleted_at IS NULL", unitIDs).
		Group("unit_id").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("単元ごとの問題数の取得に失敗しました: %w", err)
	}

	return countMap(rows), nil
}

// FindQuestionLocations は、問題と所属する単元・コースの対応を返します。
// 問題・単元・コースのいずれかが論理削除されているものは含みません。
func FindQuestionLocations(
	ctx context.Context, db *gorm.DB, questionIDs []uint,
) ([]QuestionLocationRow, error) {
	var rows []QuestionLocationRow
	err := gormtx.DBFromContext(ctx, db).
		Table("questions").
		Select("questions.id AS question_id, questions.question_text, units.id AS unit_id,"+
			" units.unit_name, units.course_id").
		Joins(joinUnits).
		Joins(joinCourses).
		Where("questions.id IN ?", questionIDs).
		Where("questions.deleted_at IS NULL AND units.deleted_at IS NULL" +
			" AND courses.deleted_at IS NULL").
		Order("questions.id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("問題の所属の取得に失敗しました: %w", err)
	}

	return rows, nil
}
