package application

import (
	"context"
	"maps"
	"slices"
	"time"
)

// UnitIDSet は、単元の識別子の集合です。
type UnitIDSet map[uint]struct{}

// UnitRef は、タスクに紐づく単元の情報です。
type UnitRef struct {
	ID                uint
	CourseID          uint
	UnitName          string
	CourseLevelNumber int
	CourseLevelName   string
	CourseSubjectName string
}

// GoalDirectory は、目標を管理する Context への参照です。
type GoalDirectory interface {
	// IsOwnedByUser は、目標が利用者のものかを返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - goalID: 目標の識別子
	//   - userID: 利用者の識別子
	//
	// 戻り値:
	//   - bool: 利用者のものなら真
	//   - error: 失敗の内容
	IsOwnedByUser(ctx context.Context, goalID, userID uint) (bool, error)
	// FindDueDate は、利用者の目標の期限日を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - goalID: 目標の識別子
	//   - userID: 利用者の識別子
	//
	// 戻り値:
	//   - *time.Time: 期限日。未設定の場合は nil
	//   - bool: 目標が無い場合は偽
	//   - error: 失敗の内容
	FindDueDate(
		ctx context.Context, goalID, userID uint,
	) (dueDate *time.Time, found bool, err error)
}

// UnitDirectory は、学習内容を管理する Context への参照です。
type UnitDirectory interface {
	// ExistsAll は、unitIDs の単元がすべて存在するかを返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - unitIDs: 単元の識別子の集合
	//
	// 戻り値:
	//   - bool: すべて存在するなら真
	//   - error: 失敗の内容
	ExistsAll(ctx context.Context, unitIDs UnitIDSet) (bool, error)
	// FindUnitsByIDs は、unitIDs の単元の情報を返します。
	//
	// 概要:
	// 存在しない識別子は含みません。教科の名前は取得しません。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - unitIDs: 単元の識別子の集合
	//
	// 戻り値:
	//   - []UnitRef: 単元の情報
	//   - error: 失敗の内容
	FindUnitsByIDs(ctx context.Context, unitIDs UnitIDSet) ([]UnitRef, error)
	// FindUnitsWithSubjectsByIDs は、FindUnitsByIDs の情報に教科の名前を加えて返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - unitIDs: 単元の識別子の集合
	//
	// 戻り値:
	//   - []UnitRef: 単元の情報
	//   - error: 失敗の内容
	FindUnitsWithSubjectsByIDs(ctx context.Context, unitIDs UnitIDSet) ([]UnitRef, error)
}

// StartedUnitDirectory は、解答を管理する Context への参照です。
type StartedUnitDirectory interface {
	// FindStartedUnitIDsByTaskID は、利用者がタスクで学習を開始した単元を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - taskID: タスクの識別子
	//   - userID: 利用者の識別子
	//
	// 戻り値:
	//   - UnitIDSet: 単元の識別子の集合
	//   - error: 失敗の内容
	FindStartedUnitIDsByTaskID(ctx context.Context, taskID, userID uint) (UnitIDSet, error)
}

// GoalStatusReevaluator は、目標の状態の再評価への参照です。
type GoalStatusReevaluator interface {
	// ReevaluateGoalStatus は、目標の状態を再評価します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - goalID: 目標の識別子
	//
	// 戻り値:
	//   - error: 失敗の内容
	ReevaluateGoalStatus(ctx context.Context, goalID uint) error
}

// NewUnitIDSet は、ids を重複なく持つ UnitIDSet を返します。
func NewUnitIDSet(ids []uint) UnitIDSet {
	set := make(UnitIDSet, len(ids))
	for _, id := range ids {
		set[id] = struct{}{}
	}

	return set
}

// Slice は、識別子を昇順で返します。
//
// 戻り値:
//   - []uint: 識別子の一覧。空の場合は空のスライス
func (s UnitIDSet) Slice() []uint {
	ids := slices.AppendSeq(make([]uint, 0, len(s)), maps.Keys(s))
	slices.Sort(ids)

	return ids
}
