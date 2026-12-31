// Package usecase は teacher-permission Context のUseCaseと、UseCaseが返すApplication Errorを定義します。
package usecase

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/shared/domainerror"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/errors"
)

// appError は、HTTPステータスとログレベルを持つ、本Contextが返すApplication Errorです。
// Domain Error から変換したものは、Unwrap で元のエラーを辿れます。
type appError struct {
	message string
	status  int
	cause   error
}

func (e *appError) Error() string { return e.message }

func (e *appError) StatusCode() int { return e.status }

func (e *appError) LogLevel() slog.Level { return slog.LevelInfo }

func (e *appError) Unwrap() error { return e.cause }

// 本Contextが直接返すApplication Errorです。
var (
	// ErrTargetTeacherNotFound は、対象の教員が存在しない（他校・無効化済み・権限レコード無しを含む）ことを表します。
	ErrTargetTeacherNotFound error = &appError{
		message: "ユーザーが見つかりません", status: http.StatusNotFound,
	}
	// ErrLockVersionRequired は、更新に必須の lock_version が送られなかったことを表します。
	ErrLockVersionRequired error = &appError{
		message: "lock_versionは必須です", status: http.StatusUnprocessableEntity,
	}
)

// conversion は、Domain Error と、返すApplication Errorの対応です。
type conversion struct {
	target  error
	message string
	status  int
}

var conversions = []conversion{
	{domainerrors.ErrPermissionDenied, "他教員を編集する権限がありません", http.StatusForbidden},
	{domainerrors.ErrSelfUpdateNotAllowed, "自分自身は更新できません", http.StatusUnprocessableEntity},
	{domainerrors.ErrLastActiveTeacherProtected, "最後の教員は更新できません",
		http.StatusUnprocessableEntity},
	{domainerrors.ErrInvalidGradeScope, "grade_scopeが不正です", http.StatusUnprocessableEntity},
	{domainerror.ErrOptimisticLockConflict, "他のユーザーによってデータが更新されています。再読み込みしてください",
		http.StatusConflict},
}

// toAppError は、err をApplication Errorにします。
//
// 概要:
// 既にApplication Errorならそのまま、Domain Error は対応するApplication Errorへ、
// それ以外は内部エラー（500）にします。
//
// 引数:
//   - err: 変換するエラー
//
// 戻り値:
//   - error: 失敗の内容
func toAppError(err error) error {
	if err == nil {
		return nil
	}

	var appErr apperror.AppError
	if errors.As(err, &appErr) {
		return err
	}

	for _, c := range conversions {
		if errors.Is(err, c.target) {
			return &appError{message: c.message, status: c.status, cause: err}
		}
	}

	return apperror.NewInternal(err)
}
