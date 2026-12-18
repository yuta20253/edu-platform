package entity_test

import (
	"errors"
	"testing"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

func TestAccount_Activate(t *testing.T) {
	tests := []struct {
		name                  string
		passwordResetRequired bool
		wantErr               error
	}{
		{name: "仮登録状態から有効化できる", passwordResetRequired: true},
		{name: "既に有効化済み（招待完了）ならエラー", passwordResetRequired: false,
			wantErr: domainerrors.ErrProvisionalAccountAlreadyActivated},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newTestAccount(t, tt.passwordResetRequired, nil)

			err := a.Activate(fixedNow)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Activate() error = %v, want %v", err, tt.wantErr)
			}

			if err != nil {
				return
			}

			if a.ActivatedAt == nil || !a.ActivatedAt.Equal(fixedNow) {
				t.Errorf("ActivatedAt = %v, want %v", a.ActivatedAt, fixedNow)
			}

			if a.PasswordResetRequired || a.IsProvisional() {
				t.Errorf("有効化後に仮登録・招待待ちのまま: %+v", a)
			}
		})
	}
}

func TestAccount_CompleteInvitation(t *testing.T) {
	tests := []struct {
		name         string
		roleName     string
		pendingStart bool
		wantPending  bool
		wantErr      bool
	}{
		{name: "teacherは招待待ちが解消される", roleName: valueobject.RoleNameTeacher, pendingStart: true},
		{name: "studentは招待待ちが解消される", roleName: valueobject.RoleNameStudent, pendingStart: true},
		{name: "adminは招待待ちが解消される", roleName: valueobject.RoleNameAdmin, pendingStart: true},
		{name: "既に招待完了のteacherは偽のまま", roleName: valueobject.RoleNameTeacher, pendingStart: false},
		{name: "未知のロール名（guardian）はエラーで招待待ちのまま", roleName: "guardian", pendingStart: true,
			wantPending: true, wantErr: true},
		{name: "定数と違うロール名（大文字）もエラーで招待待ちのまま", roleName: "Teacher", pendingStart: true,
			wantPending: true, wantErr: true},
		{name: "roleNameが空だとエラー", roleName: "", pendingStart: true, wantPending: true,
			wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newTestAccount(t, tt.pendingStart, nil)

			err := a.CompleteInvitation(tt.roleName)
			if (err != nil) != tt.wantErr {
				t.Fatalf("CompleteInvitation() error = %v, wantErr %v", err, tt.wantErr)
			}

			// 空のロール名は専用のエラー、未知のロール名は ErrInvalidRole を返す
			if tt.roleName != "" && tt.wantErr && !errors.Is(err, domainerrors.ErrInvalidRole) {
				t.Errorf("CompleteInvitation() error = %v, want ErrInvalidRole", err)
			}

			if a.PasswordResetRequired != tt.wantPending {
				t.Errorf("PasswordResetRequired = %v, want %v", a.PasswordResetRequired, tt.wantPending)
			}

			if a.ActivatedAt != nil {
				t.Errorf("ActivatedAt = %v, want nil（変更されない）", a.ActivatedAt)
			}
		})
	}
}
