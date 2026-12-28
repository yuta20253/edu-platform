package handler

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

// 作成と更新のエラーメッセージを返す順です。
var (
	createOrder = []error{
		application.ErrUnitNotFound, application.ErrPriorityRequired,
		application.ErrGoalRequired, application.ErrTitleRequired,
		application.ErrTitleTooLong, application.ErrContentRequired,
		application.ErrDueDateRequired, application.ErrGoalNotOwned,
		application.ErrInvalidDueDate, application.ErrDueDateAfterGoalDueDate,
	}
	updateOrder = []error{
		application.ErrUnitNotFound, application.ErrPriorityRequired,
		application.ErrTitleRequired, application.ErrTitleTooLong,
		application.ErrContentRequired, application.ErrDueDateRequired,
		application.ErrInvalidDueDate, application.ErrStartedUnitCannotBeRemoved,
		application.ErrDueDateAfterGoalDueDate,
	}
)

// errUnauthenticated は、current user が無い場合の401のエラーです。
type errUnauthenticated struct{}

func (errUnauthenticated) Error() string { return "ログインしてください" }

func (errUnauthenticated) StatusCode() int { return http.StatusUnauthorized }

func (errUnauthenticated) LogLevel() slog.Level { return slog.LevelInfo }

var (
	errMissingTask   = application.NewBadRequestError("必須パラメータ「task」がありません")
	errMalformedBody = application.NewBadRequestError("リクエストの形式が正しくありません")
)

// toAppError は、task-management のエラーを、ステータスを持つエラーにします。
// それ以外のエラーはそのまま返し、500にします。
func toAppError(err error) error {
	if errors.Is(err, application.ErrTaskNotFound) {
		return apperror.NewNotFound(application.ErrTaskNotFound.Error())
	}

	return err
}

// bindJSON は、本文を req に読み込みます。空の本文と、オブジェクトでない本文は、
// キーが無いのと同じ扱いにするため、req を変えずに nil を返します。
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

// validationError は、失敗を order の順に並べた422のエラーにします。失敗が無ければ nil です。
// 状態の失敗は入力によらないため、422にしません。
func validationError(failures, order []error) error {
	if len(failures) == 0 {
		return nil
	}

	rank := func(err error) int {
		return slices.IndexFunc(order, func(target error) bool { return errors.Is(err, target) })
	}
	for _, err := range failures {
		if errors.Is(err, application.ErrInvalidTaskStatus) {
			return err
		}
	}
	slices.SortStableFunc(failures, func(a, b error) int { return cmp.Compare(rank(a), rank(b)) })

	return application.NewValidationError(failures)
}

// inTx は、fn をトランザクションで実行し、失敗に message を付けて返します。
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
