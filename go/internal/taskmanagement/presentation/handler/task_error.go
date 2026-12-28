package handler

import (
	"cmp"
	"errors"
	"log/slog"
	"net/http"
	"slices"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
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
