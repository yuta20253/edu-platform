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
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - taskID: タスクの識別子
	//   - unitID: 単元の識別子
	//   - userID: 利用者の識別子
	//
	// 戻り値:
	//   - error: 失敗の内容
	//
	// エラー:
	//   - ErrTaskNotFound: タスクが無いか、利用者のものでない
	//   - ErrUnitNotFound: 単元がタスクに紐づいていない
	VerifyTaskUnit(ctx context.Context, taskID, unitID, userID uint) error
}
