package application

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// TaskStore は、タスクの永続化を担います。
type TaskStore struct {
	db *gorm.DB
}

// NewTaskStore は TaskStore を返します。
func NewTaskStore(db *gorm.DB) *TaskStore { return &TaskStore{db: db} }

// FindByUserID は、利用者のタスクを期限日、識別子の昇順で返します。
//
// 概要:
// status が nil の場合は未着手と進行中に絞り込みます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - status: 絞り込む状態
//   - page: ページ番号。1から始まる
//   - perPage: 1ページの件数
//
// 戻り値:
//   - []TaskWithUnits: タスクの一覧
//   - int64: 総件数
//   - error: 失敗の内容
func (s *TaskStore) FindByUserID(
	ctx context.Context, userID uint, status *TaskStatus, page, perPage int,
) ([]TaskWithUnits, int64, error) {
	statuses := []TaskStatus{TaskStatusNotStarted, TaskStatusInProgress}
	if status != nil {
		statuses = []TaskStatus{*status}
	}
	db := gormtx.DBFromContext(ctx, s.db)
	const filter = "user_id = ? AND status IN ?"

	var total int64
	err := db.Model(&Task{}).Where(filter, userID, statuses).Count(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("タスクの件数の取得に失敗しました: %w", err)
	}

	var rows []taskWithLinks
	err = db.Preload("Links").Where(filter, userID, statuses).
		Order("due_date, id").Limit(perPage).Offset(pageOffset(page, perPage)).Find(&rows).Error
	if err != nil {
		return nil, 0, fmt.Errorf("タスクの一覧の取得に失敗しました: %w", err)
	}

	tasks := make([]TaskWithUnits, 0, len(rows))
	for i := range rows {
		tasks = append(tasks, rows[i].withUnits())
	}

	return tasks, total, nil
}

// FindByIDAndUserID は、利用者のタスクを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: タスクの識別子
//   - userID: 利用者の識別子
//
// 戻り値:
//   - *TaskWithUnits: タスク
//   - error: 失敗の内容
//
// エラー:
//   - ErrTaskNotFound: タスクが無い
func (s *TaskStore) FindByIDAndUserID(
	ctx context.Context, id, userID uint,
) (*TaskWithUnits, error) {
	var row taskWithLinks
	err := gormtx.DBFromContext(ctx, s.db).Preload("Links").
		Where("id = ? AND user_id = ?", id, userID).Take(&row).Error
	if err != nil {
		return nil, findError(err)
	}
	task := row.withUnits()
	return &task, nil
}

// FindByID は、所有者を問わずタスクを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: タスクの識別子
//
// 戻り値:
//   - *Task: タスク
//   - error: 失敗の内容
//
// エラー:
//   - ErrTaskNotFound: タスクが無い
func (s *TaskStore) FindByID(ctx context.Context, id uint) (*Task, error) {
	var task Task
	if err := gormtx.DBFromContext(ctx, s.db).Take(&task, "id = ?", id).Error; err != nil {
		return nil, findError(err)
	}
	return &task, nil
}

// FindStatusesByGoalID は、目標に紐づく削除されていないタスクの状態を返します。
//
// 概要:
// 所有者では絞り込みません。
// forUpdate が真のときは対象の行を排他ロックするため、呼び出し側のトランザクションの内側で呼びます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - goalID: 目標の識別子
//   - forUpdate: 対象の行を排他ロックするなら真
//
// 戻り値:
//   - []TaskStatus: 状態の一覧
//   - error: 失敗の内容
func (s *TaskStore) FindStatusesByGoalID(
	ctx context.Context, goalID uint, forUpdate bool,
) ([]TaskStatus, error) {
	query := gormtx.DBFromContext(ctx, s.db).Model(&Task{}).Where("goal_id = ?", goalID)
	if forUpdate {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}

	var statuses []TaskStatus
	if err := query.Pluck("status", &statuses).Error; err != nil {
		return nil, fmt.Errorf("タスクの状態の取得に失敗しました: %w", err)
	}

	return statuses, nil
}

// FindByUserIDAndDueDateRange は、期限日が指定の期間にある利用者のタスクを返します。
//
// 概要:
// 期間は from の日から to の日まで（両端を含む）です。並び順は決めていません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - from: 期間の最初の日
//   - to: 期間の最後の日
//
// 戻り値:
//   - []Task: タスクの一覧
//   - error: 失敗の内容
func (s *TaskStore) FindByUserIDAndDueDateRange(
	ctx context.Context, userID uint, from, to time.Time,
) ([]Task, error) {
	// 境界の日がずれないように、日付の文字列で比較する
	var tasks []Task
	err := gormtx.DBFromContext(ctx, s.db).Where("user_id = ?", userID).
		Where("due_date BETWEEN ? AND ?", from.Format(time.DateOnly), to.Format(time.DateOnly)).
		Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("期間内のタスクの取得に失敗しました: %w", err)
	}

	return tasks, nil
}

// CountStats は、cond に一致するタスクの総件数と完了件数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - cond: 数える条件
//
// 戻り値:
//   - TaskCountStats: 件数
//   - error: 失敗の内容
func (s *TaskStore) CountStats(
	ctx context.Context, cond TaskCountCondition,
) (TaskCountStats, error) {
	query := gormtx.DBFromContext(ctx, s.db).Model(&Task{}).Scopes(cond.scope).Select(
		"COUNT(*) AS total, COALESCE(SUM(CASE WHEN status = ? THEN 1 ELSE 0 END), 0) AS completed",
		TaskStatusCompleted)
	var stats TaskCountStats
	if err := query.Scan(&stats).Error; err != nil {
		return TaskCountStats{}, fmt.Errorf("タスクの件数の集計に失敗しました: %w", err)
	}

	return stats, nil
}

// pageOffset は、page より前の件数を返します。
//
// 引数:
//   - page: ページ番号
//   - perPage: 1ページの件数
//
// 戻り値:
//   - int: 件数。int に収まらない場合は int の最大値
func pageOffset(page, perPage int) int {
	if page <= 1 || perPage <= 0 {
		return 0
	}
	if page-1 > math.MaxInt/perPage {
		return math.MaxInt
	}

	return (page - 1) * perPage
}

// findError は、1件の取得のエラーを返します。
//
// 引数:
//   - err: 取得の失敗
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrTaskNotFound: 該当が無い
func findError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrTaskNotFound
	}

	return fmt.Errorf("タスクの取得に失敗しました: %w", err)
}
