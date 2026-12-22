package dto

// ChangePasswordCommand はトークンによるパスワード更新の入力です。
type ChangePasswordCommand struct {
	ResetPasswordToken   string
	Password             string
	PasswordConfirmation string
}

// ChangePasswordResult はパスワード更新の結果です。
type ChangePasswordResult struct {
	Message string
}
