package application

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
)

// ErrUnitInconsistent は、タスクに紐づくと確認した単元が取得できないエラーです。
var ErrUnitInconsistent = errors.New("タスクに紐づく単元が取得できません")

// StudentUnitDetail は、生徒に返す単元の詳細です。
type StudentUnitDetail struct {
	ID       uint
	CourseID uint
	UnitName string
	Course   StudentUnitCourse
}

// StudentUnitCourse は、単元が所属するコースです。
type StudentUnitCourse struct {
	ID          uint
	LevelNumber int
	LevelName   string
}

// ShowUnitDetailService は、タスクに紐づく単元の詳細を取得します。
type ShowUnitDetailService struct {
	db    *gorm.DB
	tasks TaskUnitDirectory
}

// NewShowUnitDetailService は ShowUnitDetailService を返します。
func NewShowUnitDetailService(db *gorm.DB, tasks TaskUnitDirectory) *ShowUnitDetailService {
	return &ShowUnitDetailService{db: db, tasks: tasks}
}

// ShowUnitDetail は、userID のタスクに紐づく単元の詳細を返します。
//
// 概要:
// 単元とコースは論理削除済みでも返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - taskID: タスクの識別子
//   - unitID: 単元の識別子
//
// 戻り値:
//   - *StudentUnitDetail: 単元の詳細
//   - error: 失敗の内容
//
// エラー:
//   - ErrTaskNotFound: タスクが無いか、利用者のものでない
//   - ErrUnitNotFound: 単元がタスクに紐づいていない
//   - ErrUnitInconsistent: タスクに紐づくと確認した単元が取得できない
func (s *ShowUnitDetailService) ShowUnitDetail(
	ctx context.Context, userID, taskID, unitID uint,
) (*StudentUnitDetail, error) {
	// 他の利用者の単元を読まないように、確認が済むまで単元を取得しない
	if err := s.tasks.VerifyTaskUnit(ctx, taskID, unitID, userID); err != nil {
		return nil, err
	}

	row, err := infrastructure.FindUnitByID(ctx, s.db, unitID)
	if errors.Is(err, infrastructure.ErrUnitNotFound) {
		return nil, fmt.Errorf("task_id=%d unit_id=%d: %w", taskID, unitID, ErrUnitInconsistent)
	}
	if err != nil {
		return nil, fmt.Errorf("単元の詳細の取得に失敗しました: %w", err)
	}

	return &StudentUnitDetail{
		ID: row.ID, CourseID: row.CourseID, UnitName: row.UnitName,
		Course: StudentUnitCourse{
			ID: row.CourseID, LevelNumber: row.LevelNumber, LevelName: row.LevelName,
		},
	}, nil
}
