package application

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
)

// SearchCourses は、論理削除されていないコースを絞り込み・並び替え・ページングして返します。
//
// 概要:
// Sort・Order の確認は呼び出し元が行います。PerPage は 0 以下なら 20、100 を超えるなら 100 です。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - params: 絞り込み・並び替え・ページの指定
//
// 戻り値:
//   - []CourseSummary: コースの一覧
//   - int64: ページングする前の件数
//   - error: 失敗の内容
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

// FindCourseDetail は、コースの詳細を返します。
//
// 概要:
// 論理削除済みのコースも返します。単元と問題数は、論理削除されていないものが対象です。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - courseID: コースの識別子
//
// 戻り値:
//   - CourseDetail: コースの詳細
//   - bool: 該当が無ければ偽
//   - error: 失敗の内容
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
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - courseID: コースの識別子
//
// 戻り値:
//   - []UnitSummary: 単元の一覧
//   - error: 失敗の内容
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
