package request_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation/request"
)

// bindBoth は、本文を作成と更新のリクエストの両方に読み込み、項目を取り出します。
func bindBoth(t *testing.T, body string) (request.CreateGoalBody, bool) {
	t.Helper()

	var create request.CreateGoalRequest
	var update request.UpdateGoalRequest
	for _, v := range []any{&create, &update} {
		if err := json.Unmarshal([]byte(body), v); err != nil {
			t.Fatalf("Unmarshal(%s) error = %v", body, err)
		}
	}

	created, createOK := create.Body()
	updated, updateOK := update.Body()
	if createOK != updateOK || show(created.Title.Ptr()) != show(updated.Title.Ptr()) ||
		show(created.Description.Ptr()) != show(updated.Description.Ptr()) ||
		show(created.DueDate.Ptr()) != show(updated.DueDate.Ptr()) {
		t.Errorf("作成と更新で結果が違います: %v・%v", createOK, updateOK)
	}

	return created, createOK
}

func TestGoalRequest_Bind(t *testing.T) {
	t.Run("titleがnullは通る", func(t *testing.T) {
		body, ok := bindBoth(t, `{"goal":{"title":null}}`)

		if !ok || body.Title.Ptr() != nil || body.Description.Ptr() != nil || body.DueDate.Ptr() != nil {
			t.Errorf("Body() = %+v, %v, want すべて未指定, true", body, ok)
		}
	})

	t.Run("必須パラメータの欠落", func(t *testing.T) {
		for _, raw := range []string{
			`{}`, `{"goal":null}`, `{"goal":{}}`, `{"goal":"x"}`, `{"goal":1}`, `{"goal":[]}`,
			`{"goal":[{"title":"a"}]}`, `{"goal":{"status":"completed"}}`,
			`{"goal":{"title":{},"due_date":[]}}`, `{"goal":{"Title":"a"}}`,
			`{"title":"a","due_date":"2026-12-27"}`,
		} {
			if _, ok := bindBoth(t, raw); ok {
				t.Errorf("Body(%s) ok = true, want false", raw)
			}
		}
	})

	t.Run("項目を読む", func(t *testing.T) {
		body, ok := bindBoth(t,
			`{"goal":{"title":"目標","description":1,"due_date":"2026-12-27","status":"completed"}}`)

		got := []string{
			show(body.Title.Ptr()), show(body.Description.Ptr()), show(body.DueDate.Ptr()),
		}
		if !ok || got[0] != "目標" || got[1] != "1" || got[2] != "2026-12-27" {
			t.Errorf("Body() = %v, %v", got, ok)
		}
	})

	t.Run("スカラーが1つあれば通り他の形は未指定", func(t *testing.T) {
		body, ok := bindBoth(t, `{"goal":{"title":{"a":1},"description":"説明"}}`)

		if !ok || body.Title.Ptr() != nil || show(body.Description.Ptr()) != "説明" {
			t.Errorf("Body() = %+v, %v", body, ok)
		}
	})
}

func TestParseCount(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want int
	}{
		{name: "数字", raw: "12", want: 12},
		{name: "先頭の空白", raw: " \t\n\v\f\r12", want: 12},
		{name: "先頭の+", raw: "+3", want: 3},
		{name: "空白の後の+", raw: " +3", want: 3},
		{name: "後ろに文字が続く", raw: "3abc", want: 3},
		{name: "小数", raw: "1.5", want: 1},
		{name: "0", raw: "0", want: 0},
		{name: "負の値", raw: "-1", want: 0},
		{name: "数値以外", raw: "abc", want: 0},
		{name: "空", raw: "", want: 0},
		{name: "+が2つ", raw: "++1", want: 0},
		{name: "桁あふれ", raw: "99999999999999999999", want: math.MaxInt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := request.ParseCount(tt.raw); got != tt.want {
				t.Errorf("ParseCount(%q) = %d, want %d", tt.raw, got, tt.want)
			}
		})
	}
}
