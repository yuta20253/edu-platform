package application

import "context"

// TaskUnitDirectory は、タスクと単元の紐づきを参照します。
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
	//   - ErrTaskNotFound: タスクが無い
	//   - ErrUnitNotFound: 単元が紐づいていない
	VerifyTaskUnit(ctx context.Context, taskID, unitID, userID uint) error
}

// TaskStarter は、タスクを着手にします。
type TaskStarter interface {
	// StartTask は、未着手のタスクを進行中にします。
	//
	// 概要:
	// ctx のトランザクションに参加します。未着手でないタスクは変更しません。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - taskID: タスクの識別子
	//
	// 戻り値:
	//   - error: 失敗の内容
	StartTask(ctx context.Context, taskID uint) error
}
