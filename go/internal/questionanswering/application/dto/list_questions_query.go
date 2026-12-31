// Package dto は、question-answering Context のUseCaseの入力と出力の型を定義します。
package dto

// ListQuestionsQuery は、問題の一覧の取得の条件です。
type ListQuestionsQuery struct {
	UserID uint
	TaskID uint
	UnitID uint
}
