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
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - page: ページ番号。1から始まる
//   - perPage: 1ページの件数
//
// 戻り値:
//   - []GoalWithTasks: 目標の一覧
//   - int64: 総件数
//   - error: 失敗の内容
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

// FindByUserIDOrderByDueDate は、利用者の目標を期限日、識別子の昇順で limit 件まで、
// 紐づくタスクとともに返します。
//
// 概要:
// 総件数は数えません。期限日が無い目標は先頭になります。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - limit: 取得する件数の上限
//
// 戻り値:
//   - []GoalWithTasks: 目標の一覧
//   - error: 失敗の内容
func (s *GoalStore) FindByUserIDOrderByDueDate(
	ctx context.Context, userID uint, limit int,
) ([]GoalWithTasks, error) {
	db := gormtx.DBFromContext(ctx, s.db)

	var goals []Goal
	err := db.Where("user_id = ?", userID).Order("due_date, id").Limit(limit).Find(&goals).Error
	if err != nil {
		return nil, fmt.Errorf("期限の早い順の目標の取得に失敗しました: %w", err)
	}

	return attachTasks(db, goals)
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

// FindByIDAndUserID は、利用者の目標を、紐づくタスクとともに返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: 目標の識別子
//   - userID: 利用者の識別子
//
// 戻り値:
//   - *GoalWithTasks: 目標とタスク
//   - error: 失敗の内容
//
// エラー:
//   - ErrGoalNotFound: 目標が無い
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

// FindByIDAndUserIDForUpdate は、利用者の目標の行を排他ロックして返します。
//
// 概要:
// タスクは取得しません。呼び出し側のトランザクションの内側で呼びます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: 目標の識別子
//   - userID: 利用者の識別子
//
// 戻り値:
//   - *Goal: 目標
//   - error: 失敗の内容
//
// エラー:
//   - ErrGoalNotFound: 目標が無い
func (s *GoalStore) FindByIDAndUserIDForUpdate(
	ctx context.Context, id, userID uint,
) (*Goal, error) {
	db := gormtx.DBFromContext(ctx, s.db).Clauses(clause.Locking{Strength: "UPDATE"})

	return takeGoal(db.Where("id = ? AND user_id = ?", id, userID))
}

// FindByID は、所有者を問わず目標を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: 目標の識別子
//
// 戻り値:
//   - *Goal: 目標
//   - error: 失敗の内容
//
// エラー:
//   - ErrGoalNotFound: 目標が無い
func (s *GoalStore) FindByID(ctx context.Context, id uint) (*Goal, error) {
	return takeGoal(gormtx.DBFromContext(ctx, s.db).Where("id = ?", id))
}

// FindSummaryByIDAndUserID は、利用者の目標を、タスクを取得せずに返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: 目標の識別子
//   - userID: 利用者の識別子
//
// 戻り値:
//   - *Goal: 目標
//   - error: 失敗の内容
//
// エラー:
//   - ErrGoalNotFound: 目標が無い
func (s *GoalStore) FindSummaryByIDAndUserID(
	ctx context.Context, id, userID uint,
) (*Goal, error) {
	return takeGoal(gormtx.DBFromContext(ctx, s.db).Where("id = ? AND user_id = ?", id, userID))
}

// FindByUserIDAndDueDateRange は、期限日が指定の期間にある利用者の目標を返します。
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
//   - []Goal: 目標の一覧
//   - error: 失敗の内容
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

// takeGoal は、query の条件に一致する目標を1件返します。
//
// 引数:
//   - query: 検索の条件
//
// 戻り値:
//   - *Goal: 目標
//   - error: 失敗の内容
//
// エラー:
//   - ErrGoalNotFound: 一致する目標が無い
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
