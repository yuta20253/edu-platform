package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
	"github.com/yuta20253/edu-platform/go/internal/curriculum/presentation/response"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

// errUnauthenticated は、current user が無い場合の401のエラーです。
type errUnauthenticated struct{}

// UnitHandler は、単元のHandlerです。
type UnitHandler struct {
	showUnitDetail *application.ShowUnitDetailService
}

// NewUnitHandler は UnitHandler を返します。
func NewUnitHandler(showUnitDetail *application.ShowUnitDetailService) *UnitHandler {
	return &UnitHandler{showUnitDetail: showUnitDetail}
}

// ShowUnitDetail は、ログイン中の生徒のタスクに紐づく単元を返します
// （GET /api/v1/student/tasks/:task_id/units/:id）。
// ルートのパラメータ名は、id がタスク、unit_id が単元です。
func (h *UnitHandler) ShowUnitDetail(c *gin.Context) {
	ctx := c.Request.Context()
	user, ok := currentuser.FromContext(ctx)
	if !ok {
		_ = c.Error(errUnauthenticated{})

		return
	}

	detail, err := h.showUnitDetail.ShowUnitDetail(
		ctx, user.AccountID, parseID(c.Param("id")), parseID(c.Param("unit_id")),
	)
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewUnitDetailResponse(*detail))
}

func (errUnauthenticated) Error() string { return "ログインしてください" }

// StatusCode は401を返します。
func (errUnauthenticated) StatusCode() int { return http.StatusUnauthorized }

// LogLevel は slog.LevelInfo を返します。
func (errUnauthenticated) LogLevel() slog.Level { return slog.LevelInfo }
