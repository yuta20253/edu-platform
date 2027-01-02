package contextadapter

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/dashboard/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering"
)

type todayAnswerCountDirectory struct {
	answerContext *questionanswering.Context
}

// NewTodayAnswerCountDirectory は、question-answering の公開操作を使う
// TodayAnswerCountDirectory を返します。
func NewTodayAnswerCountDirectory(
	answerContext *questionanswering.Context,
) application.TodayAnswerCountDirectory {
	return todayAnswerCountDirectory{answerContext: answerContext}
}

// FindTodayAnswerCount は、利用者の当日の解答件数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//
// 戻り値:
//   - int: 当日の解答件数
//   - error: 失敗の内容
func (d todayAnswerCountDirectory) FindTodayAnswerCount(
	ctx context.Context, userID uint,
) (int, error) {
	count, err := d.answerContext.FindTodayAnswerCount(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("question-answeringの解答件数の取得に失敗しました: %w", err)
	}

	return count, nil
}
