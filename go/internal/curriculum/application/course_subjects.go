package application

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
)

// FindCourseSubjects は、コースが所属する教科を返します。
//
// 概要:
// 論理削除済みのコースも返し、存在しない識別子は含みません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - courseIDs: コースの識別子の集合
//
// 戻り値:
//   - []CourseSubjectInfo: コースごとの教科
//   - error: 失敗の内容
func (s *Service) FindCourseSubjects(
	ctx context.Context, courseIDs []uint,
) ([]CourseSubjectInfo, error) {
	rows, err := infrastructure.FindCourseSubjects(ctx, s.db, courseIDs)
	if err != nil {
		return nil, fmt.Errorf("コースの教科の取得に失敗しました: %w", err)
	}

	subjects := make([]CourseSubjectInfo, 0, len(rows))
	for _, r := range rows {
		subjects = append(subjects, CourseSubjectInfo(r))
	}

	return subjects, nil
}
