package application

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
)

// FindQuestionLocations は、問題と所属する単元・コースの対応を返します。
//
// 概要:
// 存在しない識別子と、問題・単元・コースのいずれかが論理削除されたものは含みません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - questionIDs: 問題の識別子の集合
//
// 戻り値:
//   - []QuestionLocationInfo: 問題の所属の一覧
//   - error: 失敗の内容
func (s *Service) FindQuestionLocations(
	ctx context.Context, questionIDs []uint,
) ([]QuestionLocationInfo, error) {
	rows, err := infrastructure.FindQuestionLocations(ctx, s.db, questionIDs)
	if err != nil {
		return nil, fmt.Errorf("問題の所属の取得に失敗しました: %w", err)
	}

	locations := make([]QuestionLocationInfo, 0, len(rows))
	for _, r := range rows {
		locations = append(locations, QuestionLocationInfo(r))
	}

	return locations, nil
}

// FindCourseAndUnitIDsBySubject は、教科に属するコースと単元の識別子を返します。
//
// 概要:
// 論理削除されたものは含みません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - subjectID: 教科の識別子
//
// 戻り値:
//   - SubjectCurriculumIDs: コースと単元の識別子。該当が無ければ空のスライス
//   - error: 失敗の内容
func (s *Service) FindCourseAndUnitIDsBySubject(
	ctx context.Context, subjectID uint,
) (SubjectCurriculumIDs, error) {
	courseIDs, unitIDs, err := infrastructure.FindCourseAndUnitIDsBySubjectID(ctx, s.db, subjectID)
	if err != nil {
		return SubjectCurriculumIDs{}, fmt.Errorf("教科のコースと単元の取得に失敗しました: %w", err)
	}

	return SubjectCurriculumIDs{CourseIDs: courseIDs, UnitIDs: unitIDs}, nil
}

// FindContentInventory は、有効な単元の総数と、問題を持つ単元の識別子を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//
// 戻り値:
//   - ContentInventory: 単元の総数と、問題を持つ単元の識別子
//   - error: 失敗の内容
func (s *Service) FindContentInventory(ctx context.Context) (ContentInventory, error) {
	total, err := infrastructure.CountActiveUnits(ctx, s.db)
	if err != nil {
		return ContentInventory{}, fmt.Errorf("単元の総数の取得に失敗しました: %w", err)
	}
	ids, err := infrastructure.FindUnitIDsWithQuestions(ctx, s.db)
	if err != nil {
		return ContentInventory{}, fmt.Errorf("問題を持つ単元の取得に失敗しました: %w", err)
	}

	return ContentInventory{TotalUnits: int(total), UnitIDsWithQuestions: ids}, nil
}
