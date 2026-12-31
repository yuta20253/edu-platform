package dto

// AnswerResult は、解答の登録・更新の判定の結果です。
type AnswerResult struct {
	SelectedAnswer int
	CorrectAnswer  int
	IsCorrect      bool
}
