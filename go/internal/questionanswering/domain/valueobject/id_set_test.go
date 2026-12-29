package valueobject_test

import (
	"slices"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

func TestUnitIDSet(t *testing.T) {
	tests := []struct {
		name string
		ids  []uint
		want []uint
	}{
		{name: "昇順で返す", ids: []uint{3, 1, 2}, want: []uint{1, 2, 3}},
		{name: "重複を除く", ids: []uint{2, 1, 2}, want: []uint{1, 2}},
		{name: "空", ids: nil, want: []uint{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := valueobject.NewUnitIDSet(tt.ids).Slice()
			if got == nil || !slices.Equal(got, tt.want) {
				t.Errorf("Slice() = %#v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewQuestionIDSet(t *testing.T) {
	tests := []struct {
		name string
		ids  []uint
		want []uint
	}{
		{name: "昇順で返す", ids: []uint{3, 1, 2}, want: []uint{1, 2, 3}},
		{name: "重複を除く", ids: []uint{2, 1, 2}, want: []uint{1, 2}},
		{name: "空", ids: nil, want: []uint{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := valueobject.NewQuestionIDSet(tt.ids).Slice()
			if got == nil || !slices.Equal(got, tt.want) {
				t.Errorf("Slice() = %#v, want %v", got, tt.want)
			}
		})
	}
}
