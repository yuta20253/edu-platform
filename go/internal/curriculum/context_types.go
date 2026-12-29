package curriculum

import (
	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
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
	// TaskUnitDirectory は、タスクを管理する Context への参照です。
	TaskUnitDirectory = application.TaskUnitDirectory
)

// 解答の対象の確認で返すエラーです。application のエラーを再公開します。
var (
	// ErrAnswerChoiceNotFound は、選択肢が問題のものでないか、削除済みのエラーです。
	ErrAnswerChoiceNotFound = application.ErrAnswerChoiceNotFound
	// ErrAnswerQuestionNotFound は、問題が単元に属さないか、削除済みのエラーです。
	ErrAnswerQuestionNotFound = application.ErrAnswerQuestionNotFound
)

// TaskUnitDirectory の実装が返すエラーです。application のエラーを再公開します。
var (
	// ErrTaskNotFound は、タスクが無いか、操作者のものでないエラーです。
	ErrTaskNotFound = application.ErrTaskNotFound
	// ErrUnitNotFound は、単元がタスクに紐づいていないエラーです。
	ErrUnitNotFound = application.ErrUnitNotFound
)
