package valueobject

// ロール名（user_roles.name を整数から変換した文字列）です。
//
// ③に記載なし。Account.CompleteInvitation と UserDetailAssembler がロール名を比較するため、
// ③基盤編が「SignUpRoleRequirement と同じ値」とするロール名の定数を、登録編の
// SignUpRoleRequirement に先立って置いた。登録編を取り込む際は本ファイルを正本とし、
// signup_role_requirement.go 側の同名定数を取り除くこと。
const (
	RoleNameStudent = "student"
	RoleNameTeacher = "teacher"
	RoleNameAdmin   = "admin"
)
