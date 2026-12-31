package service_test

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

func TestAnswerJudgePolicy_JudgeAnswer(t *testing.T) {
	tests := []struct {
		name     string
		selected int
		correct  string
		want     valueobject.Judgement
	}{
		{name: "正解", selected: 2, correct: "2", want: valueobject.NewJudgement(2, 2)},
		{name: "不正解", selected: 1, correct: "3", want: valueobject.NewJudgement(1, 3)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.NewAnswerJudgePolicy().JudgeAnswer(tt.selected, tt.correct)
			if err != nil || got != tt.want {
				t.Errorf("JudgeAnswer() = %+v, %v, want %+v", got, err, tt.want)
			}
		})
	}
}

func TestAnswerJudgePolicy_JudgeAnswer_変換できない(t *testing.T) {
	for _, correct := range []string{"", "A", "1.5", "2番"} {
		t.Run(correct, func(t *testing.T) {
			_, err := service.NewAnswerJudgePolicy().JudgeAnswer(1, correct)
			if !errors.Is(err, domain.ErrInvalidCorrectAnswer) {
				t.Errorf("JudgeAnswer(1, %q) error = %v, want ErrInvalidCorrectAnswer", correct, err)
			}
		})
	}
}
