package valueobject_test

import (
	"errors"
	"testing"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/valueobject"
)

func TestNewGradeScope(t *testing.T) {
	t.Run("own_gradeとall_gradesを生成できる", func(t *testing.T) {
		tests := []struct {
			raw           string
			wantAllGrades bool
		}{
			{raw: "own_grade", wantAllGrades: false},
			{raw: "all_grades", wantAllGrades: true},
		}

		for _, tt := range tests {
			got, err := valueobject.NewGradeScope(tt.raw)
			if err != nil {
				t.Fatalf("NewGradeScope(%q) error = %v, want nil", tt.raw, err)
			}
			if got.String() != tt.raw {
				t.Errorf("String() = %q, want %q", got.String(), tt.raw)
			}
			if got.IsAllGrades() != tt.wantAllGrades {
				t.Errorf("IsAllGrades() = %v, want %v", got.IsAllGrades(), tt.wantAllGrades)
			}
		}
	})

	t.Run("許容値以外はエラー", func(t *testing.T) {
		for _, raw := range []string{"", "OWN_GRADE", "all_grade", " own_grade", "0", "1"} {
			_, err := valueobject.NewGradeScope(raw)
			if !errors.Is(err, domainerrors.ErrInvalidGradeScope) {
				t.Errorf("NewGradeScope(%q) error = %v, want ErrInvalidGradeScope", raw, err)
			}
		}
	})
}
