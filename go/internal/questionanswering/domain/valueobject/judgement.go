package valueobject

// Judgement は、正誤判定の結果です。
type Judgement struct {
	selectedAnswer int
	correctAnswer  int
}

// NewJudgement は、選択した番号と正解の番号から Judgement を返します。
func NewJudgement(selectedAnswer, correctAnswer int) Judgement {
	return Judgement{selectedAnswer: selectedAnswer, correctAnswer: correctAnswer}
}

// SelectedAnswer は、選択した選択肢の番号を返します。
//
// 戻り値:
//   - int: 選択した番号
func (j Judgement) SelectedAnswer() int { return j.selectedAnswer }

// CorrectAnswer は、正解の番号を返します。
//
// 戻り値:
//   - int: 正解の番号
func (j Judgement) CorrectAnswer() int { return j.correctAnswer }

// IsCorrect は、選択した番号が正解の番号と一致するかを返します。
//
// 戻り値:
//   - bool: 一致すれば真
func (j Judgement) IsCorrect() bool { return j.selectedAnswer == j.correctAnswer }
