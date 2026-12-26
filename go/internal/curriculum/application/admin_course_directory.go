package application

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
)

// SearchCourses は、論理削除されていないコースを絞り込み・並び替え・ページングして返します。
// 2つ目の戻り値は、ページングする前の件数です。
// Sort・Order の確認は呼び出し元が行います。PerPage は 0 以下なら 20、100 を超えるなら 100 です。
func (s *Service) SearchCourses(
	ctx context.Context, params SearchCoursesParams,
) ([]CourseSummary, int64, error) {
	rows, total, err := infrastructure.SearchCourses(
		ctx, s.db, infrastructure.SearchCoursesParams(params))
	if err != nil {
		return nil, 0, fmt.Errorf("コースの検索に失敗しました: %w", err)
	}
	if len(rows) == 0 {
		return []CourseSummary{}, total, nil
	}

	ids := make([]uint, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	units, err := infrastructure.CountUnitsGroupedByCourseID(ctx, s.db, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("コースの単元数の集計に失敗しました: %w", err)
	}
	questions, err := infrastructure.CountQuestionsGroupedByCourseID(ctx, s.db, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("コースの問題数の集計に失敗しました: %w", err)
	}

	courses := make([]CourseSummary, 0, len(rows))
	for _, r := range rows {
		courses = append(courses, CourseSummary{
			ID: r.ID, SubjectID: deref(r.SubjectID), SubjectName: deref(r.SubjectName),
			LevelNumber: r.LevelNumber, LevelName: r.LevelName,
			UnitsCount: int(units[r.ID]), QuestionsCount: int(questions[r.ID]),
			CreatedAt: r.CreatedAt,
		})
	}

	return courses, total, nil
}

// FindCourseDetail は、コースの詳細を返します。論理削除済みのコースも返します。
// 単元と問題数は、論理削除されていないものが対象です。該当が無ければ found は false です。
func (s *Service) FindCourseDetail(
	ctx context.Context, courseID uint,
) (CourseDetail, bool, error) {
	course, found, err := infrastructure.FindCourseByID(ctx, s.db, courseID)
	if err != nil {
		return CourseDetail{}, false, fmt.Errorf("コースの詳細の取得に失敗しました: %w", err)
	}
	if !found {
		return CourseDetail{}, false, nil
	}

	units, err := s.unitSummaries(ctx, courseID)
	if err != nil {
		return CourseDetail{}, false, err
	}

	return CourseDetail{
		ID: course.ID, SubjectID: deref(course.SubjectID),
		SubjectName: deref(course.SubjectName), LevelNumber: course.LevelNumber,
		LevelName: course.LevelName, Description: deref(course.Description), Units: units,
	}, true, nil
}

// unitSummaries は、コースの単元を問題数とあわせて返します。
func (s *Service) unitSummaries(ctx context.Context, courseID uint) ([]UnitSummary, error) {
	rows, err := infrastructure.FindUnitsByCourseID(ctx, s.db, courseID)
	if err != nil {
		return nil, fmt.Errorf("コースの単元の取得に失敗しました: %w", err)
	}

	ids := make([]uint, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	counts, err := infrastructure.CountQuestionsGroupedByUnitID(ctx, s.db, ids)
	if err != nil {
		return nil, fmt.Errorf("単元の問題数の集計に失敗しました: %w", err)
	}

	units := make([]UnitSummary, 0, len(rows))
	for _, r := range rows {
		units = append(units, UnitSummary{
			ID: r.ID, UnitName: r.UnitName, QuestionsCount: int(counts[r.ID]),
		})
	}

	return units, nil
}

// FindUnitDetail は、courseID のコースに属する単元の詳細を返します。
// 該当が無ければ found は false です。論理削除された問題・選択肢・ヒント・解説は含みません。
func (s *Service) FindUnitDetail(
	ctx context.Context, courseID, unitID uint,
) (UnitDetail, bool, error) {
	row, found, err := infrastructure.FindUnitForDetail(ctx, s.db, courseID, unitID)
	if err != nil {
		return UnitDetail{}, false, fmt.Errorf("単元の詳細の取得に失敗しました: %w", err)
	}
	if !found {
		return UnitDetail{}, false, nil
	}

	questions := make([]QuestionDetail, 0, len(row.Questions))
	for _, q := range row.Questions {
		questions = append(questions, toQuestionDetail(q))
	}

	return UnitDetail{
		ID: row.ID, CourseID: row.CourseID, UnitName: row.UnitName,
		Course: CourseRef{
			ID: row.CourseID, SubjectID: deref(row.SubjectID),
			SubjectName: deref(row.SubjectName), LevelName: row.LevelName,
			LevelNumber: row.LevelNumber,
		},
		Questions: questions,
	}, true, nil
}

func toQuestionDetail(q infrastructure.QuestionRow) QuestionDetail {
	choices := make([]ChoiceDetail, 0, len(q.Choices))
	for _, c := range q.Choices {
		choices = append(choices, ChoiceDetail{
			ID: c.ID, ChoiceNumber: deref(c.ChoiceNumber), Text: deref(c.ChoiceText),
		})
	}
	hints := make([]HintDetail, 0, len(q.Hints))
	for _, h := range q.Hints {
		hints = append(hints, HintDetail{
			ID: h.ID, StepNumber: deref(h.StepNumber), Text: deref(h.HintText),
		})
	}
	explanations := make([]ExplanationDetail, 0, len(q.Explanations))
	for _, e := range q.Explanations {
		explanations = append(explanations, ExplanationDetail{
			ID: e.ID, Text: deref(e.ExplanationText),
		})
	}

	return QuestionDetail{
		ID: q.ID, QuestionText: q.QuestionText, CorrectAnswer: q.CorrectAnswer,
		Choices: choices, Hints: hints, Explanations: explanations,
	}
}
