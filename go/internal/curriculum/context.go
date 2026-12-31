// Package curriculum は、学習内容（コース・単元・問題）を参照する curriculum Context です。
// 生徒向けのコース一覧と単元の詳細、他Contextへ公開する参照操作を提供します。
package curriculum

import (
	"context"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
	"github.com/yuta20253/edu-platform/go/internal/curriculum/presentation"
	"github.com/yuta20253/edu-platform/go/internal/curriculum/presentation/handler"
)

// Context は、curriculum Context の依存関係と公開操作を持ちます。
type Context struct {
	svc           *application.Service
	courseHandler *handler.CourseHandler
	unitHandler   *handler.UnitHandler
}

// NewContext は、curriculum Context を組み立てます。
func NewContext(db *gorm.DB, tasks TaskUnitDirectory) *Context {
	svc := application.NewService(db)

	return &Context{
		svc:           svc,
		courseHandler: handler.NewCourseHandler(svc),
		unitHandler:   handler.NewUnitHandler(application.NewShowUnitDetailService(db, tasks)),
	}
}

// RegisterRoutes は、curriculum のエンドポイントを登録します。
//
// 引数:
//   - rg: /api/v1のグループ
//   - auth: 認証Middleware
//   - requireStudent: student ロールの確認Middleware
func (c *Context) RegisterRoutes(
	rg *gin.RouterGroup,
	auth gin.HandlerFunc,
	requireStudent gin.HandlerFunc,
) {
	presentation.RegisterRoutes(rg, auth, requireStudent, c.courseHandler, c.unitHandler)
}

// ExistsAllUnits は、unitIDs の単元がすべて存在するかを返します。
//
// 概要:
// unitIDs に重複があると false になります。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitIDs: 単元の識別子の集合
//
// 戻り値:
//   - bool: すべて存在するなら真。空の場合も真
//   - error: 失敗の内容
func (c *Context) ExistsAllUnits(ctx context.Context, unitIDs []uint) (bool, error) {
	return c.svc.ExistsAllUnits(ctx, unitIDs)
}

// FindUnitsByIDs は、unitIDs の単元の情報を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitIDs: 単元の識別子の集合
//
// 戻り値:
//   - []UnitInfo: 単元の情報
//   - error: 失敗の内容
func (c *Context) FindUnitsByIDs(ctx context.Context, unitIDs []uint) ([]UnitInfo, error) {
	return c.svc.FindUnitsByIDs(ctx, unitIDs)
}

// FindUnitQuestions は、単元の問題を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitID: 単元の識別子
//
// 戻り値:
//   - []QuestionInfo: 問題の一覧
//   - error: 失敗の内容
func (c *Context) FindUnitQuestions(ctx context.Context, unitID uint) ([]QuestionInfo, error) {
	return c.svc.FindUnitQuestions(ctx, unitID)
}

// FindQuestionForAnswer は、解答の登録の対象を確認して返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitID: 単元の識別子
//   - questionID: 問題の識別子
//   - questionChoiceID: 選択肢の識別子
//
// 戻り値:
//   - AnswerTargetInfo: 判定に使う値
//   - error: 失敗の内容
//
// エラー:
//   - ErrAnswerChoiceNotFound: 選択肢が問題のものでないか、論理削除されている
//   - ErrAnswerQuestionNotFound: 問題が単元に属さないか、論理削除されている
func (c *Context) FindQuestionForAnswer(
	ctx context.Context, unitID, questionID, questionChoiceID uint,
) (AnswerTargetInfo, error) {
	return c.svc.FindQuestionForAnswer(ctx, unitID, questionID, questionChoiceID)
}

// FindQuestionForAnswerUpdate は、解答の更新の対象を確認して返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - questionID: 問題の識別子
//   - questionChoiceID: 選択肢の識別子
//
// 戻り値:
//   - AnswerUpdateTargetInfo: 判定に使う値
//   - error: 失敗の内容
//
// エラー:
//   - ErrAnswerChoiceNotFound: 選択肢が問題のものでないか、論理削除されている
//   - ErrAnswerQuestionNotFound: 問題が無い
func (c *Context) FindQuestionForAnswerUpdate(
	ctx context.Context, questionID, questionChoiceID uint,
) (AnswerUpdateTargetInfo, error) {
	return c.svc.FindQuestionForAnswerUpdate(ctx, questionID, questionChoiceID)
}

// FindChoiceNumbers は、選択肢の識別子ごとの番号を返します。
//
// 概要:
// 論理削除した選択肢も含みます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - questionChoiceIDs: 選択肢の識別子の集合
//
// 戻り値:
//   - map[uint]*int: 識別子ごとの番号。番号の無い選択肢の値は nil
//   - error: 失敗の内容
func (c *Context) FindChoiceNumbers(
	ctx context.Context, questionChoiceIDs []uint,
) (map[uint]*int, error) {
	return c.svc.FindChoiceNumbers(ctx, questionChoiceIDs)
}

// CountAllQuestions は、論理削除されていない問題の総数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//
// 戻り値:
//   - int: 問題の総数
//   - error: 失敗の内容
func (c *Context) CountAllQuestions(ctx context.Context) (int, error) {
	return c.svc.CountAllQuestions(ctx)
}

// CountQuestions は、unitIDs の単元の問題数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitIDs: 単元の識別子の集合
//
// 戻り値:
//   - int: 問題数
//   - error: 失敗の内容
func (c *Context) CountQuestions(ctx context.Context, unitIDs []uint) (int, error) {
	return c.svc.CountQuestions(ctx, unitIDs)
}

// FindCourseSubjects は、コースが所属する教科を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - courseIDs: コースの識別子の集合
//
// 戻り値:
//   - []CourseSubjectInfo: コースごとの教科
//   - error: 失敗の内容
func (c *Context) FindCourseSubjects(
	ctx context.Context, courseIDs []uint,
) ([]CourseSubjectInfo, error) {
	return c.svc.FindCourseSubjects(ctx, courseIDs)
}

// SearchCourses は、コースの一覧と総件数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - params: 絞り込み・並び替え・ページの指定
//
// 戻り値:
//   - []CourseSummary: コースの一覧
//   - int64: 総件数
//   - error: 失敗の内容
func (c *Context) SearchCourses(
	ctx context.Context, params SearchCoursesParams,
) ([]CourseSummary, int64, error) {
	return c.svc.SearchCourses(ctx, params)
}

// FindCourseDetail は、コースの詳細を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - courseID: コースの識別子
//
// 戻り値:
//   - CourseDetail: コースの詳細
//   - bool: 該当が無ければ偽
//   - error: 失敗の内容
func (c *Context) FindCourseDetail(
	ctx context.Context, courseID uint,
) (CourseDetail, bool, error) {
	return c.svc.FindCourseDetail(ctx, courseID)
}

// FindUnitDetail は、コースに属する単元の詳細を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - courseID: コースの識別子
//   - unitID: 単元の識別子
//
// 戻り値:
//   - UnitDetail: 単元の詳細
//   - bool: 該当が無ければ偽
//   - error: 失敗の内容
func (c *Context) FindUnitDetail(
	ctx context.Context, courseID, unitID uint,
) (UnitDetail, bool, error) {
	return c.svc.FindUnitDetail(ctx, courseID, unitID)
}

// FindQuestionLocations は、問題と所属する単元・コースの対応を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - questionIDs: 問題の識別子の集合
//
// 戻り値:
//   - []QuestionLocationInfo: 問題の所属の一覧
//   - error: 失敗の内容
func (c *Context) FindQuestionLocations(
	ctx context.Context, questionIDs []uint,
) ([]QuestionLocationInfo, error) {
	return c.svc.FindQuestionLocations(ctx, questionIDs)
}

// FindCourseAndUnitIDsBySubject は、教科に属するコースと単元の識別子を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - subjectID: 教科の識別子
//
// 戻り値:
//   - SubjectCurriculumIDs: コースと単元の識別子
//   - error: 失敗の内容
func (c *Context) FindCourseAndUnitIDsBySubject(
	ctx context.Context, subjectID uint,
) (SubjectCurriculumIDs, error) {
	return c.svc.FindCourseAndUnitIDsBySubject(ctx, subjectID)
}

// FindContentInventory は、学習内容の在庫を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//
// 戻り値:
//   - ContentInventory: 学習内容の在庫
//   - error: 失敗の内容
func (c *Context) FindContentInventory(ctx context.Context) (ContentInventory, error) {
	return c.svc.FindContentInventory(ctx)
}
