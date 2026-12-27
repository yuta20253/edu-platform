package request

import (
	"bytes"
	"encoding/json"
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

// Body は goal キーの中身を返します。必須パラメータが無い扱いの場合は false です。
func (r CreateGoalRequest) Body() (CreateGoalBody, bool) {
	title, description, dueDate, ok := readGoal(r.Goal)

	return CreateGoalBody{Title: title, Description: description, DueDate: dueDate}, ok
}

// Body は goal キーの中身を返します。必須パラメータが無い扱いの場合は false です。
func (r UpdateGoalRequest) Body() (UpdateGoalBody, bool) {
	title, description, dueDate, ok := readGoal(r.Goal)

	return UpdateGoalBody{Title: title, Description: description, DueDate: dueDate}, ok
}

// readGoal は goal キーの中身を読みます。goal がオブジェクトでないか、
// 項目のいずれもスカラー値（null を含む）で持たない場合は false です（Rails の params.expect と同じ）。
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
