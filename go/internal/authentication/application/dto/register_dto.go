package dto

// RegisterCommand は、新規登録（仮アカウントの有効化を含む）の入力です。
// HighSchoolID・GradeID・StudentNumber は、指定されなかった場合は nil です。
type RegisterCommand struct {
	Email                string
	Password             string
	PasswordConfirmation string
	Name                 string
	NameKana             string
	RoleName             string
	HighSchoolID         *uint
	GradeID              *uint
	StudentNumber        *string
}

// RegisterResult は、新規登録の結果です。
// Activated は、生徒コードで仮アカウントを有効化した場合に true です。
type RegisterResult struct {
	User      UserDetail
	Activated bool
}
