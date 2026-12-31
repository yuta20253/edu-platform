package valueobject

// SignUpRoleRequirement は、登録時にロールごとに必須となる項目（高校・学年・生徒コード）の要件です。
type SignUpRoleRequirement struct {
	roleName string
}

// NewSignUpRoleRequirement は、ロール名に応じた要件を返します。
// student・teacher・admin 以外のロール名は、どの項目も必須としません。
func NewSignUpRoleRequirement(roleName string) SignUpRoleRequirement {
	return SignUpRoleRequirement{roleName: roleName}
}

// RequiresHighSchool は、高校が必須かを返します。
//
// 概要:
// student・teacher が必須で、admin は不要です。
//
// 戻り値:
//   - bool: 必須なら真
func (r SignUpRoleRequirement) RequiresHighSchool() bool {
	return r.roleName == RoleNameStudent || r.roleName == RoleNameTeacher
}

// RequiresGrade は、学年が必須かを返します。
//
// 概要:
// student は、生徒コードで管理される高校では学年の代わりに生徒コードを使うため不要です。
//
// 引数:
//   - highSchoolIsCSVManaged: 高校が生徒コードで管理されていれば真
//
// 戻り値:
//   - bool: 必須なら真
func (r SignUpRoleRequirement) RequiresGrade(highSchoolIsCSVManaged bool) bool {
	switch r.roleName {
	case RoleNameStudent:
		return !highSchoolIsCSVManaged
	case RoleNameTeacher:
		return true
	default:
		return false
	}
}

// RequiresStudentNumber は、生徒コードが必須かを返します。
//
// 概要:
// student が、生徒コードで管理される高校を選んだ場合だけ必須です。
//
// 引数:
//   - highSchoolIsCSVManaged: 高校が生徒コードで管理されていれば真
//
// 戻り値:
//   - bool: 必須なら真
func (r SignUpRoleRequirement) RequiresStudentNumber(highSchoolIsCSVManaged bool) bool {
	return r.roleName == RoleNameStudent && highSchoolIsCSVManaged
}
