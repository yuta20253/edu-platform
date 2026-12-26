package application_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/user/application"
)

func TestRoleName(t *testing.T) {
	cases := map[application.Role]int32{
		application.RoleAdmin:    0,
		application.RoleStudent:  1,
		application.RoleTeacher:  2,
		application.RoleGuardian: 3,
	}

	for role, want := range cases {
		got, err := application.RoleName(role)
		if err != nil || got != want {
			t.Errorf("RoleName(%q) = %d, %v, want %d", role, got, err, want)
		}
	}

	if _, err := application.RoleName("unknown"); err == nil {
		t.Error("RoleName(unknown) のエラーが nil")
	}
}
