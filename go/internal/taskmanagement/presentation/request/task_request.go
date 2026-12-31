package request

import (
	"bytes"
	"encoding/json"
)

// ListTasksQuery は、GET /api/v1/student/tasks のクエリです。
type ListTasksQuery struct {
	Status  string `form:"status"`
	Page    string `form:"page"`
	PerPage string `form:"per_page"`
}

// CreateTaskRequest は、POST /api/v1/student/tasks のリクエストボディです。
// task が無いか、オブジェクトでないか、受け付ける項目が1つも無い場合、Task は nil です。
type CreateTaskRequest struct {
	Task *CreateTaskBody `json:"task"`
}

// UpdateTaskRequest は、PATCH /api/v1/student/tasks/:id のリクエストボディです。
// Task が nil になる条件は CreateTaskRequest と同じです。
type UpdateTaskRequest struct {
	Task *UpdateTaskBody `json:"task"`
}

// CreateTaskBody は、作成のリクエストの task キーの中身です。
type CreateTaskBody struct {
	GoalID   LooseUint     `json:"goal_id"`
	Title    LooseString   `json:"title"`
	Content  LooseString   `json:"content"`
	Priority LooseString   `json:"priority"`
	DueDate  LooseString   `json:"due_date"`
	Memo     *LooseString  `json:"memo"`
	UnitIDs  LooseUintList `json:"unit_ids"`
}

// UpdateTaskBody は、更新のリクエストの task キーの中身です。
type UpdateTaskBody struct {
	Title    LooseString  `json:"title"`
	Content  LooseString  `json:"content"`
	Priority LooseString  `json:"priority"`
	DueDate  LooseString  `json:"due_date"`
	Memo     *LooseString `json:"memo"`
	// UnitIDs は、渡されたかどうかを区別します。
	UnitIDs *LooseUintList `json:"unit_ids"`
}

// UnmarshalJSON は、本文を読み込みます。
func (r *CreateTaskRequest) UnmarshalJSON(data []byte) error {
	body, err := readTask[CreateTaskBody](data,
		"goal_id", "title", "content", "priority", "due_date", "memo")
	r.Task = body

	return err
}

// UnmarshalJSON は、本文を読み込みます。
func (r *UpdateTaskRequest) UnmarshalJSON(data []byte) error {
	body, err := readTask[UpdateTaskBody](data,
		"title", "content", "priority", "due_date", "memo")
	r.Task = body

	return err
}

// readTask は、task キーの中身を読みます。
//
// 概要:
// scalarKeys はスカラー値（null を含む）で、unit_ids はスカラー値の配列で持つ場合に、
// 受け付ける項目があるとみなします。
//
// 引数:
//   - data: 本文
//   - scalarKeys: スカラー値で受け付けるキー
//
// 戻り値:
//   - *T: 読み取った中身。受け付ける項目が無ければ nil
//   - error: 失敗の内容
func readTask[T any](data []byte, scalarKeys ...string) (*T, error) {
	var top struct {
		Task json.RawMessage `json:"task"`
	}
	if err := json.Unmarshal(data, &top); err != nil {
		return nil, err
	}

	var fields map[string]json.RawMessage
	// オブジェクトでない値は読み取れず、項目が無い扱いになる
	if err := json.Unmarshal(top.Task, &fields); err != nil || !hasTaskField(fields, scalarKeys) {
		return nil, nil //nolint:nilerr,nilnil // 項目が無い扱いは、エラーではなく nil で表す
	}

	body := new(T)
	if err := json.Unmarshal(top.Task, body); err != nil {
		return nil, err
	}

	return body, nil
}

func hasTaskField(fields map[string]json.RawMessage, scalarKeys []string) bool {
	for _, key := range scalarKeys {
		value := bytes.TrimSpace(fields[key])
		if len(value) > 0 && value[0] != '{' && value[0] != '[' {
			return true
		}
	}

	var unitIDs LooseUintList
	// キーが無い場合は読み取りに失敗し、渡されていないままになる
	_ = unitIDs.UnmarshalJSON(fields["unit_ids"])

	return unitIDs.Provided()
}
