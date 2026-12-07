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

func roleToName(role Role) (int32, error) {
	n, ok := roleNames[role]
	if !ok {
		return 0, fmt.Errorf("未知の役割です: %q", role)
	}

	return n, nil
}
