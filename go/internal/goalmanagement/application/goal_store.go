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

// GoalStore は、目標の永続化を担います。
type GoalStore struct {
	db *gorm.DB
}

// NewGoalStore は GoalStore を返します。
func NewGoalStore(db *gorm.DB) *GoalStore {
	return &GoalStore{db: db}
}

// FindByUserID は、利用者の目標を期限日、識別子の昇順で、紐づくタスクとともに返します。
// 2つ目の戻り値は総件数です。page は1から始まります。
func (s *GoalStore) FindByUserID(
	ctx context.Context, userID uint, page, perPage int,
) ([]GoalWithTasks, int64, error) {
	db := gormtx.DBFromContext(ctx, s.db)

	var goals []Goal
	err := db.Where("user_id = ?", userID).Order("due_date, id").
		Limit(perPage).Offset(pageOffset(page, perPage)).Find(&goals).Error
	if err != nil {
		return nil, 0, fmt.Errorf("目標の一覧の取得に失敗しました: %w", err)
	}

	withTasks, err := attachTasks(db, goals)
	if err != nil {
		return nil, 0, err
	}

	var total int64
	if err = db.Model(&Goal{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("目標の件数の取得に失敗しました: %w", err)
	}

	return withTasks, total, nil
}

// pageOffset は、page より前の件数を返します。int に収まらない場合は int の最大値にします。
func pageOffset(page, perPage int) int {
	if page <= 1 || perPage <= 0 {
		return 0
	}
	if page-1 > math.MaxInt/perPage {
		return math.MaxInt
	}

	return (page - 1) * perPage
}

// FindByIDAndUserID は、利用者の目標を、紐づくタスクとともに返します。
// 無い場合は ErrGoalNotFound です。
func (s *GoalStore) FindByIDAndUserID(
	ctx context.Context, id, userID uint,
) (*GoalWithTasks, error) {
	db := gormtx.DBFromContext(ctx, s.db)

	goal, err := takeGoal(db.Where("id = ? AND user_id = ?", id, userID))
	if err != nil {
		return nil, err
	}

	withTasks, err := attachTasks(db, []Goal{*goal})
	if err != nil {
		return nil, err
	}

	return &withTasks[0], nil
}

// FindByIDAndUserIDForUpdate は、利用者の目標の行を排他ロックして返します。タスクは取得しません。
// 呼び出し側のトランザクションの内側で呼びます。無い場合は ErrGoalNotFound です。
func (s *GoalStore) FindByIDAndUserIDForUpdate(
	ctx context.Context, id, userID uint,
) (*Goal, error) {
	db := gormtx.DBFromContext(ctx, s.db).Clauses(clause.Locking{Strength: "UPDATE"})

	return takeGoal(db.Where("id = ? AND user_id = ?", id, userID))
}

// FindByID は、所有者を問わず目標を返します。無い場合は ErrGoalNotFound です。
func (s *GoalStore) FindByID(ctx context.Context, id uint) (*Goal, error) {
	return takeGoal(gormtx.DBFromContext(ctx, s.db).Where("id = ?", id))
}

// FindSummaryByIDAndUserID は、利用者の目標を、タスクを取得せずに返します。
// 無い場合は ErrGoalNotFound です。
func (s *GoalStore) FindSummaryByIDAndUserID(
	ctx context.Context, id, userID uint,
) (*Goal, error) {
	return takeGoal(gormtx.DBFromContext(ctx, s.db).Where("id = ? AND user_id = ?", id, userID))
}

// FindByUserIDAndDueDateRange は、期限日が from の日から to の日まで（両端を含む）の
// 利用者の目標を返します。並び順は決めていません。
func (s *GoalStore) FindByUserIDAndDueDateRange(
	ctx context.Context, userID uint, from, to time.Time,
) ([]Goal, error) {
	// 時刻とタイムゾーンで境界の日がずれないように、日付の文字列で比較する
	var goals []Goal
	err := gormtx.DBFromContext(ctx, s.db).
		Where("user_id = ?", userID).
		Where("due_date BETWEEN ? AND ?", from.Format(time.DateOnly), to.Format(time.DateOnly)).
		Find(&goals).Error
	if err != nil {
		return nil, fmt.Errorf("期間内の目標の取得に失敗しました: %w", err)
	}

	return goals, nil
}

// Create は、目標を未着手の状態で作成します。
func (s *GoalStore) Create(ctx context.Context, goal *Goal) error {
	goal.Status = GoalStatusNotStarted

	return gormtx.RunInTx(ctx, s.db, func(_ context.Context, tx *gorm.DB) error {
		if err := tx.Create(goal).Error; err != nil {
			return fmt.Errorf("目標の作成に失敗しました: %w", err)
		}

		return nil
	})
}

// Update は、goal の識別子と所有者に一致する目標の title・description・due_date を更新します。
func (s *GoalStore) Update(ctx context.Context, goal *Goal) error {
	return gormtx.RunInTx(ctx, s.db, func(_ context.Context, tx *gorm.DB) error {
		// Select で列を指定して、description が nil のときも NULL を書き込む
		err := tx.Model(&Goal{}).
			Where("id = ? AND user_id = ?", goal.ID, goal.UserID).
			Select("title", "description", "due_date").
			Updates(goal).Error
		if err != nil {
			return fmt.Errorf("目標の更新に失敗しました: %w", err)
		}

		return nil
	})
}

// UpdateStatus は、目標の status を更新します。updated_at も更新します。
func (s *GoalStore) UpdateStatus(ctx context.Context, id uint, status GoalStatus) error {
	return gormtx.RunInTx(ctx, s.db, func(_ context.Context, tx *gorm.DB) error {
		err := tx.Model(&Goal{}).Where("id = ?", id).Update("status", status).Error
		if err != nil {
			return fmt.Errorf("目標の状態の更新に失敗しました: %w", err)
		}

		return nil
	})
}

// SoftDelete は、目標を論理削除します。紐づくタスクは変更しません。
func (s *GoalStore) SoftDelete(ctx context.Context, id uint) error {
	return gormtx.RunInTx(ctx, s.db, func(_ context.Context, tx *gorm.DB) error {
		now := time.Now().UTC()
		err := tx.Model(&Goal{}).Where("id = ?", id).
			UpdateColumns(map[string]any{"deleted_at": now, "updated_at": now}).Error
		if err != nil {
			return fmt.Errorf("目標の削除に失敗しました: %w", err)
		}

		return nil
	})
}

// takeGoal は、query の条件に一致する目標を1件返します。
func takeGoal(query *gorm.DB) (*Goal, error) {
	var goal Goal
	if err := query.Take(&goal).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrGoalNotFound
		}

		return nil, fmt.Errorf("目標の取得に失敗しました: %w", err)
	}

	return &goal, nil
}

// attachTasks は、目標に紐づくタスクをまとめて取得し、目標ごとに分けて返します。
func attachTasks(db *gorm.DB, goals []Goal) ([]GoalWithTasks, error) {
	result := make([]GoalWithTasks, 0, len(goals))
	if len(goals) == 0 {
		return result, nil
	}

	goalIDs := make([]uint, 0, len(goals))
	for _, g := range goals {
		goalIDs = append(goalIDs, g.ID)
	}

	var tasks []TaskRef
	if err := db.Where("goal_id IN ?", goalIDs).Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("目標のタスクの取得に失敗しました: %w", err)
	}
	if err := attachUnitIDs(db, tasks); err != nil {
		return nil, err
	}

	byGoal := make(map[uint][]TaskRef, len(goals))
	for _, task := range tasks {
		// goal_id で絞り込んでいるため、GoalID は nil にならない
		byGoal[*task.GoalID] = append(byGoal[*task.GoalID], task)
	}
	for i := range goals {
		result = append(result, GoalWithTasks{Goal: &goals[i], Tasks: byGoal[goals[i].ID]})
	}

	return result, nil
}

// attachUnitIDs は、タスクに紐づく単元の識別子を task_units から1回で取得して詰めます。
func attachUnitIDs(db *gorm.DB, tasks []TaskRef) error {
	if len(tasks) == 0 {
		return nil
	}

	taskIDs := make([]uint, 0, len(tasks))
	for _, task := range tasks {
		taskIDs = append(taskIDs, task.ID)
	}

	var links []struct {
		TaskID uint
		UnitID uint
	}
	err := db.Table("task_units").Select("task_id, unit_id").
		Where("task_id IN ?", taskIDs).Scan(&links).Error
	if err != nil {
		return fmt.Errorf("タスクの単元の取得に失敗しました: %w", err)
	}

	byTask := make(map[uint][]uint, len(tasks))
	for _, link := range links {
		byTask[link.TaskID] = append(byTask[link.TaskID], link.UnitID)
	}
	for i := range tasks {
		tasks[i].UnitIDs = byTask[tasks[i].ID]
	}

	return nil
}
