package valueobject

import (
	"errors"
	"time"
)

var errAnsweredAtZero = errors.New("解答日時が指定されていません")

// AnsweredAt は、解答した日時です。
type AnsweredAt struct {
	value time.Time
}

// NewAnsweredAt は AnsweredAt を返します。ゼロ値は受け付けません。
func NewAnsweredAt(t time.Time) (AnsweredAt, error) {
	if t.IsZero() {
		return AnsweredAt{}, errAnsweredAtZero
	}

	return AnsweredAt{value: t}, nil
}

// Value は、解答した日時を返します。
//
// 戻り値:
//   - time.Time: 解答した日時
func (a AnsweredAt) Value() time.Time { return a.value }
