package valueobject_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

func TestJudgement_IsCorrect(t *testing.T) {
	tests := []struct {
		name              string
		selected, correct int
		want              bool
	}{
		{name: "番号が一致すれば正解", selected: 2, correct: 2, want: true},
		{name: "番号が異なれば不正解", selected: 1, correct: 2, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := valueobject.NewJudgement(tt.selected, tt.correct).IsCorrect()
			if got != tt.want {
				t.Errorf("IsCorrect() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewJudgement(t *testing.T) {
	j := valueobject.NewJudgement(3, 4)

	if j.SelectedAnswer() != 3 || j.CorrectAnswer() != 4 {
		t.Errorf("Judgement = (%d, %d), want (3, 4)", j.SelectedAnswer(), j.CorrectAnswer())
	}
}
