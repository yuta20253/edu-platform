package entity_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/valueobject"
)

func uintPtr(v uint) *uint { return &v }

// validParams は、更新時の検証に違反しない値です。
func validParams() entity.TargetAccountParams {
	return entity.TargetAccountParams{
		ID:           1,
		HighSchoolID: uintPtr(10),
		GradeID:      uintPtr(20),
		Name:         "山田太郎",
		NameKana:     "ヤマダタロウ",
		HasUserRole:  true,
	}
}

func newTarget(t *testing.T, params entity.TargetAccountParams) *entity.TargetAccount {
	t.Helper()

	got, err := entity.NewTargetAccount(params)
	if err != nil {
		t.Fatalf("NewTargetAccount() error = %v", err)
	}

	return got
}

func TestNewTargetAccount(t *testing.T) {
	t.Run("指定した値を持つ", func(t *testing.T) {
		params := validParams()
		params.SchoolClassID = uintPtr(30)

		got := newTarget(t, params)

		if got.ID() != 1 || *got.HighSchoolID() != 10 || *got.GradeID() != 20 ||
			*got.SchoolClassID() != 30 || got.StudentNumber() != nil || got.HasStudentNumber() {
			t.Errorf("got = %+v", got)
		}
	})

	t.Run("IDが0はエラー", func(t *testing.T) {
		params := validParams()
		params.ID = 0

		if _, err := entity.NewTargetAccount(params); err == nil {
			t.Error("error = nil, want error")
		}
	})
}

func TestTargetAccount_HasStudentNumber(t *testing.T) {
	for _, tt := range []struct {
		name string
		has  bool
	}{
		{name: "生徒番号を持つ", has: true},
		{name: "生徒番号を持たない", has: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			params := validParams()
			params.HasStudentNumber = tt.has

			if got := newTarget(t, params).HasStudentNumber(); got != tt.has {
				t.Errorf("HasStudentNumber() = %v, want %v", got, tt.has)
			}
		})
	}
}

func TestTargetAccount_ApplyMergedRegistration(t *testing.T) {
	studentNumber, err := valueobject.NewStudentNumber("ABC-123")
	if err != nil {
		t.Fatalf("NewStudentNumber() error = %v", err)
	}
	newCandidate := func(
		t *testing.T, highSchoolID, gradeID, schoolClassID *uint,
	) *entity.MergeCandidateAccount {
		t.Helper()

		got, err := entity.NewMergeCandidateAccount(
			2, highSchoolID, gradeID, schoolClassID, studentNumber, true, nil)
		if err != nil {
			t.Fatalf("NewMergeCandidateAccount() error = %v", err)
		}

		return got
	}

	t.Run("候補の学籍情報で上書きする", func(t *testing.T) {
		target := newTarget(t, validParams())

		err := target.ApplyMergedRegistration(newCandidate(t, uintPtr(11), uintPtr(21), uintPtr(31)))
		if err != nil {
			t.Fatalf("ApplyMergedRegistration() error = %v", err)
		}

		if target.ID() != 1 || *target.HighSchoolID() != 11 || *target.GradeID() != 21 ||
			*target.SchoolClassID() != 31 || !target.HasStudentNumber() ||
			target.StudentNumber() == nil || target.StudentNumber().String() != "ABC-123" {
			t.Errorf("target = %+v", target)
		}
	})

	t.Run("候補の未設定の項目は未設定にする", func(t *testing.T) {
		params := validParams()
		params.SchoolClassID = uintPtr(30)
		target := newTarget(t, params)

		if err := target.ApplyMergedRegistration(newCandidate(t, nil, nil, nil)); err != nil {
			t.Fatalf("ApplyMergedRegistration() error = %v", err)
		}

		if target.HighSchoolID() != nil || target.GradeID() != nil || target.SchoolClassID() != nil {
			t.Errorf("target = %+v", target)
		}
	})

	t.Run("候補がnilはエラー", func(t *testing.T) {
		if err := newTarget(t, validParams()).ApplyMergedRegistration(nil); err == nil {
			t.Error("error = nil, want error")
		}
	})
}

// registrationCase は、更新時の検証の入力と期待する違反です。
type registrationCase struct {
	name         string
	modify       func(p *entity.TargetAccountParams)
	classGradeID *uint
	want         []error
}

// nameCases は、氏名と氏名カナの検証のケースです。
func nameCases() []registrationCase {
	return []registrationCase{
		{name: "違反なし"},
		{name: "クラスの学年が一致", classGradeID: uintPtr(20)},
		{
			name:   "氏名が空",
			modify: func(p *entity.TargetAccountParams) { p.Name = "" },
			want:   []error{domainerrors.ErrNameBlank},
		},
		{
			name:   "氏名が空白のみ",
			modify: func(p *entity.TargetAccountParams) { p.Name = " 　\t" },
			want:   []error{domainerrors.ErrNameBlank},
		},
		{
			name:   "氏名カナが空白のみ",
			modify: func(p *entity.TargetAccountParams) { p.NameKana = "　" },
			want:   []error{domainerrors.ErrNameKanaBlank},
		},
		{
			name:   "氏名カナが100文字",
			modify: func(p *entity.TargetAccountParams) { p.NameKana = strings.Repeat("ア", 100) },
		},
		{
			name:   "氏名カナが101文字",
			modify: func(p *entity.TargetAccountParams) { p.NameKana = strings.Repeat("ア", 101) },
			want:   []error{domainerrors.ErrNameKanaTooLong},
		},
		{
			name:   "氏名カナが101文字の空白",
			modify: func(p *entity.TargetAccountParams) { p.NameKana = strings.Repeat(" ", 101) },
			want:   []error{domainerrors.ErrNameKanaBlank, domainerrors.ErrNameKanaTooLong},
		},
	}
}

// affiliationCases は、所属の検証と組み合わせのケースです。
func affiliationCases() []registrationCase {
	return []registrationCase{
		{
			name:   "ロールが未設定",
			modify: func(p *entity.TargetAccountParams) { p.HasUserRole = false },
			want:   []error{domainerrors.ErrUserRoleBlank},
		},
		{
			name:   "高校が未設定",
			modify: func(p *entity.TargetAccountParams) { p.HighSchoolID = nil },
			want:   []error{domainerrors.ErrHighSchoolBlank},
		},
		{
			name:         "学年が未設定ならクラスの学年は比べない",
			modify:       func(p *entity.TargetAccountParams) { p.GradeID = nil },
			classGradeID: uintPtr(20),
			want:         []error{domainerrors.ErrGradeBlank},
		},
		{
			name:         "クラスの学年が不一致",
			classGradeID: uintPtr(21),
			want:         []error{domainerrors.ErrSchoolClassGradeMismatch},
		},
		{
			name: "複数の違反をすべて返す",
			modify: func(p *entity.TargetAccountParams) {
				p.Name, p.NameKana, p.HasUserRole, p.HighSchoolID = "", "", false, nil
			},
			classGradeID: uintPtr(21),
			want: []error{
				domainerrors.ErrNameBlank,
				domainerrors.ErrNameKanaBlank,
				domainerrors.ErrUserRoleBlank,
				domainerrors.ErrHighSchoolBlank,
				domainerrors.ErrSchoolClassGradeMismatch,
			},
		},
	}
}

func TestTargetAccount_ValidateRegistration(t *testing.T) {
	tests := slices.Concat(nameCases(), affiliationCases())

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := validParams()
			if tt.modify != nil {
				tt.modify(&params)
			}

			got := newTarget(t, params).ValidateRegistration(tt.classGradeID)

			if !slices.EqualFunc(got, tt.want, errors.Is) {
				t.Errorf("ValidateRegistration() = %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("エラーの文言", assertErrorMessages)
}

// assertErrorMessages は、Domain Error の文言を確かめます。
func assertErrorMessages(t *testing.T) {
	messages := map[error]string{
		domainerrors.ErrInvalidStudentNumberFormat: "不正な生徒番号です",
		domainerrors.ErrMergeCandidateNotFound: "見つからないか、すでに使用されています。" +
			"心当たりがある場合は学校へお問い合わせください",
		domainerrors.ErrAlreadyLinked:            "既に紐付けられています",
		domainerrors.ErrAlreadyUsed:              "既に利用されているアカウントです",
		domainerrors.ErrDifferentSchool:          "生徒コードが正しくありません",
		domainerrors.ErrHasUsageData:             "統合できません",
		domainerrors.ErrNameBlank:                "名前を入力してください",
		domainerrors.ErrNameKanaBlank:            "氏名カナを入力してください",
		domainerrors.ErrNameKanaTooLong:          "氏名カナは100文字以内で入力してください",
		domainerrors.ErrUserRoleBlank:            "ロールを入力してください",
		domainerrors.ErrHighSchoolBlank:          "高校を入力してください",
		domainerrors.ErrGradeBlank:               "学年を入力してください",
		domainerrors.ErrSchoolClassGradeMismatch: "学級の学年が一致しません",
	}

	for err, want := range messages {
		if err.Error() != want {
			t.Errorf("文言 = %q, want %q", err.Error(), want)
		}
	}
}
