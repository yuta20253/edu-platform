package application

import (
	"errors"
	"fmt"
)

// roleNames は Role と user_roles.name の整数の対応です。
var roleNames = map[Role]int32{
	RoleAdmin:    0,
	RoleStudent:  1,
	RoleTeacher:  2,
	RoleGuardian: 3,
}

func roleFromName(name *int32) (Role, error) {
	if name == nil {
		return "", errors.New("役割が設定されていません")
	}

	for role, n := range roleNames {
		if n == *name {
			return role, nil
		}
	}

	return "", fmt.Errorf("未知の役割です: %d", *name)
}

// RoleName は、役割に対応する user_roles.name の整数を返します。
//
// 概要:
// 他Contextが user_roles を参照するとき、整数を自前で持たずに済むよう公開します。
//
// 引数:
//   - role: 役割
//
// 戻り値:
//   - int32: user_roles.name の整数
//   - error: 失敗の内容
func RoleName(role Role) (int32, error) {
	return roleToName(role)
}

func roleToName(role Role) (int32, error) {
	n, ok := roleNames[role]
	if !ok {
		return 0, fmt.Errorf("未知の役割です: %q", role)
	}

	return n, nil
}
