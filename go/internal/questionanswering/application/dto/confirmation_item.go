package dto

// ConfirmationItem は、解答確認の1問分です。
// 解答履歴が無い問題では、正解を含むポインタの項目はいずれも nil です。
type ConfirmationItem struct {
	QuestionID           uint
	QuestionText         string
	CorrectAnswer        *string
	IsCorrect            *bool
	SelectedChoiceNumber *int
	Status               string
	TimeSpentSec         *int
}
