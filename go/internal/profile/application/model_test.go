package application_test

import (
	"database/sql/driver"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/profile/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

func ptr[T any](v T) *T { return &v }

func date(y int, m time.Month, d int) *time.Time {
	t := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)

	return &t
}

func TestProfileAccount_TableName(t *testing.T) {
	if got := (application.ProfileAccount{}).TableName(); got != "users" {
		t.Errorf("TableName() = %q, want %q", got, "users")
	}
}

func TestPersonalInfo_TableName(t *testing.T) {
	if got := (application.PersonalInfo{}).TableName(); got != "user_personal_infos" {
		t.Errorf("TableName() = %q, want %q", got, "user_personal_infos")
	}
}

func TestProfileAccount_ValidateName(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want error
	}{
		{name: "通常の氏名", in: "山田 太郎"},
		{name: "空文字", in: "", want: application.ErrNameBlank},
		{name: "半角空白だけ", in: "   ", want: application.ErrNameBlank},
		{name: "全角空白だけ", in: "　　", want: application.ErrNameBlank},
		{name: "タブと改行だけ", in: "\t\n", want: application.ErrNameBlank},
		{name: "ノーブレークスペースだけ", in: "\u00a0", want: application.ErrNameBlank},
		{name: "前後が空白の氏名", in: " 山田 ", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := (application.ProfileAccount{Name: tt.in}).ValidateName()
			if !errors.Is(got, tt.want) || (tt.want == nil) != (got == nil) {
				t.Errorf("ValidateName(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestProfileAccount_ValidateNameKana(t *testing.T) {
	blank, invalid := application.ErrNameKanaBlank, application.ErrInvalidNameKana
	tests := []struct {
		name string
		in   string
		want []error
	}{
		{name: "カタカナ", in: "ヤマダ タロウ"},
		{name: "長音符", in: "ソーダ"},
		{name: "中黒", in: "ジョン・スミス"},
		{name: "全角空白", in: "ヤマダ　タロウ"},
		{name: "改行とタブ", in: "ヤマダ\n\tタロウ"},
		{name: "末尾の改行", in: "ヤマダ\n"},
		{name: "半角カナの文字", in: "ﾔﾏﾀ"},
		{name: "空文字", in: "", want: []error{blank, invalid}},
		{name: "ノーブレークスペースだけ", in: "\u00a0", want: []error{blank, invalid}},
		{name: "半角空白だけ", in: "  ", want: []error{blank}},
		{name: "全角空白だけ", in: "　", want: []error{blank}},
		{name: "漢字を含む", in: "山田タロウ", want: []error{invalid}},
		{name: "ひらがなを含む", in: "やまだ", want: []error{invalid}},
		{name: "半角の長音符", in: "ﾔｰ", want: []error{invalid}},
		{name: "半角の濁点", in: "\uff9e", want: []error{invalid}},
		{name: "英字を含む", in: "ヤマダA", want: []error{invalid}},
		{name: "ノーブレークスペースを含む", in: "ヤマダ\u00a0", want: []error{invalid}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := (application.ProfileAccount{NameKana: tt.in}).ValidateNameKana()
			if len(got) != len(tt.want) {
				t.Fatalf("ValidateNameKana(%q) = %v, want %v", tt.in, got, tt.want)
			}
			for i := range got {
				if !errors.Is(got[i], tt.want[i]) {
					t.Errorf("ValidateNameKana(%q)[%d] = %v, want %v", tt.in, i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestProfileAccount_ValidateNameKanaLength(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want error
	}{
		{name: "100文字", in: strings.Repeat("ア", 100)},
		{name: "101文字", in: strings.Repeat("ア", 101), want: application.ErrNameKanaTooLong},
		{name: "空文字", in: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := (application.ProfileAccount{NameKana: tt.in}).ValidateNameKanaLength()
			if !errors.Is(got, tt.want) || (tt.want == nil) != (got == nil) {
				t.Errorf("ValidateNameKanaLength() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPersonalInfo_ValidatePhoneNumber(t *testing.T) {
	tests := []struct {
		name string
		in   *string
		want error
	}{
		{name: "nil", in: nil},
		{name: "空文字", in: ptr("")},
		{name: "半角空白だけ", in: ptr("  ")},
		{name: "全角空白だけ", in: ptr("　")},
		{name: "改行だけ", in: ptr("\n")},
		{name: "10桁", in: ptr("0312345678")},
		{name: "11桁", in: ptr("09012345678")},
		{name: "9桁", in: ptr("031234567"), want: application.ErrInvalidPhoneNumber},
		{name: "12桁", in: ptr("090123456789"), want: application.ErrInvalidPhoneNumber},
		{name: "全角数字", in: ptr("０９０１２３４５６７８"), want: application.ErrInvalidPhoneNumber},
		{name: "末尾に改行", in: ptr("09012345678\n"), want: application.ErrInvalidPhoneNumber},
		{name: "ハイフンを含む", in: ptr("090-1234-5678"), want: application.ErrInvalidPhoneNumber},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := (application.PersonalInfo{PhoneNumber: tt.in}).ValidatePhoneNumber()
			if !errors.Is(got, tt.want) || (tt.want == nil) != (got == nil) {
				t.Errorf("ValidatePhoneNumber() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPersonalInfo_ValidateGender(t *testing.T) {
	tests := []struct {
		name string
		in   application.Gender
		want error
	}{
		{name: "male", in: application.GenderMale},
		{name: "female", in: application.GenderFemale},
		{name: "other", in: application.GenderOther},
		{name: "空文字", in: "", want: application.ErrInvalidGender},
		{name: "一覧にない値", in: "unknown", want: application.ErrInvalidGender},
		{name: "大文字", in: "Male", want: application.ErrInvalidGender},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := (application.PersonalInfo{Gender: tt.in}).ValidateGender()
			if !errors.Is(got, tt.want) || (tt.want == nil) != (got == nil) {
				t.Errorf("ValidateGender(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestPersonalInfo_ValidateBirthday(t *testing.T) {
	today := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		in   *time.Time
		want error
	}{
		{name: "nil", in: nil},
		{name: "過去日", in: date(2000, 1, 1)},
		{name: "当日", in: date(2026, 12, 23)},
		{name: "翌日", in: date(2026, 12, 24), want: application.ErrBirthdayInFuture},
		{name: "来年", in: date(2027, 1, 1), want: application.ErrBirthdayInFuture},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := (application.PersonalInfo{Birthday: tt.in}).ValidateBirthday(today)
			if !errors.Is(got, tt.want) || (tt.want == nil) != (got == nil) {
				t.Errorf("ValidateBirthday() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGender_Value(t *testing.T) {
	tests := []struct {
		in      application.Gender
		want    driver.Value
		wantErr bool
	}{
		{in: application.GenderMale, want: int64(0)},
		{in: application.GenderFemale, want: int64(1)},
		{in: application.GenderOther, want: int64(2)},
		{in: "", wantErr: true},
		{in: "unknown", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(string(tt.in), func(t *testing.T) {
			got, err := tt.in.Value()
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("Value() = (%v, %v), want (%v, wantErr=%v)", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestGender_Scan(t *testing.T) {
	tests := []struct {
		name    string
		src     any
		want    application.Gender
		wantErr bool
	}{
		{name: "0", src: int64(0), want: application.GenderMale},
		{name: "1", src: int64(1), want: application.GenderFemale},
		{name: "2", src: int64(2), want: application.GenderOther},
		{name: "NULL", src: nil, want: ""},
		{name: "テキストプロトコルの数値", src: []byte("1"), want: application.GenderFemale},
		{name: "範囲外の整数", src: int64(3), wantErr: true},
		{name: "負の整数", src: int64(-1), wantErr: true},
		{name: "3値以外の文字列", src: "male", wantErr: true},
		{name: "想定しない型", src: 1.5, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := application.Gender("sentinel")
			err := got.Scan(tt.src)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Scan(%v) error = %v, wantErr %v", tt.src, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Scan(%v) = %q, want %q", tt.src, got, tt.want)
			}
		})
	}
}

func TestEvaluateProfileCompletion(t *testing.T) {
	account := application.ProfileAccount{AddressID: ptr(uint(1))}
	full := func() *application.PersonalInfo {
		return &application.PersonalInfo{
			PhoneNumber: ptr("09012345678"), Birthday: date(2000, 1, 1), Gender: application.GenderMale,
		}
	}

	tests := []struct {
		name    string
		account application.ProfileAccount
		info    func() *application.PersonalInfo
		want    bool
	}{
		{name: "すべて登録済み", account: account, info: full, want: true},
		{name: "個人情報が未登録", account: account, info: func() *application.PersonalInfo { return nil }},
		{name: "住所なし", account: application.ProfileAccount{}, info: full},
		{name: "電話番号がnil", account: account, info: func() *application.PersonalInfo {
			i := full()
			i.PhoneNumber = nil

			return i
		}},
		{name: "電話番号が空文字", account: account, info: func() *application.PersonalInfo {
			i := full()
			i.PhoneNumber = ptr("")

			return i
		}},
		{name: "電話番号が半角空白だけ", account: account, info: func() *application.PersonalInfo {
			i := full()
			i.PhoneNumber = ptr("  ")

			return i
		}},
		{name: "電話番号が全角空白だけ", account: account, info: func() *application.PersonalInfo {
			i := full()
			i.PhoneNumber = ptr("　")

			return i
		}},
		{name: "電話番号が改行だけ", account: account, info: func() *application.PersonalInfo {
			i := full()
			i.PhoneNumber = ptr("\n")

			return i
		}},
		{name: "生年月日なし", account: account, info: func() *application.PersonalInfo {
			i := full()
			i.Birthday = nil

			return i
		}},
		{name: "性別が空", account: account, info: func() *application.PersonalInfo {
			i := full()
			i.Gender = ""

			return i
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := application.EvaluateProfileCompletion(tt.account, tt.info())
			if got.Completed != tt.want {
				t.Errorf("Completed = %v, want %v", got.Completed, tt.want)
			}
		})
	}
}

func TestValidateUserRules(t *testing.T) {
	tests := []struct {
		name  string
		facts application.UserRuleFacts
		want  []error
	}{
		{name: "教員で高校なし", facts: application.UserRuleFacts{Role: "teacher"},
			want: []error{application.ErrHighSchoolBlank}},
		{name: "教員は学年なしでも成功", facts: application.UserRuleFacts{Role: "teacher", HasHighSchool: true}},
		{name: "生徒で高校なし", facts: application.UserRuleFacts{Role: "student", HasGrade: true},
			want: []error{application.ErrHighSchoolBlank}},
		{name: "生徒で学年なし", facts: application.UserRuleFacts{Role: "student", HasHighSchool: true},
			want: []error{application.ErrGradeBlank}},
		{name: "生徒で高校も学年もなし", facts: application.UserRuleFacts{Role: "student"},
			want: []error{application.ErrHighSchoolBlank, application.ErrGradeBlank}},
		{name: "生徒ですべて揃う",
			facts: application.UserRuleFacts{Role: "student", HasHighSchool: true, HasGrade: true}},
		{name: "管理者は高校・学年の検証が適用されない", facts: application.UserRuleFacts{Role: "admin"}},
		{name: "ロールが不明な値も適用されない", facts: application.UserRuleFacts{Role: "unknown"}},
		{name: "学級の学年とユーザーの学年が同じ",
			facts: application.UserRuleFacts{
				Role: "admin", GradeID: ptr(uint(1)), SchoolClassGradeID: ptr(uint(1)),
			}},
		{name: "学級がnilなら成功",
			facts: application.UserRuleFacts{Role: "admin", GradeID: ptr(uint(1))}},
		{name: "学年がnilなら成功",
			facts: application.UserRuleFacts{Role: "admin", SchoolClassGradeID: ptr(uint(1))}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := application.ValidateUserRules(tt.facts)
			if len(got) != len(tt.want) {
				t.Fatalf("ValidateUserRules() = %v, want %v", got, tt.want)
			}
			for i := range got {
				if !errors.Is(got[i], tt.want[i]) {
					t.Errorf("ValidateUserRules()[%d] = %v, want %v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestValidateUserRules_SchoolClassGradeMismatch(t *testing.T) {
	t.Run("管理者でも学級と学年の不一致は検証される", func(t *testing.T) {
		got := application.ValidateUserRules(application.UserRuleFacts{
			Role: "admin", GradeID: ptr(uint(1)), SchoolClassGradeID: ptr(uint(2)),
		})
		if len(got) != 1 || !errors.Is(got[0], application.ErrSchoolClassGradeMismatch) {
			t.Errorf("ValidateUserRules() = %v, want [ErrSchoolClassGradeMismatch]", got)
		}
	})

	t.Run("複数が同時に失敗したときは高校→学年→学級の順に返る", func(t *testing.T) {
		got := application.ValidateUserRules(application.UserRuleFacts{
			Role: "student", GradeID: ptr(uint(1)), SchoolClassGradeID: ptr(uint(2)),
		})
		want := []error{
			application.ErrHighSchoolBlank, application.ErrGradeBlank,
			application.ErrSchoolClassGradeMismatch,
		}
		if len(got) != len(want) {
			t.Fatalf("ValidateUserRules() = %v, want %v", got, want)
		}
		for i := range got {
			if !errors.Is(got[i], want[i]) {
				t.Errorf("ValidateUserRules()[%d] = %v, want %v", i, got[i], want[i])
			}
		}
	})
}

func TestValidationMessages(t *testing.T) {
	tests := []struct {
		err  error
		want string
	}{
		{application.ErrNameBlank, "氏名を入力してください"},
		{application.ErrNameKanaBlank, "氏名カナを入力してください"},
		{application.ErrInvalidNameKana, "氏名カナはカタカナで入力してください"},
		{application.ErrInvalidPhoneNumber, "電話番号が不正です"},
		{application.ErrInvalidGender, "性別は一覧にありません"},
		{application.ErrAddressNotFound, "住所が不正です。"},
		{application.ErrBirthdayInFuture, "生年月日は未来日付にできません。"},
		{application.ErrNameKanaTooLong, "氏名カナは100文字以内で入力してください"},
		{application.ErrHighSchoolBlank, "高校を入力してください"},
		{application.ErrGradeBlank, "学年を入力してください"},
		{application.ErrSchoolClassGradeMismatch, "学級の学年が一致しません"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestProfileValidationError_Messages(t *testing.T) {
	err := application.NewProfileValidationError([]error{
		application.ErrNameBlank, application.ErrInvalidGender, application.ErrBirthdayInFuture,
	})

	want := []string{"氏名を入力してください", "性別は一覧にありません", "生年月日は未来日付にできません。"}
	got := err.Messages()
	if len(got) != len(want) {
		t.Fatalf("Messages() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Messages()[%d] = %q, want %q", i, got[i], want[i])
		}
	}

	if err.Error() == "" {
		t.Error("Error() が空です")
	}
}

func TestProfileValidationError_Unwrap(t *testing.T) {
	var err error = application.NewProfileValidationError([]error{
		application.ErrNameBlank, application.ErrAddressNotFound,
	})

	for _, want := range []error{application.ErrNameBlank, application.ErrAddressNotFound} {
		if !errors.Is(err, want) {
			t.Errorf("errors.Is(err, %v) = false, want true", want)
		}
	}
	if errors.Is(err, application.ErrInvalidGender) {
		t.Error("含まれない ErrInvalidGender が errors.Is で真になりました")
	}
}

func TestProfileValidationError_StatusCode(t *testing.T) {
	var err error = application.NewProfileValidationError([]error{application.ErrNameBlank})

	var appErr apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatal("ProfileValidationError が apperror.AppError ではありません")
	}
	if appErr.StatusCode() != 422 {
		t.Errorf("StatusCode() = %d, want 422", appErr.StatusCode())
	}
	if appErr.LogLevel() != slog.LevelInfo {
		t.Errorf("LogLevel() = %v, want %v", appErr.LogLevel(), slog.LevelInfo)
	}

	var msgs apperror.Messages
	if !errors.As(err, &msgs) {
		t.Error("ProfileValidationError が apperror.Messages ではありません")
	}
}
