// Package authentication は、ログイン・ログアウト・新規登録・パスワードリセットと、
// アクセストークンの検証を担う authentication Context です。
package authentication

import "github.com/yuta20253/edu-platform/go/internal/authentication/application"

// 他Contextと cmd/server が使う型です。application の型を再公開します。
type (
	// TeacherPermissionReader は、教員の権限設定を参照します。
	TeacherPermissionReader = application.TeacherPermissionReader
	// TeacherPermissionSummary は、教員の権限設定です。
	TeacherPermissionSummary = application.TeacherPermissionSummary
)
