package application

import "time"

// DraftTaskUnit は、下書きタスクと単元の関連付けです。
type DraftTaskUnit struct {
	ID          uint
	DraftTaskID uint
	UnitID      uint
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
