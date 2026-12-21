package valueobject_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

func TestSignUpRoleRequirement_RequiresHighSchool(t *testing.T) {
	tests := []struct {
		name     string
		roleName string
		want     bool
	}{
		{name: "studentは必須", roleName: valueobject.RoleNameStudent, want: true},
		{name: "teacherは必須", roleName: valueobject.RoleNameTeacher, want: true},
		{name: "adminは不要", roleName: valueobject.RoleNameAdmin, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := valueobject.NewSignUpRoleRequirement(tt.roleName).RequiresHighSchool()
			if got != tt.want {
				t.Errorf("RequiresHighSchool() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSignUpRoleRequirement_RequiresGrade(t *testing.T) {
	tests := []struct {
		name       string
		roleName   string
		csvManaged bool
		want       bool
	}{
		{name: "studentでcsv_managedでない校は必須", roleName: valueobject.RoleNameStudent, want: true},
		{
			name: "studentでcsv_managed校は不要", roleName: valueobject.RoleNameStudent,
			csvManaged: true, want: false,
		},
		{
			name: "teacherはcsv_managed校でも必須", roleName: valueobject.RoleNameTeacher,
			csvManaged: true, want: true,
		},
		{name: "teacherでcsv_managedでない校は必須", roleName: valueobject.RoleNameTeacher, want: true},
		{name: "adminは不要", roleName: valueobject.RoleNameAdmin, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := valueobject.NewSignUpRoleRequirement(tt.roleName).RequiresGrade(tt.csvManaged)
			if got != tt.want {
				t.Errorf("RequiresGrade(%v) = %v, want %v", tt.csvManaged, got, tt.want)
			}
		})
	}
}

func TestSignUpRoleRequirement_RequiresStudentNumber(t *testing.T) {
	tests := []struct {
		name       string
		roleName   string
		csvManaged bool
		want       bool
	}{
		{
			name: "studentでcsv_managed校は必須", roleName: valueobject.RoleNameStudent,
			csvManaged: true, want: true,
		},
		{name: "studentでcsv_managedでない校は不要", roleName: valueobject.RoleNameStudent, want: false},
		{
			name: "teacherはcsv_managed校でも不要", roleName: valueobject.RoleNameTeacher,
			csvManaged: true, want: false,
		},
		{name: "adminは不要", roleName: valueobject.RoleNameAdmin, csvManaged: true, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := valueobject.NewSignUpRoleRequirement(tt.roleName).RequiresStudentNumber(tt.csvManaged)
			if got != tt.want {
				t.Errorf("RequiresStudentNumber(%v) = %v, want %v", tt.csvManaged, got, tt.want)
			}
		})
	}
}
