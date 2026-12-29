package application

import "context"

// UnitIDSet は、単元の識別子の並びです。重複した指定を判定できるように、重複を取り除きません。
type UnitIDSet []uint

// UnitRef は、単元と所属コースの情報です。
type UnitRef struct {
	ID                uint
	CourseID          uint
	UnitName          string
	CourseLevelNumber int
	CourseLevelName   string
}

// GoalDirectory は、目標を管理する Context への参照です。
type GoalDirectory interface {
	// IsOwnedByUser は、目標が利用者のものかを返します。
	IsOwnedByUser(ctx context.Context, goalID, userID uint) (bool, error)
}

// UnitDirectory は、単元を管理する Context への参照です。
type UnitDirectory interface {
	// ExistsAll は、unitIDs の単元がすべて存在するかを返します。重複がある場合は偽です。
	ExistsAll(ctx context.Context, unitIDs UnitIDSet) (bool, error)
	// FindUnitsByIDs は、unitIDs の単元の情報を返します。
	FindUnitsByIDs(ctx context.Context, unitIDs UnitIDSet) ([]UnitRef, error)
}
