package application

// TaskUnitRelationPolicy は、タスクに紐づく単元を指定の集合へ合わせてよいかを判定します。
type TaskUnitRelationPolicy struct{}

// NewTaskUnitRelationPolicy は TaskUnitRelationPolicy を返します。
func NewTaskUnitRelationPolicy() *TaskUnitRelationPolicy {
	return &TaskUnitRelationPolicy{}
}

// Decide は、current を desired にするために追加する単元と外す単元を返します。
// 学習を開始した単元（started）を外すことになる場合は ErrStartedUnitCannotBeRemoved です。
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
func difference(a, b UnitIDSet) UnitIDSet {
	diff := UnitIDSet{}
	for id := range a {
		if _, ok := b[id]; !ok {
			diff[id] = struct{}{}
		}
	}

	return diff
}
