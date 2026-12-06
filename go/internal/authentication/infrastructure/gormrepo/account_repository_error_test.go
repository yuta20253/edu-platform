package gormrepo_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
)

func TestAccountRepository_Find_DBError(t *testing.T) {
	repo := gormrepo.NewAccountRepository(openClosedDB(t))

	_, err := repo.FindByID(context.Background(), 1)
	if err == nil || !strings.Contains(err.Error(), "アカウントの検索に失敗しました") {
		t.Errorf("FindByID() error = %v, want アカウントの検索に失敗しました", err)
	}

	if errors.Is(err, domainerrors.ErrAccountNotFound) {
		t.Errorf("DBエラーを ErrAccountNotFound にしてはいけません: %v", err)
	}
}

func TestAccountRepository_Find_InvalidRow(t *testing.T) {
	db, refs := setupTestDB(t)
	repo := gormrepo.NewAccountRepository(db)

	tests := []struct {
		name    string
		set     string
		args    []any
		wantMsg string
	}{
		{name: "emailが不正", set: "email = ?", args: []any{"invalid"}, wantMsg: "users.email が不正です"},
		{name: "student_numberが不正", set: "student_number = ?", args: []any{"abc"},
			wantMsg: "users.student_number が不正です"},
		{name: "encrypted_passwordが空", set: "encrypted_password = ?", args: []any{""},
			wantMsg: "users の行が不正です"},
		{name: "user_role_idがNULL", set: "user_role_id = NULL", wantMsg: "users の行が不正です"},
		{name: "招待待ちのまま有効化済み",
			set: "password_reset_required = 1, activated_at = NOW(6)", wantMsg: "users の行が不正です"},
		{name: "reset_password_tokenが空文字",
			set:     "reset_password_token = '', reset_password_sent_at = NOW(6)",
			wantMsg: "リセットトークンが不正です"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := insertUser(t, db, refs, gormrepo.UserModel{})
			args := append(tt.args, u.ID)

			if err := db.Exec("UPDATE users SET "+tt.set+" WHERE id = ?", args...).Error; err != nil {
				t.Fatalf("不正な行の作成に失敗しました: %v", err)
			}

			_, err := repo.FindByID(context.Background(), u.ID)
			if err == nil || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("FindByID() error = %v, want %q", err, tt.wantMsg)
			}
		})
	}
}
