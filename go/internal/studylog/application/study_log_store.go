package application

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// StudyLogStore は、学習ログの永続化を担います。
//
// 論理削除済みの学習ログも対象にします。
type StudyLogStore struct {
	db *gorm.DB
}

// NewStudyLogStore は StudyLogStore を返します。
func NewStudyLogStore(db *gorm.DB) *StudyLogStore {
	return &StudyLogStore{db: db}
}

// FindByIDAndUserIDAndTaskUnit は、4つの識別子がすべて一致する学習ログを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - taskID: タスクの識別子
//   - unitID: 単元の識別子
//   - id: 学習ログの識別子
//
// 戻り値:
//   - *StudyLog: 学習ログ
//   - error: 失敗の内容
//
// エラー:
//   - ErrStudyLogNotFound: 一致する学習ログが無い
func (s *StudyLogStore) FindByIDAndUserIDAndTaskUnit(
	ctx context.Context, userID, taskID, unitID, id uint,
) (*StudyLog, error) {
	var log StudyLog
	err := gormtx.DBFromContext(ctx, s.db).
		Where("user_id = ? AND task_id = ? AND unit_id = ? AND id = ?", userID, taskID, unitID, id).
		Take(&log).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrStudyLogNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("学習ログの取得に失敗しました: %w", err)
	}

	return &log, nil
}

// Create は、学習ログを作成し、採番した識別子を studyLog に設定します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - studyLog: 作成する学習ログ
//
// 戻り値:
//   - error: 失敗の内容
func (s *StudyLogStore) Create(ctx context.Context, studyLog *StudyLog) error {
	if err := gormtx.DBFromContext(ctx, s.db).Create(studyLog).Error; err != nil {
		return fmt.Errorf("学習ログの作成に失敗しました: %w", err)
	}

	return nil
}

// UpdateCompletion は、学習ログの状態・終了時刻・所要時間を更新します。
//
// 概要:
// 更新日時も更新します。ほかの列は変更しません。
// 呼び出し側のトランザクションがあれば参加し、なければ開始します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - studyLog: 更新する学習ログ
//
// 戻り値:
//   - error: 失敗の内容
func (s *StudyLogStore) UpdateCompletion(ctx context.Context, studyLog *StudyLog) error {
	err := gormtx.RunInTx(ctx, s.db, func(_ context.Context, tx *gorm.DB) error {
		return tx.Model(studyLog).
			Select("status", "ended_at", "duration_minutes", "updated_at").
			Updates(studyLog).Error
	})
	if err != nil {
		return fmt.Errorf("学習ログの完了の更新に失敗しました: %w", err)
	}

	return nil
}
