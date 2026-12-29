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
	IsOwnedByUser(ctx context.Context, goalID, userID uint) (bool, error)
	// FindDueDate は、利用者の目標の期限日を返します。目標が無い場合は found が偽です。
	// 期限日が未設定の場合は dueDate が nil です。
	FindDueDate(
		ctx context.Context, goalID, userID uint,
	) (dueDate *time.Time, found bool, err error)
}

// UnitDirectory は、学習内容を管理する Context への参照です。
type UnitDirectory interface {
	// ExistsAll は、unitIDs の単元がすべて存在するかを返します。
	ExistsAll(ctx context.Context, unitIDs UnitIDSet) (bool, error)
	// FindUnitsByIDs は、unitIDs の単元の情報を返します。存在しない識別子は含みません。
	// 教科の名前は取得しません。
	FindUnitsByIDs(ctx context.Context, unitIDs UnitIDSet) ([]UnitRef, error)
	// FindUnitsWithSubjectsByIDs は、FindUnitsByIDs の情報に教科の名前を加えて返します。
	FindUnitsWithSubjectsByIDs(ctx context.Context, unitIDs UnitIDSet) ([]UnitRef, error)
}

// StartedUnitDirectory は、解答を管理する Context への参照です。
type StartedUnitDirectory interface {
	// FindStartedUnitIDsByTaskID は、利用者がタスクで学習を開始した単元を返します。
	FindStartedUnitIDsByTaskID(ctx context.Context, taskID, userID uint) (UnitIDSet, error)
}

// GoalStatusReevaluator は、目標の状態の再評価への参照です。
type GoalStatusReevaluator interface {
	// ReevaluateGoalStatus は、目標の状態を再評価します。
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

// Slice は、識別子を昇順で返します。空の場合は空のスライスです。
func (s UnitIDSet) Slice() []uint {
	ids := slices.AppendSeq(make([]uint, 0, len(s)), maps.Keys(s))
	slices.Sort(ids)

	return ids
}
