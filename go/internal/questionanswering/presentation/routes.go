// Package presentation は、question-answering Context のルーティングを提供します。
package presentation

import (
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/presentation/handler"
)

// Handlers は、ルートに登録するHandlerです。
type Handlers struct {
	Question     *handler.QuestionHandler
	Confirmation *handler.ConfirmationHandler
	Answer       *handler.AnswerHandler
	Submission   *handler.SubmissionHandler
}

// RegisterRoutes は、question-answering のエンドポイントを rg（/api/v1のグループ）へ登録します。
// auth は認証Middleware、requireStudent は student ロールの確認Middlewareで、
// どちらも全ルートに適用します。
func RegisterRoutes(
	rg *gin.RouterGroup,
	auth gin.HandlerFunc,
	requireStudent gin.HandlerFunc,
	h Handlers,
) {
	// task-management・curriculum の同じ位置のルートと、パラメータ名を揃える
	// （違うと登録で panic する）
	tasks := rg.Group("/student/tasks/:id", auth, requireStudent)
	{
		tasks.PATCH("/submission", h.Submission.UpdateSubmission)
	}
	units := tasks.Group("/units/:unit_id")
	{
		units.GET("/questions", h.Question.ListQuestions)
		units.GET("/confirmation", h.Confirmation.ShowConfirmation)
		units.POST("/answers", h.Answer.CreateAnswer)
		units.PATCH("/answers/update", h.Answer.UpdateAnswer)
	}
}
