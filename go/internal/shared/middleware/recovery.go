package middleware

import (
	"fmt"
	"io"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

// Recovery は、panic を捕まえるミドルウェアを返します。
//
// 概要:
// 後段の panic の値と発生箇所を c.Error に渡して中断します。
// ログの出力と500の応答は ErrorHandler が行うため、ErrorHandler の後に登録します。
// クライアントの切断による panic は gin が扱い、応答を書きません。
//
// 戻り値:
//   - gin.HandlerFunc: ミドルウェア
func Recovery() gin.HandlerFunc {
	// gin の既定の出力はリクエストのヘッダーを含むため、捨てる
	return gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered any) {
		_ = c.Error(fmt.Errorf("panicが発生しました: %v\n%s", recovered, debug.Stack()))
		c.Abort()
	})
}
