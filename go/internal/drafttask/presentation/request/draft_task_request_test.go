package request_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/presentation/request"
)

// readBody は、本文を読み、draft_task の中身を返します。
func readBody(t *testing.T, body string) (request.CreateDraftTaskBody, bool) {
	t.Helper()

	var req request.CreateDraftTaskRequest
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		t.Fatalf("Unmarshal(%s) error = %v", body, err)
	}

	return req.Body()
}

// assertUnitIDs は、unit_ids の読み方を確かめます。
func assertUnitIDs(t *testing.T) {
	for raw, want := range map[string][]uint{
		`[null,false,""," ",1,1]`: {1, 1},
		`[true,"abc",2.5]`:        {0, 0, 2},
		`[]`:                      {},
		`"1"`:                     nil,
		`[1,{}]`:                  nil,
		`[[1]]`:                   nil,
		`null`:                    nil,
	} {
		got, _ := readBody(t, `{"draft_task":{"title":"題","unit_ids":`+raw+`}}`)
		if !slices.Equal(got.UnitIDs, want) {
			t.Errorf("unit_ids=%s: %v, want %v", raw, got.UnitIDs, want)
		}
	}
}

func TestCreateDraftTaskRequest_Body(t *testing.T) {
	t.Run("全項目", func(t *testing.T) {
		got, ok := readBody(t, `{"draft_task":{"goal_id":"3","title":"題","content":10,`+
			`"priority":2.9,"due_date":"2026-12-31","memo":"","unit_ids":[1,"2"],`+
			`"status":2,"estimated_time":5}}`)

		if !ok || got.GoalID == nil || *got.GoalID != 3 || got.Title != "題" || got.Content != "10" ||
			got.Priority == nil || *got.Priority != 2 || got.DueDate != "2026-12-31" ||
			got.Memo == nil || *got.Memo != "" || !slices.Equal(got.UnitIDs, []uint{1, 2}) {
			t.Errorf("Body() = %+v, %v", got, ok)
		}
	})

	t.Run("未指定", func(t *testing.T) {
		got, ok := readBody(t, `{"draft_task":{"goal_id":null,"title":{},"priority":" ",`+
			`"due_date":[],"memo":null}}`)

		if !ok || got.GoalID != nil || got.Title != "" || got.Content != "" || got.Priority != nil ||
			got.DueDate != "" || got.Memo != nil || len(got.UnitIDs) != 0 {
			t.Errorf("Body() = %+v, %v", got, ok)
		}
	})

	t.Run("負の値", func(t *testing.T) {
		got, _ := readBody(t, `{"draft_task":{"goal_id":-3,"priority":-1,"unit_ids":[-1,"-2"]}}`)

		if got.GoalID == nil || *got.GoalID != 0 || !slices.Equal(got.UnitIDs, []uint{0, 0}) {
			t.Errorf("Body() = %+v", got)
		}
		// 優先度は負のまま渡し、許容値の検証で弾く
		if got.Priority == nil || *got.Priority != -1 {
			t.Errorf("Priority = %v, want -1", got.Priority)
		}
	})

	t.Run("単元の並び", assertUnitIDs)

	t.Run("必須のキー", func(t *testing.T) {
		for body, want := range map[string]bool{
			`{}`:                                     false,
			`{"draft_task":null}`:                    false,
			`{"draft_task":"x"}`:                     false,
			`{"draft_task":[1]}`:                     false,
			`{"draft_task":{}}`:                      false,
			`{"draft_task":{"status":1}}`:            false,
			`{"draft_task":{"title":{}}}`:            false,
			`{"draft_task":{"unit_ids":1}}`:          false,
			`{"draft_task":{"unit_ids":[{}]}}`:       false,
			`{"draft_task":{"title":null}}`:          true,
			`{"draft_task":{"unit_ids":[]}}`:         true,
			`{"draft_task":{"memo":"","x":{"a":1}}}`: true,
		} {
			if _, ok := readBody(t, body); ok != want {
				t.Errorf("%s: ok = %v, want %v", body, ok, want)
			}
		}
	})
}
