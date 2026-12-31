package gormrepo

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strings"

	mysqldriver "github.com/go-sql-driver/mysql"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
)

// mysqlDuplicateEntry は、MySQLの一意制約違反のエラー番号です。
const mysqlDuplicateEntry = 1062

// emailKeySuffix は、メールアドレスの一意インデックスの違反を示すエラーメッセージの末尾です
// （例: Duplicate entry '...' for key 'users.index_users_on_email'）。
const emailKeySuffix = "index_users_on_email'"

// convertEmailDuplicate は、メールアドレスの一意制約違反を ErrEmailAlreadyTaken へ変換します。
//
// 概要:
// jti・生徒コードなど他の一意制約違反は、メールアドレスの重複として扱いません。
//
// 引数:
//   - err: DBの失敗
//   - message: それ以外の失敗に付けるメッセージ
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrEmailAlreadyTaken: メールアドレスの重複
func convertEmailDuplicate(err error, message string) error {
	var mysqlErr *mysqldriver.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlDuplicateEntry &&
		strings.HasSuffix(mysqlErr.Message, emailKeySuffix) {
		return domainerrors.ErrEmailAlreadyTaken
	}

	return fmt.Errorf("%s: %w", message, err)
}

// newJTI は、UUID v4 形式の jti を crypto/rand で生成します。
func newJTI() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("jtiの生成に失敗しました: %w", err)
	}

	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
