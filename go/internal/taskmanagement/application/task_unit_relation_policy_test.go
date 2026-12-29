package application_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func TestTaskUnitRelationPolicy_Decide(t *testing.T) {
	tests := []struct {
		name    string
		current []uint
		desired []uint
		started []uint
		add     []uint
		remove  []uint
		wantErr error
	}{
		{name: "差分", current: []uint{1, 2}, desired: []uint{2, 3},
			add: []uint{3}, remove: []uint{1}},
		{name: "開始済みを外す", current: []uint{1, 2}, desired: []uint{2},
			started: []uint{1}, wantErr: application.ErrStartedUnitCannotBeRemoved},
		{name: "開始済みを残す", current: []uint{1, 2}, desired: []uint{1},
			started: []uint{1}, add: []uint{}, remove: []uint{2}},
		{name: "変化なし", current: []uint{1, 2}, desired: []uint{2, 1},
			started: []uint{1}, add: []uint{}, remove: []uint{}},
	}

	policy := application.NewTaskUnitRelationPolicy()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			add, remove, err := policy.Decide(application.NewUnitIDSet(tt.current),
				application.NewUnitIDSet(tt.desired), application.NewUnitIDSet(tt.started))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Decide() error = %v, want %v", err, tt.wantErr)
			}
			if !slices.Equal(add.Slice(), tt.add) || !slices.Equal(remove.Slice(), tt.remove) {
				t.Errorf("Decide() = %v, %v, want %v, %v",
					add.Slice(), remove.Slice(), tt.add, tt.remove)
			}
		})
	}
}
