// Package handler は、dashboard のHandlerを提供します。
package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/dashboard/application"
	"github.com/yuta20253/edu-platform/go/internal/dashboard/presentation/response"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

// unauthenticatedError は、current user が無いことを表す401のエラーです。
type unauthenticatedError struct{}

func (unauthenticatedError) Error() string { return "ログインしてください" }

func (unauthenticatedError) StatusCode() int { return http.StatusUnauthorized }

func (unauthenticatedError) LogLevel() slog.Level { return slog.LevelInfo }

// DashboardHandler は、生徒のダッシュボードのHandlerです。
type DashboardHandler struct {
	service *application.Service
}

// NewDashboardHandler は DashboardHandler を返します。
func NewDashboardHandler(service *application.Service) *DashboardHandler {
	return &DashboardHandler{service: service}
}

// ShowDashboard は、ログイン中の生徒のダッシュボードを返します（GET /api/v1/student/dashboard）。
//
// 概要:
// リクエストのパラメータは受け取りません。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
//   - 500: 目標の取得に失敗した
func (h *DashboardHandler) ShowDashboard(c *gin.Context) {
	ctx := c.Request.Context()
	user, ok := currentuser.FromContext(ctx)
	if !ok {
		_ = c.Error(unauthenticatedError{})

		return
	}

	data, err := h.service.GetDashboard(ctx, user.AccountID)
	if err != nil {
		_ = c.Error(apperror.NewInternal(err))

		return
	}

	c.JSON(http.StatusOK, response.NewDashboardResponse(data))
}
