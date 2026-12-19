package gormrepo_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// findFixture は、検索系のテストで使う、退会していないユーザーと退会済みのユーザーです。
type findFixture struct {
	repo    repository.AccountRepository
	db      *gorm.DB
	refs    refs
	sfx     string // 一意制約のある列の値に付ける接尾辞
	sentAt  time.Time
	active  uint
	deleted uint
}

func newFindFixture(t *testing.T) *findFixture {
	t.Helper()

	db, r := setup(t)
	sfx := testdb.Unique(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	sentAt := now.Add(-time.Hour)

	return &findFixture{
		repo: gormrepo.NewAccountRepository(db), db: db, refs: r, sfx: sfx, sentAt: sentAt,
		active: insertUser(t, db, r, map[string]any{
			"email": "active" + sfx + "@example.com", "student_number": "ABC-" + strings.ToUpper(sfx) + "1",
			"high_school_id": r.highSchool, "grade_id": r.grade, "password_reset_required": true,
			"reset_password_token": "digest-active" + sfx, "reset_password_sent_at": sentAt,
			"jti": "jti-active" + sfx,
		}),
		deleted: insertUser(t, db, r, map[string]any{
			"email": "deleted" + sfx + "@example.com", "student_number": "ABC-" + strings.ToUpper(sfx) + "2",
			"reset_password_token": "digest-deleted" + sfx, "reset_password_sent_at": sentAt,
			"deleted_at": now,
		}),
	}
}

func (f *findFixture) studentNumber(n int) string {
	return "ABC-" + strings.ToUpper(f.sfx) + string(rune('0'+n))
}

func TestAccountRepository_FindByID(t *testing.T) {
	f := newFindFixture(t)
	ctx := context.Background()

	t.Run("存在するアカウントを返す", func(t *testing.T) {
		got, err := f.repo.FindByID(ctx, f.active)
		if err != nil {
			t.Fatalf("FindByID() error = %v", err)
		}

		if got.ID != f.active || got.Email.String() != "active"+f.sfx+"@example.com" ||
			got.PasswordHash != "hash" || got.UserRoleID != f.refs.roles[1] ||
			got.JTI != "jti-active"+f.sfx ||
			got.HighSchoolID == nil || *got.HighSchoolID != f.refs.highSchool ||
			got.GradeID == nil || *got.GradeID != f.refs.grade ||
			got.StudentNumber == nil || got.StudentNumber.String() != f.studentNumber(1) ||
			!got.PasswordResetRequired || got.ActivatedAt != nil || got.DeletedAt != nil ||
			got.ResetToken == nil || got.ResetToken.TokenDigest != "digest-active"+f.sfx ||
			!got.ResetToken.IssuedAt.Equal(f.sentAt) {
			t.Errorf("FindByID() = %+v", got)
		}
	})

	t.Run("退会済みはErrAccountNotFound", func(t *testing.T) {
		if _, err := f.repo.FindByID(ctx, f.deleted); !errors.Is(err, domainerrors.ErrAccountNotFound) {
			t.Errorf("error = %v, want ErrAccountNotFound", err)
		}
	})

	t.Run("存在しないIDはErrAccountNotFound", func(t *testing.T) {
		_, err := f.repo.FindByID(ctx, f.deleted+1000)
		if !errors.Is(err, domainerrors.ErrAccountNotFound) {
			t.Errorf("error = %v, want ErrAccountNotFound", err)
		}
	})

	t.Run("DBに不正なメールアドレスがあるとエラー", func(t *testing.T) {
		id := insertUser(t, f.db, f.refs, map[string]any{"email": "not-an-email"})

		_, err := f.repo.FindByID(ctx, id)
		if err == nil || errors.Is(err, domainerrors.ErrAccountNotFound) {
			t.Errorf("error = %v, want ErrAccountNotFound以外のエラー", err)
		}
	})

	t.Run("DBに不正な生徒コードがあるとエラー", func(t *testing.T) {
		id := insertUser(t, f.db, f.refs, map[string]any{"student_number": "abc"})

		_, err := f.repo.FindByID(ctx, id)
		if err == nil || errors.Is(err, domainerrors.ErrAccountNotFound) {
			t.Errorf("error = %v, want ErrAccountNotFound以外のエラー", err)
		}
	})
}

func TestAccountRepository_FindByEmail(t *testing.T) {
	f := newFindFixture(t)
	ctx := context.Background()

	t.Run("大文字小文字を区別せず見つかる", func(t *testing.T) {
		got, err := f.repo.FindByEmail(ctx, mustEmail(t, "ACTIVE"+f.sfx+"@example.com"))
		if err != nil || got.ID != f.active {
			t.Errorf("FindByEmail() = %v, %v, want ID %d", got, err, f.active)
		}
	})

	t.Run("退会済みは除外される", func(t *testing.T) {
		_, err := f.repo.FindByEmail(ctx, mustEmail(t, "deleted"+f.sfx+"@example.com"))
		if !errors.Is(err, domainerrors.ErrAccountNotFound) {
			t.Errorf("error = %v, want ErrAccountNotFound", err)
		}
	})

	t.Run("存在しないメールアドレスはErrAccountNotFound", func(t *testing.T) {
		_, err := f.repo.FindByEmail(ctx, mustEmail(t, "none"+f.sfx+"@example.com"))
		if !errors.Is(err, domainerrors.ErrAccountNotFound) {
			t.Errorf("error = %v, want ErrAccountNotFound", err)
		}
	})
}

func TestAccountRepository_FindByResetToken(t *testing.T) {
	f := newFindFixture(t)
	ctx := context.Background()

	t.Run("ダイジェストで見つかる", func(t *testing.T) {
		got, err := f.repo.FindByResetToken(ctx, "digest-active"+f.sfx)
		if err != nil || got.ID != f.active {
			t.Errorf("FindByResetToken() = %v, %v, want ID %d", got, err, f.active)
		}
	})

	t.Run("退会済みも検索できる", func(t *testing.T) {
		got, err := f.repo.FindByResetToken(ctx, "digest-deleted"+f.sfx)
		if err != nil {
			t.Fatalf("FindByResetToken() error = %v", err)
		}
		if got.ID != f.deleted || !got.IsDeleted() {
			t.Errorf("FindByResetToken() = %+v, want 退会済みのID %d", got, f.deleted)
		}
	})

	t.Run("存在しないダイジェストはErrAccountNotFound", func(t *testing.T) {
		_, err := f.repo.FindByResetToken(ctx, "digest-none"+f.sfx)
		if !errors.Is(err, domainerrors.ErrAccountNotFound) {
			t.Errorf("error = %v, want ErrAccountNotFound", err)
		}
	})
}

func TestAccountRepository_FindByStudentNumber(t *testing.T) {
	f := newFindFixture(t)
	ctx := context.Background()

	t.Run("存在する生徒コードで見つかる", func(t *testing.T) {
		got, err := f.repo.FindByStudentNumber(ctx, f.studentNumber(1))
		if err != nil || got.ID != f.active {
			t.Errorf("FindByStudentNumber() = %v, %v, want ID %d", got, err, f.active)
		}
	})

	t.Run("退会済みは除外される", func(t *testing.T) {
		_, err := f.repo.FindByStudentNumber(ctx, f.studentNumber(2))
		if !errors.Is(err, domainerrors.ErrAccountNotFound) {
			t.Errorf("error = %v, want ErrAccountNotFound", err)
		}
	})

	t.Run("存在しない生徒コードはErrAccountNotFound", func(t *testing.T) {
		_, err := f.repo.FindByStudentNumber(ctx, f.studentNumber(9))
		if !errors.Is(err, domainerrors.ErrAccountNotFound) {
			t.Errorf("error = %v, want ErrAccountNotFound", err)
		}
	})
}
