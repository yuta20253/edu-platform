package gormrepo

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// joinActiveQuestions は、論理削除していない問題への解答に絞る結合です。
const joinActiveQuestions = "JOIN questions ON questions.id = question_histories.question_id" +
	" AND questions.deleted_at IS NULL"

type questionHistoryRepository struct {
	db *gorm.DB
}

// NewQuestionHistoryRepository は QuestionHistoryRepository を返します。
func NewQuestionHistoryRepository(db *gorm.DB) repository.QuestionHistoryRepository {
	return &questionHistoryRepository{db: db}
}

// Create は、解答履歴を保存します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - h: 解答履歴
//
// 戻り値:
//   - error: 失敗の内容
func (r *questionHistoryRepository) Create(ctx context.Context, h *entity.QuestionHistory) error {
	model := toQuestionHistoryModel(h)
	if err := gormtx.DBFromContext(ctx, r.db).Create(&model).Error; err != nil {
		return fmt.Errorf("解答履歴の保存に失敗しました: %w", err)
	}

	return nil
}

// Update は、解答の内容と判定の結果、解答日時を更新します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - h: 解答履歴
//
// 戻り値:
//   - error: 失敗の内容
func (r *questionHistoryRepository) Update(ctx context.Context, h *entity.QuestionHistory) error {
	m := toQuestionHistoryModel(h)
	err := gormtx.DBFromContext(ctx, r.db).Model(&questionHistoryModel{}).
		Where("id = ?", m.ID).
		Updates(map[string]any{
			"question_choice_id": m.QuestionChoiceID, "answer_text": m.AnswerText,
			"time_spent_sec": m.TimeSpentSec, "is_correct": m.IsCorrect,
			"explanation_viewed": m.ExplanationViewed, "answered_at": m.AnsweredAt,
		}).Error
	if err != nil {
		return fmt.Errorf("解答履歴の更新に失敗しました: %w", err)
	}

	return nil
}

// FindByAnswerKey は、4つの条件に一致する解答履歴を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - taskID: タスクの識別子
//   - unitID: 単元の識別子
//   - questionID: 問題の識別子
//
// 戻り値:
//   - *entity.QuestionHistory: 解答履歴
//   - error: 失敗の内容
//
// エラー:
//   - ErrQuestionHistoryNotFound: 該当する解答履歴が無い
func (r *questionHistoryRepository) FindByAnswerKey(
	ctx context.Context, userID, taskID, unitID, questionID uint,
) (*entity.QuestionHistory, error) {
	var model questionHistoryModel
	err := r.inUnit(ctx, userID, taskID, unitID).
		Where("question_id = ?", questionID).Take(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrQuestionHistoryNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("解答履歴の取得に失敗しました: %w", err)
	}

	return model.toEntity()
}

// FindAnsweredQuestionIDs は、タスクの単元で解答した問題の識別子の集合を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - taskID: タスクの識別子
//   - unitID: 単元の識別子
//
// 戻り値:
//   - valueobject.QuestionIDSet: 問題の識別子の集合
//   - error: 失敗の内容
func (r *questionHistoryRepository) FindAnsweredQuestionIDs(
	ctx context.Context, userID, taskID, unitID uint,
) (valueobject.QuestionIDSet, error) {
	var ids []uint
	err := r.inUnit(ctx, userID, taskID, unitID).Distinct().Pluck("question_id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("解答した問題の取得に失敗しました: %w", err)
	}

	return valueobject.NewQuestionIDSet(ids), nil
}

// FindByQuestionIDs は、指定の問題の解答履歴を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - taskID: タスクの識別子
//   - unitID: 単元の識別子
//   - questionIDs: 問題の識別子の集合
//
// 戻り値:
//   - []*entity.QuestionHistory: 解答履歴の一覧
//   - error: 失敗の内容
func (r *questionHistoryRepository) FindByQuestionIDs(
	ctx context.Context, userID, taskID, unitID uint, questionIDs valueobject.QuestionIDSet,
) ([]*entity.QuestionHistory, error) {
	if len(questionIDs) == 0 {
		return []*entity.QuestionHistory{}, nil
	}

	var models []questionHistoryModel
	err := r.inUnit(ctx, userID, taskID, unitID).
		Where("question_id IN ?", questionIDs.Slice()).Find(&models).Error
	if err != nil {
		return nil, fmt.Errorf("解答履歴の取得に失敗しました: %w", err)
	}

	return toEntities(models)
}

// CountAnsweredByTask は、論理削除していない問題への、論理削除していない解答履歴を数えます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - taskID: タスクの識別子
//
// 戻り値:
//   - int: 解答済みの件数
//   - error: 失敗の内容
func (r *questionHistoryRepository) CountAnsweredByTask(
	ctx context.Context, userID, taskID uint,
) (int, error) {
	var count int64
	err := gormtx.DBFromContext(ctx, r.db).Model(&questionHistoryModel{}).
		Joins(joinActiveQuestions).
		Where("question_histories.user_id = ? AND question_histories.task_id = ?",
			userID, taskID).
		Where("question_histories.deleted_at IS NULL").
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("解答済みの件数の取得に失敗しました: %w", err)
	}

	return int(count), nil
}

// FindStartedUnitIDs は、利用者がタスクで解答した単元の識別子の集合を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - taskID: タスクの識別子
//
// 戻り値:
//   - valueobject.UnitIDSet: 単元の識別子の集合
//   - error: 失敗の内容
func (r *questionHistoryRepository) FindStartedUnitIDs(
	ctx context.Context, userID, taskID uint,
) (valueobject.UnitIDSet, error) {
	var ids []uint
	err := gormtx.DBFromContext(ctx, r.db).Model(&questionHistoryModel{}).
		Where("user_id = ? AND task_id = ?", userID, taskID).
		Distinct().Pluck("unit_id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("解答した単元の取得に失敗しました: %w", err)
	}

	return valueobject.NewUnitIDSet(ids), nil
}

// inUnit は、利用者のタスクの単元の解答履歴に絞る問い合わせを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - taskID: タスクの識別子
//   - unitID: 単元の識別子
//
// 戻り値:
//   - *gorm.DB: 組み立てた問い合わせ
func (r *questionHistoryRepository) inUnit(
	ctx context.Context, userID, taskID, unitID uint,
) *gorm.DB {
	return gormtx.DBFromContext(ctx, r.db).Model(&questionHistoryModel{}).
		Where("user_id = ? AND task_id = ? AND unit_id = ?", userID, taskID, unitID)
}
