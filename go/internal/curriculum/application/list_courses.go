package application

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
)

// CourseWithUnits は、コースと紐づく単元です。
type CourseWithUnits struct {
	ID          uint
	SubjectID   *uint
	LevelNumber int
	LevelName   string
	Description *string
	DeletedAt   *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Units       []UnitWithTimestamps
}

// UnitWithTimestamps は、コース一覧に含む単元です。
type UnitWithTimestamps struct {
	ID        uint
	CourseID  uint
	UnitName  string
	DeletedAt *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ListCourses は、コースと単元の一覧を返します。
//
// 概要:
// 論理削除済みも含みます。subject が空文字・空白のみでなければ、科目名が一致するコースに絞ります。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - subject: 科目名
//
// 戻り値:
//   - []CourseWithUnits: コースと単元の一覧
//   - error: 失敗の内容
func (s *Service) ListCourses(ctx context.Context, subject string) ([]CourseWithUnits, error) {
	var (
		rows []infrastructure.CourseRow
		err  error
	)
	if strings.TrimSpace(subject) == "" {
		rows, err = infrastructure.FindAllCourses(ctx, s.db)
	} else {
		rows, err = infrastructure.FindCoursesBySubjectName(ctx, s.db, subject)
	}
	if err != nil {
		return nil, fmt.Errorf("コース一覧の取得に失敗しました: %w", err)
	}

	courses := make([]CourseWithUnits, 0, len(rows))
	for _, r := range rows {
		courses = append(courses, toCourseWithUnits(r))
	}

	return courses, nil
}

func toCourseWithUnits(r infrastructure.CourseRow) CourseWithUnits {
	units := make([]UnitWithTimestamps, 0, len(r.Units))
	for _, u := range r.Units {
		units = append(units, UnitWithTimestamps(u))
	}

	return CourseWithUnits{
		ID: r.ID, SubjectID: r.SubjectID, LevelNumber: r.LevelNumber, LevelName: r.LevelName,
		Description: r.Description, DeletedAt: r.DeletedAt, CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt, Units: units,
	}
}
