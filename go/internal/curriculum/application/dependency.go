package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// TaskUnitDirectory が返すエラーです。文言がそのままレスポンスになります。
var (
	// ErrTaskNotFound は、タスクが無いか、操作者のものでないエラーです。
	ErrTaskNotFound = apperror.NewNotFound("タスクが見つかりません")
	// ErrUnitNotFound は、単元がタスクに紐づいていないエラーです。
	ErrUnitNotFound = apperror.NewNotFound("単元が見つかりません")
)

// TaskUnitDirectory は、タスクを管理する Context への参照です。
type TaskUnitDirectory interface {
	// VerifyTaskUnit は、タスクが利用者のもので、単元が紐づいていることを確かめます。
	// タスクが無い場合は ErrTaskNotFound、紐づいていない場合は ErrUnitNotFound を返します。
	VerifyTaskUnit(ctx context.Context, taskID, unitID, userID uint) error
}
