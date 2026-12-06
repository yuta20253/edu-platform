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

func TestAccountRepository_Create(t *testing.T) {
	db, refs := setupTestDB(t)
	repo := gormrepo.NewAccountRepository(db)

	params := repository.CreateAccountParams{
		Email: mustEmail(t, "new@example.com"), PasswordHash: "hash-new", UserRoleID: refs.roles[2],
		HighSchoolID: &refs.highSchool, GradeID: &refs.grade, Name: "山田太郎", NameKana: "ヤマダタロウ",
	}

	t.Run("activated_atを設定せず、jtiを発行して作成する", func(t *testing.T) {
		got, err := repo.Create(context.Background(), params)
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		row := reload(t, db, got.ID)
		if row.Email != "new@example.com" || row.EncryptedPassword != "hash-new" ||
			*row.UserRoleID != refs.roles[2] || *row.HighSchoolID != refs.highSchool ||
			*row.GradeID != refs.grade || *row.Name != "山田太郎" || *row.NameKana != "ヤマダタロウ" ||
			row.JTI == "" || row.ActivatedAt != nil || row.PasswordResetRequired {
			t.Errorf("row = %+v", row)
		}

		if got.JTI != row.JTI || got.ActivatedAt != nil {
			t.Errorf("got = %+v", got)
		}
	})

	t.Run("メールアドレスが重複するとErrEmailAlreadyTaken", func(t *testing.T) {
		_, err := repo.Create(context.Background(), params)
		if !errors.Is(err, domainerrors.ErrEmailAlreadyTaken) {
			t.Errorf("Create() error = %v, want ErrEmailAlreadyTaken", err)
		}
	})
}

func TestAccountRepository_Updates(t *testing.T) {
	db, refs := setupTestDB(t)
	repo := gormrepo.NewAccountRepository(db)
	ctx := context.Background()

	t.Run("ActivateProvisionalAccountが氏名・パスワード・activated_atなどを更新する", func(t *testing.T) {
		u := insertUser(t, db, refs, gormrepo.UserModel{PasswordResetRequired: true, Name: ptr("仮")})
		at := time.Now().UTC().Truncate(time.Microsecond)

		err := repo.ActivateProvisionalAccount(ctx, u.ID, repository.ActivateAccountParams{
			Email: mustEmail(t, "activated@example.com"), PasswordHash: "hash-2",
			Name: "山田", NameKana: "ヤマダ", ActivatedAt: at,
		})
		if err != nil {
			t.Fatalf("ActivateProvisionalAccount() error = %v", err)
		}

		row := reload(t, db, u.ID)
		if row.Email != "activated@example.com" || row.EncryptedPassword != "hash-2" ||
			*row.Name != "山田" || *row.NameKana != "ヤマダ" || row.PasswordResetRequired ||
			row.ActivatedAt == nil || !row.ActivatedAt.Equal(at) {
			t.Errorf("row = %+v", row)
		}
	})

	t.Run("UpdateJTIはjtiのみ更新する", func(t *testing.T) {
		u := insertUser(t, db, refs, gormrepo.UserModel{})

		if err := repo.UpdateJTI(ctx, u.ID, "new-jti"); err != nil {
			t.Fatalf("UpdateJTI() error = %v", err)
		}

		row := reload(t, db, u.ID)
		if row.JTI != "new-jti" || row.EncryptedPassword != u.EncryptedPassword {
			t.Errorf("row = %+v", row)
		}
	})

	t.Run("SaveResetTokenがダイジェストと発行日時を保存する", func(t *testing.T) {
		u := insertUser(t, db, refs, gormrepo.UserModel{})
		at := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)

		if err := repo.SaveResetToken(ctx, u.ID, "digest-1", at); err != nil {
			t.Fatalf("SaveResetToken() error = %v", err)
		}

		row := reload(t, db, u.ID)
		if *row.ResetPasswordToken != "digest-1" || !row.ResetPasswordSentAt.Equal(at) {
			t.Errorf("row = %+v", row)
		}
	})
}

func TestAccountRepository_UpdatePasswordAndConsumeResetToken(t *testing.T) {
	db, refs := setupTestDB(t)
	repo := gormrepo.NewAccountRepository(db)
	sentAt := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)

	tests := []struct {
		name         string
		token        string
		wantRequired bool
	}{
		{name: "passwordResetRequiredに偽を渡すと偽へ更新される", token: "digest-1", wantRequired: false},
		{name: "真を渡すと真のまま維持される", token: "digest-2", wantRequired: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := insertUser(t, db, refs, gormrepo.UserModel{
				PasswordResetRequired: true, ResetPasswordToken: &tt.token, ResetPasswordSentAt: &sentAt,
			})

			err := repo.UpdatePasswordAndConsumeResetToken(context.Background(), u.ID, "hash-new",
				tt.wantRequired)
			if err != nil {
				t.Fatalf("error = %v", err)
			}

			row := reload(t, db, u.ID)
			if row.EncryptedPassword != "hash-new" || row.ResetPasswordToken != nil ||
				row.ResetPasswordSentAt != nil || row.PasswordResetRequired != tt.wantRequired {
				t.Errorf("row = %+v", row)
			}
		})
	}
}
