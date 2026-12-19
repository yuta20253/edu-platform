package gormrepo_test

import (
	"context"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
)

func TestUserRoleRepository_FindByName(t *testing.T) {
	db, r := setup(t)
	repo := gormrepo.NewUserRoleRepository(db)

	tests := []struct {
		name      string
		roleName  string
		wantID    uint
		wantFound bool
	}{
		{name: "studentのIDを返す", roleName: "student", wantID: r.roles[1], wantFound: true},
		{name: "teacherのIDを返す", roleName: "teacher", wantID: r.roles[2], wantFound: true},
		{name: "adminのIDを返す", roleName: "admin", wantID: r.roles[0], wantFound: true},
		{name: "guardianはfoundが偽", roleName: "guardian"},
		{name: "存在しない名前はfoundが偽", roleName: "unknown"},
		{name: "空文字はfoundが偽", roleName: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, found, err := repo.FindByName(context.Background(), tt.roleName)
			if err != nil {
				t.Fatalf("FindByName() error = %v", err)
			}
			if id != tt.wantID || found != tt.wantFound {
				t.Errorf("FindByName(%q) = (%d, %v), want (%d, %v)",
					tt.roleName, id, found, tt.wantID, tt.wantFound)
			}
		})
	}
}

func TestUserRoleRepository_FindByID(t *testing.T) {
	db, r := setup(t)
	repo := gormrepo.NewUserRoleRepository(db)

	tests := []struct {
		name      string
		id        uint
		wantName  string
		wantFound bool
	}{
		{name: "0はadmin", id: r.roles[0], wantName: "admin", wantFound: true},
		{name: "1はstudent", id: r.roles[1], wantName: "student", wantFound: true},
		{name: "2はteacher", id: r.roles[2], wantName: "teacher", wantFound: true},
		{name: "3のguardianはfoundが偽", id: r.roles[3]},
		{name: "存在しないIDはfoundが偽", id: r.roles[3] + 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, found, err := repo.FindByID(context.Background(), tt.id)
			if err != nil {
				t.Fatalf("FindByID() error = %v", err)
			}
			if name != tt.wantName || found != tt.wantFound {
				t.Errorf("FindByID(%d) = (%q, %v), want (%q, %v)",
					tt.id, name, found, tt.wantName, tt.wantFound)
			}
		})
	}
}
