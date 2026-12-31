package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yuta20253/edu-platform/go/internal/shared/likeescape"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100
	defaultSort    = "created_at"
	orderAsc       = "asc"
	orderDesc      = "desc"
)

// sortColumns は、検索の並び替えに使える列です。
var sortColumns = []string{"level_name", "created_at", "id"}

const courseWithSubjectColumns = "courses.id, courses.subject_id, subjects.name AS subject_name," +
	" courses.level_number, courses.level_name, courses.description, courses.created_at"

// 科目の無いコースも返すため、外部結合にする。
const joinSubjects = "LEFT JOIN subjects ON subjects.id = courses.subject_id"

// FindAllCourses は、論理削除済みを含むすべてのコースを、単元とあわせて返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//
// 戻り値:
//   - []CourseRow: コースの行
//   - error: 失敗の内容
func FindAllCourses(ctx context.Context, db *gorm.DB) ([]CourseRow, error) {
	var rows []CourseRow
	if err := gormtx.DBFromContext(ctx, db).Preload("Units").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("コースの取得に失敗しました: %w", err)
	}

	return rows, nil
}

// FindCoursesBySubjectName は、科目名が name に一致するコースを、単元とあわせて返します。
//
// 概要:
// 論理削除済みも含みます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - name: 科目名
//
// 戻り値:
//   - []CourseRow: コースの行
//   - error: 失敗の内容
func FindCoursesBySubjectName(ctx context.Context, db *gorm.DB, name string) ([]CourseRow, error) {
	var rows []CourseRow
	err := gormtx.DBFromContext(ctx, db).
		Joins("JOIN subjects ON subjects.id = courses.subject_id").
		Where("subjects.name = ?", name).
		Preload("Units").
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("科目名でのコースの取得に失敗しました: %w", err)
	}

	return rows, nil
}

// SearchCourses は、論理削除されていないコースを絞り込み・並び替え・ページングして返します。
//
// 概要:
// Sort・Order が使える値でなければ created_at・desc にします。PerPage は 0 以下なら 20、
// 100 を超えるなら 100 にします。Page は 1 未満なら 1 にします。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - params: 絞り込み・並び替え・ページの指定
//
// 戻り値:
//   - []CourseWithSubjectRow: コースの行
//   - int64: ページングする前の件数
//   - error: 失敗の内容
func SearchCourses(
	ctx context.Context, db *gorm.DB, params SearchCoursesParams,
) ([]CourseWithSubjectRow, int64, error) {
	query := gormtx.DBFromContext(ctx, db).
		Table("courses").
		Where("courses.deleted_at IS NULL")
	if params.SubjectID != nil {
		query = query.Where("courses.subject_id = ?", *params.SubjectID)
	}
	if strings.TrimSpace(params.Keyword) != "" {
		pattern := "%" + likeescape.Escape(params.Keyword) + "%"
		query = query.Where("(courses.level_name LIKE ? "+likeescape.Clause+
			" OR courses.description LIKE ? "+likeescape.Clause+")", pattern, pattern)
	}
	// 件数の取得と行の取得で、条件を共有する
	query = query.Session(&gorm.Session{})

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("コースの件数の取得に失敗しました: %w", err)
	}

	perPage := normalizePerPage(params.PerPage)
	var rows []CourseWithSubjectRow
	err := query.Select(courseWithSubjectColumns).
		Joins(joinSubjects).
		Order(courseOrder(params.Sort, params.Order)).
		Order("courses.id ASC").
		Limit(perPage).
		Offset((max(params.Page, 1) - 1) * perPage).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, fmt.Errorf("コースの検索に失敗しました: %w", err)
	}

	return rows, total, nil
}

func normalizePerPage(perPage int) int {
	if perPage <= 0 {
		return defaultPerPage
	}

	return min(perPage, maxPerPage)
}

// courseOrder は、並び替えの指定を返します。
//
// 概要:
// 使える値以外は SQL に渡しません。
//
// 引数:
//   - sort: 並び替える列
//   - order: 並び順
//
// 戻り値:
//   - clause.OrderByColumn: 並び替えの指定
func courseOrder(sort, order string) clause.OrderByColumn {
	if !slices.Contains(sortColumns, sort) {
		sort = defaultSort
	}
	if order != orderAsc {
		order = orderDesc
	}

	return clause.OrderByColumn{
		Column: clause.Column{Table: "courses", Name: sort},
		Desc:   order == orderDesc,
	}
}

// FindCourseByID は、コースを1件返します。
//
// 概要:
// 論理削除済みのコースも返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - courseID: コースの識別子
//
// 戻り値:
//   - *CourseWithSubjectRow: コースの行
//   - bool: 該当が無ければ偽
//   - error: 失敗の内容
func FindCourseByID(
	ctx context.Context, db *gorm.DB, courseID uint,
) (*CourseWithSubjectRow, bool, error) {
	var row CourseWithSubjectRow
	err := gormtx.DBFromContext(ctx, db).
		Table("courses").
		Select(courseWithSubjectColumns).
		Joins(joinSubjects).
		Where("courses.id = ?", courseID).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("コースの取得に失敗しました: %w", err)
	}

	return &row, true, nil
}
