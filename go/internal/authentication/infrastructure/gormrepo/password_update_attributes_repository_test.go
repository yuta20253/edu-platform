package gormrepo_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestFindPasswordUpdateAttributes(t *testing.T) {
	t.Run("氏名・ロール名・生徒コード・所属を返す", testFindAttributesWithRelations)
	t.Run("関連が無い", testFindAttributesWithoutRelations)
	t.Run("guardianはロール名を返す", testFindAttributesGuardian)
	t.Run("存在しないIDはエラー", testFindAttributesNotFound)
}

func testFindAttributesWithRelations(t *testing.T) {
	db, r := setup(t)
	// 学級の学年は、本人の学年と違う値もそのまま返す
	classGrade := testdb.Insert(t, db, testdb.Grades, map[string]any{
		"high_school_id": r.highSchool, "year": 2,
	})
	class := testdb.Insert(t, db, testdb.SchoolClasses, map[string]any{
		"grade_id": classGrade, "name": "A組",
	})
	number := "ABC-" + testdb.Unique(t)
	id := insertUser(t, db, r, map[string]any{
		"name": "山田太郎", "name_kana": "ヤマダタロウ", "student_number": number,
		"high_school_id": r.highSchool, "grade_id": r.grade, "school_class_id": class,
	})

	got, err := gormrepo.NewPasswordUpdateAttributesRepository(db).
		FindPasswordUpdateAttributes(context.Background(), id)
	if err != nil {
		t.Fatalf("FindPasswordUpdateAttributes() error = %v", err)
	}

	role := "student"
	want := repository.PasswordUpdateAttributes{
		Name: "山田太郎", NameKana: "ヤマダタロウ", RoleName: &role, HighSchoolExists: true,
		GradeExists: true, GradeID: &r.grade, SchoolClassGradeID: &classGrade, StudentNumber: &number,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FindPasswordUpdateAttributes() = %+v, want %+v", got, want)
	}
}

func testFindAttributesWithoutRelations(t *testing.T) {
	db, r := setup(t)
	id := insertUser(t, db, r, map[string]any{"user_role_id": nil})

	got, err := gormrepo.NewPasswordUpdateAttributesRepository(db).
		FindPasswordUpdateAttributes(context.Background(), id)
	if err != nil {
		t.Fatalf("FindPasswordUpdateAttributes() error = %v", err)
	}

	if !reflect.DeepEqual(got, repository.PasswordUpdateAttributes{}) {
		t.Errorf("FindPasswordUpdateAttributes() = %+v, want 氏名は空で、ほかはnil・false", got)
	}
}

func testFindAttributesGuardian(t *testing.T) {
	db, r := setup(t)
	id := insertUser(t, db, r, map[string]any{"user_role_id": r.roles[3]})

	got, err := gormrepo.NewPasswordUpdateAttributesRepository(db).
		FindPasswordUpdateAttributes(context.Background(), id)
	if err != nil || got.RoleName == nil || *got.RoleName != "guardian" {
		t.Errorf("FindPasswordUpdateAttributes() = %+v, %v, want ロール名 guardian", got, err)
	}
}

func testFindAttributesNotFound(t *testing.T) {
	db, r := setup(t)
	id := insertUser(t, db, r, nil)

	_, err := gormrepo.NewPasswordUpdateAttributesRepository(db).
		FindPasswordUpdateAttributes(context.Background(), id+1000)
	if err == nil {
		t.Error("FindPasswordUpdateAttributes() error = nil, want エラー")
	}
}
