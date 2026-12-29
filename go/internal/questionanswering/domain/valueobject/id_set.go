// Package valueobject は、question-answering Context の値の型を提供します。
package valueobject

import (
	"maps"
	"slices"
)

// UnitIDSet は、単元の識別子の集合です。
type UnitIDSet map[uint]struct{}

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
