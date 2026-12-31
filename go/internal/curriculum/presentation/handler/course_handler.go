// Package handler は、curriculum Context のHTTPリクエストを処理するHandlerを提供します。
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
	"github.com/yuta20253/edu-platform/go/internal/curriculum/presentation/response"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// CourseHandler は、コースのHandlerです。
type CourseHandler struct {
	service *application.Service
}

// NewCourseHandler は CourseHandler を返します。
func NewCourseHandler(svc *application.Service) *CourseHandler {
	return &CourseHandler{service: svc}
}

// ListCourses は、コースと単元の一覧を返します（GET /api/v1/student/courses）。
//
// 概要:
// 結果は JSON 配列です。クエリパラメータ subject があれば、科目名で絞り込みます。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 500: 一覧の取得に失敗した
func (h *CourseHandler) ListCourses(c *gin.Context) {
	courses, err := h.service.ListCourses(c.Request.Context(), c.Query("subject"))
	if err != nil {
		_ = c.Error(apperror.NewInternal(err))

		return
	}

	c.JSON(http.StatusOK, response.NewCourseResponses(courses))
}
