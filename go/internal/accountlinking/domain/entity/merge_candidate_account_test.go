package entity

import (
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/valueobject"
)

func newCandidate(
	t *testing.T, passwordResetRequired bool, deletedAt *time.Time,
) *MergeCandidateAccount {
	t.Helper()

	studentNumber, err := valueobject.NewStudentNumber("ABC-123")
	if err != nil {
		t.Fatalf("NewStudentNumber() error = %v", err)
	}
	highSchoolID, gradeID, schoolClassID := uint(10), uint(20), uint(30)

	got, err := NewMergeCandidateAccount(
		1, &highSchoolID, &gradeID, &schoolClassID, studentNumber, passwordResetRequired, deletedAt)
	if err != nil {
		t.Fatalf("NewMergeCandidateAccount() error = %v", err)
	}

	return got
}

func TestNewMergeCandidateAccount(t *testing.T) {
	t.Run("指定した値を持つ", func(t *testing.T) {
		got := newCandidate(t, true, nil)

		if got.ID() != 1 || got.StudentNumber().String() != "ABC-123" {
			t.Errorf("ID = %d, StudentNumber = %q", got.ID(), got.StudentNumber().String())
		}
		if got.HighSchoolID() == nil || *got.HighSchoolID() != 10 ||
			got.GradeID() == nil || *got.GradeID() != 20 ||
			got.SchoolClassID() == nil || *got.SchoolClassID() != 30 {
			t.Errorf("学籍情報 = %v, %v, %v", got.HighSchoolID(), got.GradeID(), got.SchoolClassID())
		}
	})

	t.Run("学籍情報は未設定でもよい", func(t *testing.T) {
		got, err := NewMergeCandidateAccount(1, nil, nil, nil, valueobject.StudentNumber{}, true, nil)

		if err != nil || got.HighSchoolID() != nil || got.GradeID() != nil || got.SchoolClassID() != nil {
			t.Errorf("got = %+v, %v", got, err)
		}
	})

	t.Run("IDが0はエラー", func(t *testing.T) {
		_, err := NewMergeCandidateAccount(0, nil, nil, nil, valueobject.StudentNumber{}, true, nil)

		if err == nil {
			t.Error("error = nil, want error")
		}
	})
}

func TestMergeCandidateAccount_IsUnused(t *testing.T) {
	deleted := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name                  string
		passwordResetRequired bool
		deletedAt             *time.Time
		want                  bool
	}{
		{name: "再設定が必要で未削除", passwordResetRequired: true, want: true},
		{name: "再設定が不要", passwordResetRequired: false},
		{name: "削除済み", passwordResetRequired: true, deletedAt: &deleted},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := newCandidate(t, tt.passwordResetRequired, tt.deletedAt).IsUnused()

			if got != tt.want {
				t.Errorf("IsUnused() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMergeCandidateAccount_MarkMerged(t *testing.T) {
	now := time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC)

	t.Run("削除日時を設定する", func(t *testing.T) {
		candidate := newCandidate(t, true, nil)

		if err := candidate.MarkMerged(now); err != nil {
			t.Fatalf("MarkMerged() error = %v", err)
		}
		if candidate.deletedAt == nil || !candidate.deletedAt.Equal(now) {
			t.Errorf("deletedAt = %v, want %v", candidate.deletedAt, now)
		}
		if candidate.IsUnused() {
			t.Error("IsUnused() = true, want false")
		}
	})

	t.Run("削除済みはエラーで日時を変えない", func(t *testing.T) {
		candidate := newCandidate(t, true, &now)

		if err := candidate.MarkMerged(now.Add(time.Hour)); err == nil {
			t.Fatal("error = nil, want error")
		}
		if !candidate.deletedAt.Equal(now) {
			t.Errorf("deletedAt = %v, want %v", candidate.deletedAt, now)
		}
	})
}
