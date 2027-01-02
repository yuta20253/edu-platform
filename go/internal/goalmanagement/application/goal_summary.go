package application

import (
	"slices"
	"time"
)

// summaryDateLayout は、整形済みの日付の書式です。
const summaryDateLayout = "2006/01/02"

// japanStandardTime は、完了日時を日付にするときのタイムゾーンです。
var japanStandardTime = time.FixedZone("Asia/Tokyo", 9*60*60)

// GoalSummary は、状態と日付を文字列にした目標です。未設定の Description と DueDate は nil です。
type GoalSummary struct {
	ID          uint
	Title       string
	Description *string
	Status      string
	DueDate     *string
	Tasks       []TaskSummary
}

// TaskSummary は、状態・優先度・日付を文字列にした、目標に紐づくタスクです。
type TaskSummary struct {
	ID          uint
	UserID      uint
	GoalID      *uint
	Title       string
	Content     string
	DueDate     *string
	Priority    string
	Status      string
	CompletedAt *string
	Units       []UnitSummary
}

// UnitSummary は、タスクに紐づく単元です。
type UnitSummary struct {
	ID       uint
	CourseID uint
	UnitName string
	Course   CourseSummary
}

// CourseSummary は、単元が属するコースです。
type CourseSummary struct {
	ID          uint
	LevelNumber int
	LevelName   string
}

// NewGoalSummaries は、目標とタスクを、状態と日付を文字列にした形にします。
//
// 概要:
// 日付は YYYY/MM/DD 形式で、完了日は日本時間の日付です。単元の情報が無い単元は含めません。
// 一覧が空の場合も、各一覧は nil にしません。
//
// 引数:
//   - goals: 目標の一覧
//   - units: タスクに紐づく単元の情報
//
// 戻り値:
//   - []GoalSummary: goals と同じ順の一覧
func NewGoalSummaries(goals []GoalWithTasks, units []UnitRef) []GoalSummary {
	byID := make(map[uint]UnitRef, len(units))
	for _, u := range units {
		byID[u.ID] = u
	}

	summaries := make([]GoalSummary, 0, len(goals))
	for _, goal := range goals {
		g := goal.Goal
		tasks := make([]TaskSummary, 0, len(goal.Tasks))
		for _, t := range goal.Tasks {
			tasks = append(tasks, newTaskSummary(t, byID))
		}
		summaries = append(summaries, GoalSummary{
			ID: g.ID, Title: g.Title, Description: g.Description,
			Status: g.Status.String(), DueDate: formatDate(g.DueDate.Ptr()), Tasks: tasks,
		})
	}

	return summaries
}

// TaskUnitIDs は、goals のすべてのタスクの単元の識別子を、重複を除いて昇順で返します。
//
// 引数:
//   - goals: 目標の一覧
//
// 戻り値:
//   - []uint: 単元の識別子。無い場合も nil にしない
func TaskUnitIDs(goals []GoalWithTasks) []uint {
	ids := []uint{}
	for _, g := range goals {
		for _, t := range g.Tasks {
			ids = append(ids, t.UnitIDs...)
		}
	}
	slices.Sort(ids)

	return slices.Compact(ids)
}

func newTaskSummary(t TaskRef, units map[uint]UnitRef) TaskSummary {
	summaries := make([]UnitSummary, 0, len(t.UnitIDs))
	for _, id := range t.UnitIDs {
		u, ok := units[id]
		if !ok {
			continue
		}
		summaries = append(summaries, UnitSummary{
			ID: u.ID, CourseID: u.CourseID, UnitName: u.UnitName,
			Course: CourseSummary{
				ID: u.CourseID, LevelNumber: u.CourseLevelNumber, LevelName: u.CourseLevelName,
			},
		})
	}

	var completedAt *time.Time
	if t.CompletedAt != nil {
		local := t.CompletedAt.In(japanStandardTime)
		completedAt = &local
	}

	return TaskSummary{
		ID: t.ID, UserID: t.UserID, GoalID: t.GoalID, Title: t.Title, Content: t.Content,
		DueDate: formatDate(t.DueDate), Priority: t.Priority.String(), Status: t.Status.String(),
		CompletedAt: formatDate(completedAt), Units: summaries,
	}
}

// formatDate は、t の日付を返します。
//
// 引数:
//   - t: 日時
//
// 戻り値:
//   - *string: 日付の文字列。t が nil の場合は nil
func formatDate(t *time.Time) *string {
	if t == nil {
		return nil
	}

	s := t.Format(summaryDateLayout)

	return &s
}
