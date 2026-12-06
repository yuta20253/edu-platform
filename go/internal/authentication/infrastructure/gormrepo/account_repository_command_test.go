package gormrepo_test

import (
	"context"
	"errors"
	"testing"
	"time"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestAccountRepository_Create(t *testing.T) {
	db, refs := setupTestDB(t)
	repo := gormrepo.NewAccountRepository(db)
	email := "new" + testdb.Unique(t) + "@example.com"

	params := repository.CreateAccountParams{
		Email: mustEmail(t, email), PasswordHash: "hash-new", UserRoleID: refs.roles[2],
		HighSchoolID: &refs.highSchool, GradeID: &refs.grade, Name: "山田太郎", NameKana: "ヤマダタロウ",
	}

	t.Run("activated_atを設定せず、jtiを発行して作成する", func(t *testing.T) {
		got, err := repo.Create(context.Background(), params)
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		row := reload(t, db, got.ID)
		if row.Email != email || row.EncryptedPassword != "hash-new" ||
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
	sfx := testdb.Unique(t)

	t.Run("ActivateProvisionalAccountが氏名・パスワード・activated_atなどを更新する", func(t *testing.T) {
		u := insertUser(t, db, refs, gormrepo.UserModel{PasswordResetRequired: true, Name: ptr("仮")})
		at := time.Now().UTC().Truncate(time.Microsecond)

		err := repo.ActivateProvisionalAccount(ctx, u.ID, repository.ActivateAccountParams{
			Email: mustEmail(t, "activated"+sfx+"@example.com"), PasswordHash: "hash-2",
			Name: "山田", NameKana: "ヤマダ", ActivatedAt: at,
		})
		if err != nil {
			t.Fatalf("ActivateProvisionalAccount() error = %v", err)
		}

		row := reload(t, db, u.ID)
		if row.Email != "activated"+sfx+"@example.com" || row.EncryptedPassword != "hash-2" ||
			*row.Name != "山田" || *row.NameKana != "ヤマダ" || row.PasswordResetRequired ||
			row.ActivatedAt == nil || !row.ActivatedAt.Equal(at) {
			t.Errorf("row = %+v", row)
		}
	})

	t.Run("UpdateJTIはjtiのみ更新する", func(t *testing.T) {
		u := insertUser(t, db, refs, gormrepo.UserModel{})

		if err := repo.UpdateJTI(ctx, u.ID, "new-jti"+sfx); err != nil {
			t.Fatalf("UpdateJTI() error = %v", err)
		}

		row := reload(t, db, u.ID)
		if row.JTI != "new-jti"+sfx || row.EncryptedPassword != u.EncryptedPassword {
			t.Errorf("row = %+v", row)
		}
	})

	t.Run("SaveResetTokenがダイジェストと発行日時を保存する", func(t *testing.T) {
		u := insertUser(t, db, refs, gormrepo.UserModel{})
		at := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)

		if err := repo.SaveResetToken(ctx, u.ID, "digest-1"+sfx, at); err != nil {
			t.Fatalf("SaveResetToken() error = %v", err)
		}

		row := reload(t, db, u.ID)
		if *row.ResetPasswordToken != "digest-1"+sfx || !row.ResetPasswordSentAt.Equal(at) {
			t.Errorf("row = %+v", row)
		}
	})
}

func TestAccountRepository_UpdatePasswordAndConsumeResetToken(t *testing.T) {
	db, refs := setupTestDB(t)
	repo := gormrepo.NewAccountRepository(db)
	sentAt := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
	sfx := testdb.Unique(t)

	tests := []struct {
		name         string
		token        string
		wantRequired bool
	}{
		{name: "passwordResetRequiredに偽を渡すと偽へ更新される", token: "digest-1" + sfx, wantRequired: false},
		{name: "真を渡すと真のまま維持される", token: "digest-2" + sfx, wantRequired: true},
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
