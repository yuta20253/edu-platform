package service_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
)

// updateAttributes は、違反の無いロール role の属性を返します。mutate で変えられます。
func updateAttributes(
	role string, mutate func(*repository.PasswordUpdateAttributes),
) repository.PasswordUpdateAttributes {
	gradeID := uint(20)
	attrs := repository.PasswordUpdateAttributes{
		Name: "山田太郎", NameKana: "ヤマダタロウ", RoleName: &role,
		HighSchoolExists: true, GradeExists: true, GradeID: &gradeID,
	}
	if mutate != nil {
		mutate(&attrs)
	}

	return attrs
}

type passwordUpdateCase struct {
	name  string
	attrs repository.PasswordUpdateAttributes
	want  []string
}

func singleViolationCases() []passwordUpdateCase {
	number, classGrade := "ABC-001", uint(21)
	type attrs = repository.PasswordUpdateAttributes

	return []passwordUpdateCase{
		{name: "生徒以外の生徒コード", attrs: updateAttributes("teacher", func(a *attrs) {
			a.StudentNumber = &number
		}), want: []string{"生徒コードは入力しないでください"}},
		{name: "氏名が空白", attrs: updateAttributes("student", func(a *attrs) { a.Name = " \t" }),
			want: []string{"名前を入力してください"}},
		{name: "氏名カナが空白", attrs: updateAttributes("teacher", func(a *attrs) { a.NameKana = " " }),
			want: []string{"氏名カナを入力してください"}},
		{name: "氏名カナが長すぎる", attrs: updateAttributes("student", func(a *attrs) {
			a.NameKana = strings.Repeat("ア", 101)
		}), want: []string{"氏名カナは100文字以内で入力してください"}},
		{name: "ロール無し", attrs: updateAttributes("student", func(a *attrs) { a.RoleName = nil }),
			want: []string{"ロールを入力してください"}},
		{name: "高校無し", attrs: updateAttributes("teacher", func(a *attrs) {
			a.HighSchoolExists = false
		}), want: []string{"高校を入力してください"}},
		{name: "学年無し", attrs: updateAttributes("student", func(a *attrs) {
			a.GradeExists, a.GradeID = false, nil
		}), want: []string{"学年を入力してください"}},
		{name: "学級の学年が不一致", attrs: updateAttributes("student", func(a *attrs) {
			a.SchoolClassGradeID = &classGrade
		}), want: []string{"学級の学年が一致しません"}},
		{name: "全角空白だけ", attrs: updateAttributes("student", func(a *attrs) {
			a.Name, a.NameKana = "　", "　"
		}), want: []string{"名前を入力してください", "氏名カナを入力してください"}},
	}
}

// passingCases は、違反にならない属性のケースです。
func passingCases() []passwordUpdateCase {
	number, blankNumber, sameGrade := "ABC-001", "　", uint(20)
	type attrs = repository.PasswordUpdateAttributes

	return []passwordUpdateCase{
		{name: "違反が無い生徒", attrs: updateAttributes("student", func(a *attrs) {
			a.StudentNumber, a.SchoolClassGradeID = &number, &sameGrade
		})},
		{name: "adminは氏名カナ・高校・学年が無くても通る", attrs: updateAttributes("admin", func(a *attrs) {
			a.NameKana, a.HighSchoolExists, a.GradeExists, a.GradeID = "", false, false, nil
		})},
		{name: "teacherは学年が無くても学級があれば通る", attrs: updateAttributes("teacher", func(a *attrs) {
			a.GradeExists, a.GradeID, a.SchoolClassGradeID = false, nil, &sameGrade
		})},
		{name: "空白だけの生徒コードは指定なし", attrs: updateAttributes("teacher", func(a *attrs) {
			a.StudentNumber = &blankNumber
		})},
		{name: "氏名カナは100文字まで通る", attrs: updateAttributes("student", func(a *attrs) {
			a.NameKana = strings.Repeat("ア", 100)
		})},
	}
}

// orderCases は、複数の違反の並びのケースです。
func orderCases() []passwordUpdateCase {
	number, classGrade := "ABC-001", uint(21)
	longKana := strings.Repeat("　", 101)
	type attrs = repository.PasswordUpdateAttributes

	return []passwordUpdateCase{
		{name: "複数の違反の順", attrs: updateAttributes("teacher", func(a *attrs) {
			a.StudentNumber, a.Name, a.NameKana = &number, "", longKana
			a.HighSchoolExists, a.SchoolClassGradeID = false, &classGrade
		}), want: []string{
			"生徒コードは入力しないでください", "名前を入力してください", "氏名カナを入力してください",
			"氏名カナは100文字以内で入力してください", "高校を入力してください", "学級の学年が一致しません",
		}},
		{name: "高校と学年が無い生徒", attrs: updateAttributes("student", func(a *attrs) {
			a.HighSchoolExists, a.GradeExists, a.GradeID = false, false, nil
		}), want: []string{"高校を入力してください", "学年を入力してください"}},
		{name: "ロールが無いとadmin以外として扱う", attrs: updateAttributes("student", func(a *attrs) {
			a.RoleName, a.StudentNumber, a.NameKana = nil, &number, ""
			a.HighSchoolExists, a.GradeExists, a.GradeID = false, false, nil
		}), want: []string{
			"生徒コードは入力しないでください", "氏名カナを入力してください", "ロールを入力してください",
		}},
	}
}

func TestValidatePasswordUpdate(t *testing.T) {
	cases := append(singleViolationCases(), passingCases()...)

	for _, tt := range append(cases, orderCases()...) {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, err := range (service.PasswordUpdateValidationPolicy{}).Validate(tt.attrs) {
				got = append(got, err.Error())
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Validate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidatePasswordUpdate_RoleMissingIsDomainError(t *testing.T) {
	attrs := updateAttributes("student", func(a *repository.PasswordUpdateAttributes) {
		a.RoleName = nil
	})

	got := service.PasswordUpdateValidationPolicy{}.Validate(attrs)

	if len(got) != 1 || !errors.Is(got[0], domainerrors.ErrAccountRoleMissing) {
		t.Errorf("Validate() = %v, want ErrAccountRoleMissing", got)
	}
}
