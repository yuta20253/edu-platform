// Package valueobject は、question-answering Context の値の型を提供します。
package valueobject

import (
	"maps"
	"slices"
)

// UnitIDSet は、単元の識別子の集合です。
type UnitIDSet map[uint]struct{}

// QuestionIDSet は、問題の識別子の集合です。
type QuestionIDSet map[uint]struct{}

// NewQuestionIDSet は、ids を重複なく持つ QuestionIDSet を返します。
func NewQuestionIDSet(ids []uint) QuestionIDSet {
	set := make(QuestionIDSet, len(ids))
	for _, id := range ids {
		set[id] = struct{}{}
	}

	return set
}

// Slice は、識別子を昇順で返します。
//
// 戻り値:
//   - []uint: 識別子の一覧。空の場合は空のスライス
func (s QuestionIDSet) Slice() []uint { return sortedIDs(s) }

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
func (s UnitIDSet) Slice() []uint { return sortedIDs(s) }

func sortedIDs(set map[uint]struct{}) []uint {
	ids := slices.AppendSeq(make([]uint, 0, len(set)), maps.Keys(set))
	slices.Sort(ids)

	return ids
}
