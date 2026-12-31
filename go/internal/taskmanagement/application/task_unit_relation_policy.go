package application

import "maps"

// TaskUnitRelationPolicy は、タスクに紐づく単元を指定の集合へ合わせてよいかを判定します。
type TaskUnitRelationPolicy struct{}

// NewTaskUnitRelationPolicy は TaskUnitRelationPolicy を返します。
func NewTaskUnitRelationPolicy() *TaskUnitRelationPolicy {
	return &TaskUnitRelationPolicy{}
}

// Decide は、current を desired にするために追加する単元と外す単元を返します。
//
// 引数:
//   - current: 今の単元
//   - desired: 指定の単元
//   - started: 学習を開始した単元
//
// 戻り値:
//   - UnitIDSet: 追加する単元
//   - UnitIDSet: 外す単元
//   - error: 失敗の内容
//
// エラー:
//   - ErrStartedUnitCannotBeRemoved: 学習を開始した単元を外すことになる
func (p *TaskUnitRelationPolicy) Decide(
	current, desired, started UnitIDSet,
) (add, remove UnitIDSet, err error) {
	remove = difference(current, desired)
	for id := range remove {
		if _, ok := started[id]; ok {
			return nil, nil, ErrStartedUnitCannotBeRemoved
		}
	}

	return difference(desired, current), remove, nil
}

// difference は、a にあって b に無い識別子を返します。
//
// 引数:
//   - a: 引かれる集合
//   - b: 引く集合
//
// 戻り値:
//   - UnitIDSet: 差の集合
func difference(a, b UnitIDSet) UnitIDSet {
	diff := maps.Clone(a)
	for id := range b {
		delete(diff, id)
	}

	return diff
}
