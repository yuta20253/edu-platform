package gormrepo_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/accountlinking/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// newStudentNumber は、他の行と重ならない生徒番号を返します。
func newStudentNumber(t *testing.T) string {
	t.Helper()

	return "ABC-" + strings.ToUpper(testdb.Unique(t))
}

func (f fixture) user(t *testing.T, id uint) gormrepo.UserModel {
	t.Helper()

	var m gormrepo.UserModel
	if err := f.tx.Take(&m, id).Error; err != nil {
		t.Fatalf("利用者の取得に失敗しました: %v", err)
	}

	return m
}

// enrolled は、学籍情報を持つ利用者の列の値を返します。
func (f fixture) enrolled(studentNumber string) map[string]any {
	return map[string]any{
		"high_school_id":  f.highSchool,
		"grade_id":        f.grade,
		"school_class_id": f.schoolClass,
		"student_number":  studentNumber,
	}
}

func TestAccountRepository_FindMergeCandidateByStudentNumber(t *testing.T) {
	f := setup(t)
	repo := gormrepo.NewAccountRepository(f.tx)
	ctx := context.Background()

	t.Run("未削除の一致する行を返す", func(t *testing.T) {
		number := newStudentNumber(t)
		values := f.enrolled(number)
		values["password_reset_required"] = true
		id := f.insertUser(t, values)

		got, err := repo.FindMergeCandidateByStudentNumber(ctx, mustStudentNumber(t, number))
		if err != nil {
			t.Fatalf("FindMergeCandidateByStudentNumber() error = %v", err)
		}

		if got.ID() != id || got.StudentNumber().String() != number || !got.IsUnused() ||
			got.HighSchoolID() == nil || *got.HighSchoolID() != f.highSchool ||
			got.GradeID() == nil || *got.GradeID() != f.grade ||
			got.SchoolClassID() == nil || *got.SchoolClassID() != f.schoolClass {
			t.Errorf("got = %+v", got)
		}
	})

	t.Run("学籍情報が空でも返す", func(t *testing.T) {
		number := newStudentNumber(t)
		f.insertUser(t, map[string]any{"student_number": number})

		got, err := repo.FindMergeCandidateByStudentNumber(ctx, mustStudentNumber(t, number))

		if err != nil || got.HighSchoolID() != nil || got.GradeID() != nil ||
			got.SchoolClassID() != nil || got.IsUnused() {
			t.Errorf("got = %+v, %v", got, err)
		}
	})

}

func TestAccountRepository_FindMergeCandidateByStudentNumber_失敗(t *testing.T) {
	f := setup(t)
	repo := gormrepo.NewAccountRepository(f.tx)
	ctx := context.Background()

	t.Run("該当なしはErrMergeCandidateNotFound", func(t *testing.T) {
		_, err := repo.FindMergeCandidateByStudentNumber(ctx, mustStudentNumber(t, newStudentNumber(t)))

		if !errors.Is(err, domainerrors.ErrMergeCandidateNotFound) {
			t.Errorf("error = %v, want ErrMergeCandidateNotFound", err)
		}
	})

	t.Run("削除済みはErrMergeCandidateNotFound", func(t *testing.T) {
		number := newStudentNumber(t)
		f.insertUser(t, map[string]any{"student_number": number, "deleted_at": time.Now().UTC()})

		_, err := repo.FindMergeCandidateByStudentNumber(ctx, mustStudentNumber(t, number))

		if !errors.Is(err, domainerrors.ErrMergeCandidateNotFound) {
			t.Errorf("error = %v, want ErrMergeCandidateNotFound", err)
		}
	})

	t.Run("保存された生徒番号の形式が不正なら入力の誤りとしない", func(t *testing.T) {
		// 照合順序は大文字と小文字を区別しないため、小文字の行にも一致する
		number := newStudentNumber(t)
		f.insertUser(t, map[string]any{"student_number": strings.ToLower(number)})

		_, err := repo.FindMergeCandidateByStudentNumber(ctx, mustStudentNumber(t, number))

		if err == nil || errors.Is(err, domainerrors.ErrInvalidStudentNumberFormat) {
			t.Errorf("error = %v, want ドメインエラーでないエラー", err)
		}
	})

	t.Run("DBの失敗は別のエラー", func(t *testing.T) {
		canceled, cancel := context.WithCancel(ctx)
		cancel()

		_, err := gormrepo.NewAccountRepository(f.db).
			FindMergeCandidateByStudentNumber(canceled, mustStudentNumber(t, "ABC-1"))

		if !errors.Is(err, context.Canceled) || errors.Is(err, domainerrors.ErrMergeCandidateNotFound) {
			t.Errorf("error = %v, want context.Canceled", err)
		}
	})
}

func TestAccountRepository_FindTargetAccountByID(t *testing.T) {
	f := setup(t)
	repo := gormrepo.NewAccountRepository(f.tx)
	ctx := context.Background()

	t.Run("学籍情報と検証に使う値を返す", func(t *testing.T) {
		values := f.enrolled(newStudentNumber(t))
		values["name"] = "山田太郎"
		values["name_kana"] = "ヤマダタロウ"
		id := f.insertUser(t, values)

		got, err := repo.FindTargetAccountByID(ctx, id)
		if err != nil {
			t.Fatalf("FindTargetAccountByID() error = %v", err)
		}

		if got.ID() != id || !got.HasStudentNumber() || got.StudentNumber() != nil ||
			got.HighSchoolID() == nil || *got.HighSchoolID() != f.highSchool ||
			got.GradeID() == nil || *got.GradeID() != f.grade ||
			got.SchoolClassID() == nil || *got.SchoolClassID() != f.schoolClass {
			t.Errorf("got = %+v", got)
		}
		if violations := got.ValidateRegistration(&f.grade); len(violations) != 0 {
			t.Errorf("ValidateRegistration() = %v, want 違反なし", violations)
		}
	})

	t.Run("空の列は未設定とする", func(t *testing.T) {
		id := f.insertUser(t, map[string]any{"user_role_id": nil})

		got, err := repo.FindTargetAccountByID(ctx, id)
		if err != nil {
			t.Fatalf("FindTargetAccountByID() error = %v", err)
		}

		if got.HasStudentNumber() || got.HighSchoolID() != nil ||
			got.GradeID() != nil || got.SchoolClassID() != nil {
			t.Errorf("got = %+v", got)
		}
		if violations := got.ValidateRegistration(nil); len(violations) != 5 {
			t.Errorf("ValidateRegistration() = %v, want 氏名・氏名カナ・ロール・高校・学年の5件", violations)
		}
	})

}

func TestAccountRepository_FindTargetAccountByID_生徒番号の有無(t *testing.T) {
	f := setup(t)
	repo := gormrepo.NewAccountRepository(f.tx)
	ctx := context.Background()

	for _, tt := range []struct {
		name          string
		studentNumber string
		want          bool
	}{
		{name: "形式に合わない生徒番号も持つと扱う", studentNumber: "x" + testdb.Unique(t), want: true},
		{name: "空白だけの生徒番号は持たないと扱う", studentNumber: "  ", want: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			id := f.insertUser(t, map[string]any{"student_number": tt.studentNumber})

			got, err := repo.FindTargetAccountByID(ctx, id)

			if err != nil || got.HasStudentNumber() != tt.want {
				t.Errorf("HasStudentNumber() = %v, %v, want %v", got.HasStudentNumber(), err, tt.want)
			}
		})
	}

	t.Run("該当なしはエラー", func(t *testing.T) {
		missingID := f.insertUser(t, nil) + 1000

		if _, err := repo.FindTargetAccountByID(ctx, missingID); err == nil {
			t.Error("error = nil, want error")
		}
	})
}

// candidateEntity は、fixture の高校・学年を持つ未利用の統合元の Entity を返します。
func (f fixture) candidateEntity(
	t *testing.T, id uint, studentNumber string, schoolClassID *uint,
) *entity.MergeCandidateAccount {
	t.Helper()

	got, err := entity.NewMergeCandidateAccount(
		id, &f.highSchool, &f.grade, schoolClassID, mustStudentNumber(t, studentNumber), true, nil)
	if err != nil {
		t.Fatalf("NewMergeCandidateAccount() error = %v", err)
	}

	return got
}

func TestAccountRepository_UpdateRegistration(t *testing.T) {
	f := setup(t)
	repo := gormrepo.NewAccountRepository(f.tx)
	ctx := context.Background()
	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	for _, tt := range []struct {
		name          string
		schoolClassID *uint
	}{
		{name: "学籍情報の列を更新する", schoolClassID: &f.schoolClass},
		{name: "nilの列はNULLにする"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			values := map[string]any{"name": "山田太郎", "updated_at": past}
			if tt.schoolClassID == nil {
				values["school_class_id"] = f.schoolClass
			}
			id := f.insertUser(t, values)
			otherID := f.insertUser(t, nil)
			number := newStudentNumber(t)
			target, err := repo.FindTargetAccountByID(ctx, id)
			if err != nil {
				t.Fatalf("FindTargetAccountByID() error = %v", err)
			}
			candidate := f.candidateEntity(t, otherID, number, tt.schoolClassID)
			if err := target.ApplyMergedRegistration(candidate); err != nil {
				t.Fatalf("ApplyMergedRegistration() error = %v", err)
			}

			if err := repo.UpdateRegistration(ctx, target); err != nil {
				t.Fatalf("UpdateRegistration() error = %v", err)
			}

			got := f.user(t, id)
			if got.HighSchoolID == nil || *got.HighSchoolID != f.highSchool ||
				got.GradeID == nil || *got.GradeID != f.grade ||
				got.StudentNumber == nil || *got.StudentNumber != number ||
				(tt.schoolClassID == nil) != (got.SchoolClassID == nil) {
				t.Errorf("更新後の行 = %+v", got)
			}
			if got.Name == nil || *got.Name != "山田太郎" || !got.UpdatedAt.After(past) {
				t.Errorf("Name = %v, UpdatedAt = %v", got.Name, got.UpdatedAt)
			}
			if other := f.user(t, otherID); other.StudentNumber != nil || other.HighSchoolID != nil {
				t.Errorf("他の利用者が更新されました: %+v", other)
			}
		})
	}
}

func TestAccountRepository_UpdateRegistration_生徒番号の重複(t *testing.T) {
	f := setup(t)
	repo := gormrepo.NewAccountRepository(f.tx)
	ctx := context.Background()
	number := newStudentNumber(t)
	holderID := f.insertUser(t, f.enrolled(number))
	id := f.insertUser(t, nil)
	target, err := repo.FindTargetAccountByID(ctx, id)
	if err != nil {
		t.Fatalf("FindTargetAccountByID() error = %v", err)
	}
	applyErr := target.ApplyMergedRegistration(f.candidateEntity(t, holderID, number, nil))
	if applyErr != nil {
		t.Fatalf("ApplyMergedRegistration() error = %v", applyErr)
	}

	err = repo.UpdateRegistration(ctx, target)

	if err == nil {
		t.Fatal("error = nil, want error")
	}
	// エラーはログに出るため、生徒番号の入ったDBのエラー文を持たせない
	var mysqlErr *mysql.MySQLError
	if strings.Contains(err.Error(), number) || errors.As(err, &mysqlErr) {
		t.Errorf("error = %v, want DBのエラー文を含まないエラー", err)
	}
	if !strings.Contains(err.Error(), fmt.Sprintf("user_id=%d", id)) {
		t.Errorf("error = %v, want 利用者IDを含む", err)
	}
	if got := f.user(t, id); got.StudentNumber != nil || got.HighSchoolID != nil {
		t.Errorf("更新に失敗した行 = %+v", got)
	}
}

func TestAccountRepository_MarkMerged(t *testing.T) {
	f := setup(t)
	repo := gormrepo.NewAccountRepository(f.tx)
	ctx := context.Background()

	t.Run("削除日時を設定し生徒番号をNULLにする", func(t *testing.T) {
		// 2件続けて実行しても、生徒番号の一意制約に当たらない
		for range 2 {
			number := newStudentNumber(t)
			id := f.insertUser(t, f.enrolled(number))
			otherID := f.insertUser(t, f.enrolled(newStudentNumber(t)))
			before := time.Now().Add(-time.Second)

			if err := repo.MarkMerged(ctx, f.candidateEntity(t, id, number, nil)); err != nil {
				t.Fatalf("MarkMerged() error = %v", err)
			}

			got := f.user(t, id)
			if got.StudentNumber != nil || got.DeletedAt == nil || got.DeletedAt.Before(before) {
				t.Errorf("更新後の行 = %+v", got)
			}
			if got.HighSchoolID == nil || got.GradeID == nil || got.SchoolClassID == nil {
				t.Errorf("学籍情報が消えました: %+v", got)
			}
			if other := f.user(t, otherID); other.StudentNumber == nil || other.DeletedAt != nil {
				t.Errorf("他の利用者が更新されました: %+v", other)
			}
		}
	})

	t.Run("ctxのトランザクションに参加する", func(t *testing.T) {
		number := newStudentNumber(t)
		id := f.insertUser(t, f.enrolled(number))
		candidate := f.candidateEntity(t, id, number, nil)
		rollback := errors.New("rollback")

		err := gormtx.NewTransactionManager(f.tx).WithinTransaction(ctx, func(ctx context.Context) error {
			if err := gormrepo.NewAccountRepository(f.db).MarkMerged(ctx, candidate); err != nil {
				return err
			}

			return rollback
		})

		if !errors.Is(err, rollback) {
			t.Fatalf("error = %v, want rollback", err)
		}
		if got := f.user(t, id); got.StudentNumber == nil || got.DeletedAt != nil {
			t.Errorf("ロールバック後の行 = %+v", got)
		}
	})
}
