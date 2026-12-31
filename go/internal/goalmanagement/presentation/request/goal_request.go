package request

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

// CreateGoalRequest は、POST /api/v1/student/goals のリクエストボディです。
type CreateGoalRequest struct {
	Goal json.RawMessage `json:"goal"`
}

// UpdateGoalRequest は、PATCH /api/v1/student/goals/:id のリクエストボディです。
type UpdateGoalRequest struct {
	Goal json.RawMessage `json:"goal"`
}

// CreateGoalBody は、作成のリクエストの goal キーの中身です。
type CreateGoalBody struct {
	Title       LooseString
	Description LooseString
	DueDate     LooseString
}

// UpdateGoalBody は、更新のリクエストの goal キーの中身です。
type UpdateGoalBody struct {
	Title       LooseString
	Description LooseString
	DueDate     LooseString
}

// Body は、goal キーの中身を返します。
//
// 戻り値:
//   - CreateGoalBody: 作成の入力
//   - bool: 必須パラメータが無い扱いの場合は偽
func (r CreateGoalRequest) Body() (CreateGoalBody, bool) {
	title, description, dueDate, ok := readGoal(r.Goal)

	return CreateGoalBody{Title: title, Description: description, DueDate: dueDate}, ok
}

// Body は、goal キーの中身を返します。
//
// 戻り値:
//   - UpdateGoalBody: 更新の入力
//   - bool: 必須パラメータが無い扱いの場合は偽
func (r UpdateGoalRequest) Body() (UpdateGoalBody, bool) {
	title, description, dueDate, ok := readGoal(r.Goal)

	return UpdateGoalBody{Title: title, Description: description, DueDate: dueDate}, ok
}

// readGoal は、goal キーの中身を読みます。
//
// 概要:
// goal がオブジェクトでないか、項目のいずれもスカラー値（null を含む）で持たない場合は false です
// （Rails の params.expect と同じ）。
//
// 引数:
//   - raw: goal キーの値
//
// 戻り値:
//   - LooseString: タイトル
//   - LooseString: 説明
//   - LooseString: 期限日
//   - bool: 読み取れたら真
func readGoal(raw json.RawMessage) (title, description, dueDate LooseString, ok bool) {
	var fields map[string]json.RawMessage
	// オブジェクトでない値は読み取れず、fields は空になる
	if err := json.Unmarshal(raw, &fields); err != nil {
		return title, description, dueDate, false
	}

	for _, item := range []struct {
		key string
		dst *LooseString
	}{
		{key: "title", dst: &title},
		{key: "description", dst: &description},
		{key: "due_date", dst: &dueDate},
	} {
		value := bytes.TrimSpace(fields[item.key])
		if len(value) == 0 || value[0] == '{' || value[0] == '[' {
			continue
		}
		if err := item.dst.UnmarshalJSON(value); err != nil {
			return title, description, dueDate, false
		}
		ok = true
	}

	return title, description, dueDate, ok
}

// ParseCount は、page・per_page の文字列を件数として解釈します。
//
// 概要:
// 読み方は ParseID と同じです。int に収まらない値は最大値にします。
//
// 引数:
//   - raw: page・per_page の文字列
//
// 戻り値:
//   - int: 件数。解釈できない値と0以下は0
func ParseCount(raw string) int {
	s := strings.TrimPrefix(strings.TrimLeft(raw, " \t\n\v\f\r"), "+")
	digits := leadingDigits(s)
	if digits == "" {
		return 0
	}

	// digits は数字だけのため、Atoi の失敗は桁あふれで、そのとき n は最大値になる
	n, _ := strconv.Atoi(digits)

	return n
}
