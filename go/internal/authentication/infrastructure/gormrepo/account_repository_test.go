package gormrepo_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
)

func mustEmail(t *testing.T, raw string) valueobject.Email {
	t.Helper()

	email, err := valueobject.NewEmail(raw)
	if err != nil {
		t.Fatalf("NewEmail() error = %v", err)
	}

	return email
}

// findFixture は検索系のテストで使う、退会していないユーザーと退会済みのユーザーです。
type findFixture struct {
	db      *gorm.DB
	repo    repository.AccountRepository
	refs    testRefs
	active  gormrepo.UserModel
	deleted gormrepo.UserModel
	sentAt  time.Time
}

func newFindFixture(t *testing.T) *findFixture {
	t.Helper()

	db, refs := setupTestDB(t)
	now := time.Now().UTC()
	sentAt := now.Add(-time.Hour).Truncate(time.Microsecond)

	return &findFixture{
		db: db, repo: gormrepo.NewAccountRepository(db), refs: refs, sentAt: sentAt,
		active: insertUser(t, db, refs, gormrepo.UserModel{
			Email: "active@example.com", StudentNumber: ptr("ABC-123"),
			HighSchoolID: &refs.highSchool, GradeID: &refs.grade,
			ResetPasswordToken: ptr("digest-active"), ResetPasswordSentAt: &sentAt,
			PasswordResetRequired: true,
		}),
		deleted: insertUser(t, db, refs, gormrepo.UserModel{
			Email: "deleted@example.com", StudentNumber: ptr("ABC-999"),
			ResetPasswordToken: ptr("digest-deleted"), ResetPasswordSentAt: &sentAt, DeletedAt: &now,
		}),
	}
}

func TestAccountRepository_Find_Found(t *testing.T) {
	f := newFindFixture(t)
	ctx := context.Background()

	t.Run("FindByIDは退会していないアカウントをEntityに変換して返す", func(t *testing.T) {
		got, err := f.repo.FindByID(ctx, f.active.ID)
		if err != nil {
			t.Fatalf("FindByID() error = %v", err)
		}

		if got.ID != f.active.ID || got.Email.String() != "active@example.com" ||
			got.PasswordHash != "hash" || got.UserRoleID != f.refs.roles[1] || got.JTI != f.active.JTI ||
			*got.HighSchoolID != f.refs.highSchool || *got.GradeID != f.refs.grade ||
			got.StudentNumber.String() != "ABC-123" || !got.PasswordResetRequired ||
			got.ResetToken == nil || got.ResetToken.TokenDigest != "digest-active" ||
			!got.ResetToken.IssuedAt.Equal(f.sentAt) {
			t.Errorf("got = %+v", got)
		}
	})

	t.Run("FindByEmail・FindByStudentNumber・FindByResetTokenが見つかる", func(t *testing.T) {
		byEmail, err1 := f.repo.FindByEmail(ctx, mustEmail(t, "ACTIVE@example.com"))
		byNumber, err2 := f.repo.FindByStudentNumber(ctx, "ABC-123")
		byToken, err3 := f.repo.FindByResetToken(ctx, "digest-active")

		if err1 != nil || err2 != nil || err3 != nil {
			t.Fatalf("errors = %v, %v, %v", err1, err2, err3)
		}

		if byEmail.ID != f.active.ID || byNumber.ID != f.active.ID || byToken.ID != f.active.ID {
			t.Errorf("IDs = %d, %d, %d, want %d", byEmail.ID, byNumber.ID, byToken.ID, f.active.ID)
		}
	})

	t.Run("FindByResetTokenは退会済みも対象に含む", func(t *testing.T) {
		got, err := f.repo.FindByResetToken(ctx, "digest-deleted")
		if err != nil {
			t.Fatalf("FindByResetToken() error = %v", err)
		}

		if got.ID != f.deleted.ID || !got.IsDeleted() {
			t.Errorf("got = %+v", got)
		}
	})
}

func TestAccountRepository_Find_NotFound(t *testing.T) {
	f := newFindFixture(t)
	ctx := context.Background()

	tests := []struct {
		name string
		find func() error
	}{
		{name: "FindByIDは退会済みでErrAccountNotFound",
			find: func() error { _, err := f.repo.FindByID(ctx, f.deleted.ID); return err }},
		{name: "FindByIDは不存在でErrAccountNotFound",
			find: func() error { _, err := f.repo.FindByID(ctx, f.deleted.ID+1000); return err }},
		{name: "FindByEmailは退会済みを除外する", find: func() error {
			_, err := f.repo.FindByEmail(ctx, mustEmail(t, "deleted@example.com"))

			return err
		}},
		{name: "FindByEmailは不存在でErrAccountNotFound", find: func() error {
			_, err := f.repo.FindByEmail(ctx, mustEmail(t, "none@example.com"))

			return err
		}},
		{name: "FindByStudentNumberは退会済みを除外する",
			find: func() error { _, err := f.repo.FindByStudentNumber(ctx, "ABC-999"); return err }},
		{name: "FindByStudentNumberは不存在でErrAccountNotFound",
			find: func() error { _, err := f.repo.FindByStudentNumber(ctx, "ZZZ-000"); return err }},
		{name: "FindByResetTokenは不存在でErrAccountNotFound",
			find: func() error { _, err := f.repo.FindByResetToken(ctx, "digest-none"); return err }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.find(); !errors.Is(err, domainerrors.ErrAccountNotFound) {
				t.Errorf("error = %v, want ErrAccountNotFound", err)
			}
		})
	}
}
