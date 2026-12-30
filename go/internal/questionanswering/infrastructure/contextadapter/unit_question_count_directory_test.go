package contextadapter_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/contextadapter"
)

var _ application.UnitQuestionCountDirectory = (*contextadapter.UnitQuestionCountDirectory)(nil)

func TestUnitQuestionCountDirectory(t *testing.T) {
	e := newEnv(t)
	directory := contextadapter.NewUnitQuestionCountDirectory(curriculum.NewContext(e.tx, nil))
	other := e.unit(t)
	e.question(t, e.unitID)
	e.question(t, e.unitID)
	e.question(t, other)
	ids := valueobject.NewUnitIDSet([]uint{e.unitID, other})

	got, err := directory.CountQuestions(t.Context(), ids)
	if err != nil || got != 3 {
		t.Errorf("CountQuestions() = %d, %v, want 3", got, err)
	}

	if _, err = directory.CountQuestions(canceled(), ids); err == nil {
		t.Error("CountQuestions() error = nil, want error")
	}
}
