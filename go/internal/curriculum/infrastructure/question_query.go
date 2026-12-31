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
//
// 概要:
// いずれも論理削除されていないものだけを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - unitID: 単元の識別子
//
// 戻り値:
//   - []QuestionRow: 問題の行
//   - error: 失敗の内容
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

// takeOne は、query に一致する1件を返します。
//
// 引数:
//   - query: 検索の条件
//
// 戻り値:
//   - *T: 行
//   - bool: 該当が無ければ偽
//   - error: 失敗の内容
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
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - questionID: 問題の識別子
//   - questionChoiceID: 選択肢の識別子
//
// 戻り値:
//   - *QuestionChoiceRow: 選択肢の行
//   - bool: 該当が無ければ偽
//   - error: 失敗の内容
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

// FindQuestionChoicesByIDs は、選択肢の識別子ごとの番号を返します。
//
// 概要:
// 論理削除済みも返します。ids が空なら問い合わせません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - ids: 選択肢の識別子の集合
//
// 戻り値:
//   - map[uint]*int: 識別子ごとの番号。番号の無い選択肢の値は nil、ids が空なら空のマップ
//   - error: 失敗の内容
func FindQuestionChoicesByIDs(
	ctx context.Context, db *gorm.DB, ids []uint,
) (map[uint]*int, error) {
	numbers := make(map[uint]*int, len(ids))
	if len(ids) == 0 {
		return numbers, nil
	}

	var rows []QuestionChoiceRow
	if err := gormtx.DBFromContext(ctx, db).Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("選択肢の番号の取得に失敗しました: %w", err)
	}
	for _, r := range rows {
		numbers[r.ID] = r.ChoiceNumber
	}

	return numbers, nil
}

// FindQuestionInUnit は、単元に属する論理削除されていない問題の、コースの識別子と正解を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - unitID: 単元の識別子
//   - questionID: 問題の識別子
//
// 戻り値:
//   - *AnswerTargetRow: コースの識別子と正解
//   - bool: 該当が無ければ偽
//   - error: 失敗の内容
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

// FindQuestionIncludingDeleted は、問題を1件返します。
//
// 概要:
// 論理削除済みも返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - questionID: 問題の識別子
//
// 戻り値:
//   - *QuestionRow: 問題の行
//   - bool: 該当が無ければ偽
//   - error: 失敗の内容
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

// FindQuestionLocations は、問題と所属する単元・コースの対応を返します。
//
// 概要:
// 問題・単元・コースのいずれかが論理削除されているものは含みません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - questionIDs: 問題の識別子の集合
//
// 戻り値:
//   - []QuestionLocationRow: 問題の所属の行
//   - error: 失敗の内容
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
