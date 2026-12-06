package gormrepo_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestAccountRepository_Create_DBError(t *testing.T) {
	repo := gormrepo.NewAccountRepository(openClosedDB(t))

	_, err := repo.Create(context.Background(), repository.CreateAccountParams{
		Email: mustEmail(t, "e"+testdb.Unique(t)+"@example.com"), PasswordHash: "h", UserRoleID: 1,
	})
	if err == nil || !strings.Contains(err.Error(), "アカウントの作成に失敗しました") {
		t.Errorf("Create() error = %v, want アカウントの作成に失敗しました", err)
	}

	if errors.Is(err, domainerrors.ErrEmailAlreadyTaken) {
		t.Errorf("重複以外のエラーを ErrEmailAlreadyTaken にしてはいけません: %v", err)
	}
}

func TestAccountRepository_Update_DBError(t *testing.T) {
	repo := gormrepo.NewAccountRepository(openClosedDB(t))
	ctx := context.Background()

	err := repo.UpdateJTI(ctx, 1, "jti")
	if err == nil || !strings.Contains(err.Error(), "jtiの更新に失敗しました") {
		t.Errorf("UpdateJTI() error = %v, want jtiの更新に失敗しました", err)
	}

	if errors.Is(err, domainerrors.ErrEmailAlreadyTaken) {
		t.Errorf("ErrEmailAlreadyTaken になってはいけません: %v", err)
	}
}

func TestAccountRepository_Update_NonEmailDuplicate(t *testing.T) {
	db, refs := setupTestDB(t)
	repo := gormrepo.NewAccountRepository(db)
	ctx := context.Background()
	a := insertUser(t, db, refs, gormrepo.UserModel{})
	b := insertUser(t, db, refs, gormrepo.UserModel{})

	tests := []struct {
		name    string
		call    func() error
		wantMsg string
	}{
		{name: "jtiの重複はErrEmailAlreadyTakenにせず包み直す",
			call:    func() error { return repo.UpdateJTI(ctx, b.ID, a.JTI) },
			wantMsg: "jtiの更新に失敗しました"},
		{name: "リセットトークンの重複はErrEmailAlreadyTakenにせず包み直す",
			call: func() error {
				if err := repo.SaveResetToken(ctx, a.ID, "digest", time.Now()); err != nil {
					t.Fatalf("SaveResetToken() error = %v", err)
				}

				return repo.SaveResetToken(ctx, b.ID, "digest", time.Now())
			},
			wantMsg: "リセットトークンの保存に失敗しました"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			if err == nil || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Fatalf("error = %v, want %q", err, tt.wantMsg)
			}

			if errors.Is(err, domainerrors.ErrEmailAlreadyTaken) {
				t.Errorf("ErrEmailAlreadyTaken になってはいけません: %v", err)
			}
		})
	}
}
