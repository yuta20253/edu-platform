package infrastructure

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// FindCourseSubjects は、コースの所属する教科を返します。論理削除済みのコースも返します。
// courseIDs が空なら問い合わせません。
func FindCourseSubjects(
	ctx context.Context, db *gorm.DB, courseIDs []uint,
) ([]CourseSubjectRow, error) {
	if len(courseIDs) == 0 {
		return []CourseSubjectRow{}, nil
	}

	var rows []CourseSubjectRow
	err := gormtx.DBFromContext(ctx, db).
		Table("courses").
		Select("courses.id AS course_id, subjects.id AS subject_id, subjects.name AS subject_name").
		Joins("JOIN subjects ON subjects.id = courses.subject_id").
		Where("courses.id IN ?", courseIDs).
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("コースの教科の取得に失敗しました: %w", err)
	}

	return rows, nil
}
