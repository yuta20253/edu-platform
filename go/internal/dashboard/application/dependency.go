// Package application は、dashboard Context の手続きと、他Contextへの依存を提供します。
package application

import "context"

// GoalSummaryDirectory は、目標を管理する Context への参照です。
type GoalSummaryDirectory interface {
	// FindUpcomingGoals は、利用者の目標を期限が近い順に limit 件まで返します。
	//
	// 概要:
	// 期限の昇順（同じ場合は識別子の昇順）で、紐づくタスクを含みます。削除済みは含みません。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userID: 利用者の識別子
	//   - limit: 取得する件数の上限
	//
	// 戻り値:
	//   - []GoalSummary: 目標の一覧
	//   - error: 失敗の内容
	FindUpcomingGoals(ctx context.Context, userID uint, limit int) ([]GoalSummary, error)
}

// TodayAnswerCountDirectory は、問題の解答を管理する Context への参照です。
type TodayAnswerCountDirectory interface {
	// FindTodayAnswerCount は、利用者の当日の解答件数を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userID: 利用者の識別子
	//
	// 戻り値:
	//   - int: 当日の解答件数
	//   - error: 失敗の内容
	FindTodayAnswerCount(ctx context.Context, userID uint) (int, error)
}

// GoalSummary は、目標です。状態と日付は文字列で、未設定の Description と DueDate は nil です。
type GoalSummary struct {
	ID          uint
	Title       string
	Description *string
	Status      string
	DueDate     *string
	Tasks       []TaskSummary
}

// TaskSummary は、目標に紐づくタスクです。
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

// DashboardData は、ダッシュボードに表示する情報です。
type DashboardData struct {
	Goals            []GoalSummary
	TodayAnswerCount int
}
