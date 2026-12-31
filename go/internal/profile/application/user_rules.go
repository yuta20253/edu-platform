package application

// UserRuleFacts は、ユーザーの検証（高校・学年・学級）の判定に使う事実です。
// 各事実は、取得元を1つにします。ロールは認証 Context の事実なので FindCurrentUser の結果から、
// 高校・学年・学級は users の行（と学級）から読みます。
type UserRuleFacts struct {
	// Role は user_roles の名前（student・teacher・admin）です。
	Role string
	// HasHighSchool・HasGrade は、更新前のユーザーに高校・学年があるかです。
	HasHighSchool bool
	HasGrade      bool
	// GradeID はユーザーの学年、SchoolClassGradeID はユーザーの学級の学年です。無ければ nil です。
	GradeID            *uint
	SchoolClassGradeID *uint
}

// ValidateUserRules は、ユーザーの高校・学年・学級の設定を検証します。
//
// 概要:
// Railsの User の検証を、高校→学年→学級の順に返します。
// 教員・生徒は高校、生徒は学年が必要です。
// 学級の学年とユーザーの学年は、ともにあれば一致が必要です。
//
// 引数:
//   - f: 検証に使うユーザーの事実
//
// 戻り値:
//   - []error: 失敗の一覧
//
// エラー:
//   - ErrHighSchoolBlank: 教員・生徒に高校が無い
//   - ErrGradeBlank: 生徒に学年が無い
//   - ErrSchoolClassGradeMismatch: 学級の学年とユーザーの学年が違う
func ValidateUserRules(f UserRuleFacts) []error {
	var errs []error

	if (f.Role == "teacher" || f.Role == "student") && !f.HasHighSchool {
		errs = append(errs, ErrHighSchoolBlank)
	}

	if f.Role == "student" && !f.HasGrade {
		errs = append(errs, ErrGradeBlank)
	}

	if f.GradeID != nil && f.SchoolClassGradeID != nil && *f.GradeID != *f.SchoolClassGradeID {
		errs = append(errs, ErrSchoolClassGradeMismatch)
	}

	return errs
}
