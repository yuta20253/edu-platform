// Package domain は、question-answering Context の業務上のエラーを定義します。
package domain

import "errors"

// 入力の不足を表すエラーです。
var (
	ErrTaskIDRequired           = errors.New("タスクを入力してください")
	ErrUnitIDRequired           = errors.New("単元を入力してください")
	ErrQuestionIDRequired       = errors.New("問題を入力してください")
	ErrQuestionChoiceIDRequired = errors.New("選択肢を入力してください")
)

// 解答の登録・更新の対象が正しくないことを表すエラーです。
var (
	ErrInvalidTask             = errors.New("タスクが不正です")
	ErrInvalidUnit             = errors.New("単元が不正です")
	ErrInvalidQuestion         = errors.New("問題が不正です")
	ErrInvalidQuestionChoice   = errors.New("選択肢はこの問題の選択肢ではありません")
	ErrQuestionHistoryNotFound = errors.New("解答履歴が見つかりません")
)

// 対象が見つからないことを表すエラーです。
var (
	ErrTaskNotFound = errors.New("タスクが見つかりません")
	ErrUnitNotFound = errors.New("単元が見つかりません")
	ErrGoalNotFound = errors.New("目標が見つかりません")
)

// ErrInvalidCorrectAnswer は、問題の正解を整数に変換できないエラーです。
var ErrInvalidCorrectAnswer = errors.New("問題の正解が整数ではありません")

// ErrInvalidTimeSpentSec は、解答時間が範囲外のエラーです。
// 返すのは次の2つで、どちらも errors.Is でこの値に一致します。
var ErrInvalidTimeSpentSec = errors.New("解答時間が範囲外です")

// 解答時間の範囲外の向きごとのエラーです。
var (
	ErrTimeSpentSecNegative error = timeSpentSecError("解答時間は0以上の値にしてください")
	ErrTimeSpentSecTooLarge error = timeSpentSecError("解答時間は3600以下の値にしてください")
)

type timeSpentSecError string

func (e timeSpentSecError) Error() string { return string(e) }

// Is は、ErrInvalidTimeSpentSec との一致を返します。
//
// 引数:
//   - target: 比べるエラー
//
// 戻り値:
//   - bool: ErrInvalidTimeSpentSec なら真
func (e timeSpentSecError) Is(target error) bool { return target == ErrInvalidTimeSpentSec }
