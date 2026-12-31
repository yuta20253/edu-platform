package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// bindJSON は、本文を req に読み込みます。
//
// 概要:
// 空の本文と、オブジェクトでない本文は、キーが無いのと同じ扱いにするため、
// req を変えずに nil を返します。
//
// 引数:
//   - c: リクエストのコンテキスト
//   - req: 読み込み先
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - errMalformedBody（400）: 本文の形式が正しくない
func bindJSON(c *gin.Context, req any) error {
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}

	if err = json.Unmarshal(raw, req); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && typeErr.Field == "" {
			return nil
		}

		return errMalformedBody
	}

	return nil
}

// inTx は、fn をトランザクションで実行し、失敗に message を付けて返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - message: 失敗に付けるメッセージ
//   - fn: 実行する処理
//
// 戻り値:
//   - error: 失敗の内容
func (h *TaskHandler) inTx(
	ctx context.Context, message string, fn func(ctx context.Context) error,
) error {
	err := gormtx.RunInTx(ctx, h.db, func(ctx context.Context, _ *gorm.DB) error {
		return fn(ctx)
	})
	if err != nil {
		return fmt.Errorf("%s: %w", message, err)
	}

	return nil
}
