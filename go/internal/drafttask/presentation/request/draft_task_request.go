package request

import (
	"bytes"
	"encoding/json"
)

// CreateDraftTaskRequest は、POST /api/v1/student/draft_tasks のリクエストボディです。
type CreateDraftTaskRequest struct {
	DraftTask json.RawMessage `json:"draft_task"`
}

// CreateDraftTaskBody は、作成のリクエストの draft_task キーの中身です。
type CreateDraftTaskBody struct {
	GoalID   *uint
	Title    string
	Content  string
	Priority *int
	DueDate  string
	Memo     *string
	// UnitIDs は、重複を残します。
	UnitIDs []uint
}

// draftTaskFields は、draft_task の受け付ける項目を読み取った値です。
type draftTaskFields struct {
	goalID, priority              LooseInt
	title, content, dueDate, memo LooseString
	unitIDs                       []uint
}

// Body は、draft_task キーの中身を返します。
//
// 概要:
// draft_task がオブジェクトでないか、受け付ける項目を1つも持たない場合は false です
// （Rails の params.expect と同じ）。
//
// 戻り値:
//   - CreateDraftTaskBody: 作成の入力
//   - bool: 読み取れたら真
func (r CreateDraftTaskRequest) Body() (CreateDraftTaskBody, bool) {
	var raw map[string]json.RawMessage
	// オブジェクトでない値は読み取れず、項目が無い扱いになる
	if err := json.Unmarshal(r.DraftTask, &raw); err != nil {
		return CreateDraftTaskBody{}, false
	}

	var fields draftTaskFields
	found := false
	for key, dst := range map[string]json.Unmarshaler{
		"goal_id": &fields.goalID, "priority": &fields.priority,
		"title": &fields.title, "content": &fields.content,
		"due_date": &fields.dueDate, "memo": &fields.memo,
	} {
		value := raw[key]
		if !isScalar(value) {
			continue
		}
		// 読み取り済みの JSON のスカラー値のため、通常は失敗しない
		if err := dst.UnmarshalJSON(value); err != nil {
			return CreateDraftTaskBody{}, false
		}
		found = true
	}

	unitIDs, ok := readUnitIDs(raw["unit_ids"])
	fields.unitIDs = unitIDs

	return fields.body(), found || ok
}

func (f draftTaskFields) body() CreateDraftTaskBody {
	body := CreateDraftTaskBody{
		Title: valueOf(f.title), Content: valueOf(f.content), DueDate: valueOf(f.dueDate),
		Priority: f.priority.Ptr(), Memo: f.memo.Ptr(), UnitIDs: f.unitIDs,
	}
	if n := f.goalID.Ptr(); n != nil {
		id := toID(*n)
		body.GoalID = &id
	}

	return body
}

// readUnitIDs は、unit_ids を読みます。
//
// 概要:
// 要素がすべてスカラー値の配列でない場合は false です。null・false・空白だけの文字列は除きます。
//
// 引数:
//   - raw: unit_ids の値
//
// 戻り値:
//   - []uint: 単元の識別子の並び
//   - bool: 読み取れたら真
func readUnitIDs(raw json.RawMessage) ([]uint, bool) {
	var items []json.RawMessage
	// 配列でない値は読み取れない
	if err := json.Unmarshal(raw, &items); err != nil || items == nil {
		return nil, false
	}

	ids := make([]uint, 0, len(items))
	for _, item := range items {
		if !isScalar(item) {
			return nil, false
		}
		var n LooseInt
		if err := n.UnmarshalJSON(item); err != nil {
			return nil, false
		}
		if n.Ptr() == nil || string(item) == "false" {
			continue
		}
		// true は識別子にせず、どの行にも一致しない0にする
		if string(item) == "true" {
			ids = append(ids, 0)

			continue
		}
		ids = append(ids, toID(*n.Ptr()))
	}

	return ids, true
}

// isScalar は、value がオブジェクトと配列のどちらでもない値（null を含む）かを返します。
//
// 引数:
//   - value: JSON の値
//
// 戻り値:
//   - bool: どちらでもなければ真
func isScalar(value json.RawMessage) bool {
	value = bytes.TrimSpace(value)

	return len(value) > 0 && value[0] != '{' && value[0] != '['
}

// toID は、整数を識別子にします。
//
// 概要:
// 負の値はどの行にも一致しない0です。
//
// 引数:
//   - n: 整数
//
// 戻り値:
//   - uint: 識別子
func toID(n int) uint {
	return uint(max(n, 0))
}

func valueOf(s LooseString) string {
	if p := s.Ptr(); p != nil {
		return *p
	}

	return ""
}
