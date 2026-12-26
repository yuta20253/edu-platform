// Package curriculum は、学習内容（コース・単元・問題）を参照する curriculum Context です。
// 生徒向けのコース一覧と、他Contextへ公開する参照操作を提供します。
package curriculum

import (
	"context"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
	"github.com/yuta20253/edu-platform/go/internal/curriculum/presentation"
	"github.com/yuta20253/edu-platform/go/internal/curriculum/presentation/handler"
)

// 他Contextへ渡す型です。application の型を再公開します。
type (
	// UnitInfo は、単元の情報です。
	UnitInfo = application.UnitInfo
	// QuestionInfo は、問題の情報です。
	QuestionInfo = application.QuestionInfo
	// QuestionChoiceInfo は、問題の選択肢です。
	QuestionChoiceInfo = application.QuestionChoiceInfo
	// QuestionHintInfo は、問題のヒントです。
	QuestionHintInfo = application.QuestionHintInfo
	// AnswerTargetInfo は、解答の登録の判定に使う値です。
	AnswerTargetInfo = application.AnswerTargetInfo
	// AnswerUpdateTargetInfo は、解答の更新の判定に使う値です。
	AnswerUpdateTargetInfo = application.AnswerUpdateTargetInfo
	// CourseSubjectInfo は、コースが所属する教科です。
	CourseSubjectInfo = application.CourseSubjectInfo
	// SearchCoursesParams は、コースの検索の条件です。
	SearchCoursesParams = application.SearchCoursesParams
	// CourseSummary は、コースの一覧の1件です。
	CourseSummary = application.CourseSummary
	// CourseDetail は、コースの詳細です。
	CourseDetail = application.CourseDetail
	// UnitSummary は、コースの詳細に含む単元です。
	UnitSummary = application.UnitSummary
	// UnitDetail は、単元の詳細です。
	UnitDetail = application.UnitDetail
	// CourseRef は、単元が属するコースです。
	CourseRef = application.CourseRef
	// QuestionDetail は、単元の詳細に含む問題です。
	QuestionDetail = application.QuestionDetail
	// ChoiceDetail は、問題の詳細に含む選択肢です。
	ChoiceDetail = application.ChoiceDetail
	// HintDetail は、問題の詳細に含むヒントです。
	HintDetail = application.HintDetail
	// ExplanationDetail は、問題の詳細に含む解説です。
	ExplanationDetail = application.ExplanationDetail
	// QuestionLocationInfo は、問題と所属する単元・コースの対応です。
	QuestionLocationInfo = application.QuestionLocationInfo
	// SubjectCurriculumIDs は、教科に属するコースと単元の識別子です。
	SubjectCurriculumIDs = application.SubjectCurriculumIDs
	// ContentInventory は、学習内容の在庫です。
	ContentInventory = application.ContentInventory
)

// 解答の対象の確認で返すエラーです。application のエラーを再公開します。
var (
	// ErrAnswerChoiceNotFound は、選択肢が問題のものでないか、削除済みのエラーです。
	ErrAnswerChoiceNotFound = application.ErrAnswerChoiceNotFound
	// ErrAnswerQuestionNotFound は、問題が単元に属さないか、削除済みのエラーです。
	ErrAnswerQuestionNotFound = application.ErrAnswerQuestionNotFound
)

// Context は、curriculum Context の依存関係と公開操作を持ちます。
type Context struct {
	svc           *application.Service
	courseHandler *handler.CourseHandler
}

// NewContext は、curriculum Context を組み立てます。
func NewContext(db *gorm.DB) *Context {
	svc := application.NewService(db)

	return &Context{svc: svc, courseHandler: handler.NewCourseHandler(svc)}
}

// RegisterRoutes は、curriculum のエンドポイントを rg（/api/v1のグループ）へ登録します。
// auth は認証Middleware、requireStudent は student ロールの確認Middlewareです。
func (c *Context) RegisterRoutes(
	rg *gin.RouterGroup,
	auth gin.HandlerFunc,
	requireStudent gin.HandlerFunc,
) {
	presentation.RegisterRoutes(rg, auth, requireStudent, c.courseHandler)
}

// ExistsAllUnits は、unitIDs の単元がすべて存在するかを返します。空の場合は true です。
func (c *Context) ExistsAllUnits(ctx context.Context, unitIDs []uint) (bool, error) {
	return c.svc.ExistsAllUnits(ctx, unitIDs)
}

// FindUnitsByIDs は、unitIDs の単元の情報を返します。
func (c *Context) FindUnitsByIDs(ctx context.Context, unitIDs []uint) ([]UnitInfo, error) {
	return c.svc.FindUnitsByIDs(ctx, unitIDs)
}

// FindUnitQuestions は、単元の問題を返します。
func (c *Context) FindUnitQuestions(ctx context.Context, unitID uint) ([]QuestionInfo, error) {
	return c.svc.FindUnitQuestions(ctx, unitID)
}

// FindQuestionForAnswer は、解答の登録の対象を確認して返します。
func (c *Context) FindQuestionForAnswer(
	ctx context.Context, unitID, questionID, questionChoiceID uint,
) (AnswerTargetInfo, error) {
	return c.svc.FindQuestionForAnswer(ctx, unitID, questionID, questionChoiceID)
}

// FindQuestionForAnswerUpdate は、解答の更新の対象を確認して返します。
func (c *Context) FindQuestionForAnswerUpdate(
	ctx context.Context, questionID, questionChoiceID uint,
) (AnswerUpdateTargetInfo, error) {
	return c.svc.FindQuestionForAnswerUpdate(ctx, questionID, questionChoiceID)
}

// CountAllQuestions は、論理削除されていない問題の総数を返します。
func (c *Context) CountAllQuestions(ctx context.Context) (int, error) {
	return c.svc.CountAllQuestions(ctx)
}

// CountQuestions は、unitIDs の単元の問題数を返します。
func (c *Context) CountQuestions(ctx context.Context, unitIDs []uint) (int, error) {
	return c.svc.CountQuestions(ctx, unitIDs)
}

// FindCourseSubjects は、コースが所属する教科を返します。
func (c *Context) FindCourseSubjects(
	ctx context.Context, courseIDs []uint,
) ([]CourseSubjectInfo, error) {
	return c.svc.FindCourseSubjects(ctx, courseIDs)
}

// SearchCourses は、コースの一覧と総件数を返します。
func (c *Context) SearchCourses(
	ctx context.Context, params SearchCoursesParams,
) ([]CourseSummary, int64, error) {
	return c.svc.SearchCourses(ctx, params)
}

// FindCourseDetail は、コースの詳細を返します。
func (c *Context) FindCourseDetail(
	ctx context.Context, courseID uint,
) (CourseDetail, bool, error) {
	return c.svc.FindCourseDetail(ctx, courseID)
}

// FindUnitDetail は、コースに属する単元の詳細を返します。
func (c *Context) FindUnitDetail(
	ctx context.Context, courseID, unitID uint,
) (UnitDetail, bool, error) {
	return c.svc.FindUnitDetail(ctx, courseID, unitID)
}

// FindQuestionLocations は、問題と所属する単元・コースの対応を返します。
func (c *Context) FindQuestionLocations(
	ctx context.Context, questionIDs []uint,
) ([]QuestionLocationInfo, error) {
	return c.svc.FindQuestionLocations(ctx, questionIDs)
}

// FindCourseAndUnitIDsBySubject は、教科に属するコースと単元の識別子を返します。
func (c *Context) FindCourseAndUnitIDsBySubject(
	ctx context.Context, subjectID uint,
) (SubjectCurriculumIDs, error) {
	return c.svc.FindCourseAndUnitIDsBySubject(ctx, subjectID)
}

// FindContentInventory は、学習内容の在庫を返します。
func (c *Context) FindContentInventory(ctx context.Context) (ContentInventory, error) {
	return c.svc.FindContentInventory(ctx)
}
