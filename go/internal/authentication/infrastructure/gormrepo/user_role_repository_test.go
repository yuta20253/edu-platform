package gormrepo_test

import (
	"context"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
)

func TestUserRoleRepository_FindByName(t *testing.T) {
	db, refs := setupTestDB(t)
	ids := map[string]uint{"admin": refs.roles[0], "student": refs.roles[1], "teacher": refs.roles[2]}
	repo := gormrepo.NewUserRoleRepository(db)

	tests := []struct {
		name      string
		roleName  string
		wantID    uint
		wantFound bool
	}{
		{name: "studentのIDが取得できる", roleName: "student", wantID: ids["student"], wantFound: true},
		{name: "teacherのIDが取得できる", roleName: "teacher", wantID: ids["teacher"], wantFound: true},
		{name: "adminのIDが取得できる", roleName: "admin", wantID: ids["admin"], wantFound: true},
		{name: "guardianはfound == false", roleName: "guardian"},
		{name: "存在しない名前はfound == false", roleName: "unknown"},
		{name: "空文字はfound == false", roleName: ""},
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
	db, refs := setupTestDB(t)
	admin, student, teacher, guardian := refs.roles[0], refs.roles[1], refs.roles[2], refs.roles[3]
	repo := gormrepo.NewUserRoleRepository(db)

	tests := []struct {
		name      string
		id        uint
		wantName  string
		wantFound bool
	}{
		{name: "0はadmin", id: admin, wantName: "admin", wantFound: true},
		{name: "1はstudent", id: student, wantName: "student", wantFound: true},
		{name: "2はteacher", id: teacher, wantName: "teacher", wantFound: true},
		{name: "guardianはfound == false", id: guardian},
		{name: "存在しないIDはfound == false", id: guardian + 1000},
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
