package handler_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

const (
	createdBody = `{"message":"タスクが作成されました。"}`
	updatedBody = `{"message":"タスクが更新されました。"}`

	msgUnit     = "単元に不正な値が含まれています"
	msgPriority = "優先度を入力してください"
	msgNoGoal   = "目標を入力してください"
	msgTitle    = "タイトルを入力してください"
	msgLong     = "タイトルは100文字以内で入力してください"
	msgContent  = "内容を入力してください"
	msgDueDate  = "期限を入力してください"
	msgOwner    = "目標が不正です"
	msgBadDate  = "期限は正しい日付を入力してください"
	msgAfter    = "期限は目標の期限以前にしてください"
	msgStarted  = "単元のうち学習開始済みのものは削除できません"
)

// input は、task の項目を組み立てます。値が空文字列の項目は送りません。値は JSON の字面です。
type input map[string]string

func (in input) body() string {
	fields := []string{}
	for k, v := range in {
		if v != "" {
			fields = append(fields, fmt.Sprintf("%q:%s", k, v))
		}
	}

	return `{"task":{` + strings.Join(fields, ",") + `}}`
}

// valid は、妥当な入力を返します。over の項目で上書きします。
func valid(over input) input {
	in := input{
		"title": `"件名"`, "content": `"本文"`, "priority": `"high"`, "due_date": `"2026-12-20"`,
	}
	for k, v := range over {
		in[k] = v
	}

	return in
}

func (e *env) create(over input) *httptest.ResponseRecorder {
	in := valid(input{"goal_id": fmt.Sprint(e.goalID)})
	for k, v := range over {
		in[k] = v
	}

	return e.request(http.MethodPost, tasksPath, in.body())
}

func (e *env) update(id uint, over input) *httptest.ResponseRecorder {
	return e.request(http.MethodPatch, taskPath(id), valid(over).body())
}

func requireErrors(t *testing.T, w *httptest.ResponseRecorder, messages ...string) {
	t.Helper()

	body := `{"errors":["` + strings.Join(messages, `","`) + `"]}`
	requireResponse(t, w, http.StatusUnprocessableEntity, body)
}

// taskRow は、tasks の行を DB の値のまま読んだものです。
type taskRow struct {
	ID            uint
	GoalID        uint
	Title         string
	Content       string
	Priority      int
	DueDate       string
	EstimatedTime *int
	Status        int
	Memo          *string
	CompletedAt   *time.Time
}

// rows は、ログイン中の生徒のタスクを識別子の順に返します。
func (e *env) rows() []taskRow {
	e.t.Helper()

	var rows []taskRow
	err := e.db.Raw("SELECT id, goal_id, title, content, priority,"+
		" DATE_FORMAT(due_date, '%Y-%m-%d') AS due_date, estimated_time, status, memo,"+
		" completed_at FROM tasks WHERE user_id = ? ORDER BY id", e.userID).Scan(&rows).Error
	if err != nil {
		e.t.Fatalf("タスクの行の取得に失敗しました: %v", err)
	}

	return rows
}

func (e *env) row(id uint) taskRow {
	e.t.Helper()

	for _, r := range e.rows() {
		if r.ID == id {
			return r
		}
	}
	e.t.Fatalf("タスク %d がありません", id)

	return taskRow{}
}

func (e *env) links(taskID uint) []uint {
	e.t.Helper()

	ids := []uint{}
	err := e.db.Raw("SELECT unit_id FROM task_units WHERE task_id = ? ORDER BY unit_id", taskID).
		Scan(&ids).Error
	if err != nil {
		e.t.Fatalf("紐づけの取得に失敗しました: %v", err)
	}

	return ids
}

func goalDueDate(day int) *time.Time {
	d := time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)

	return &d
}

func requireStatus(t *testing.T, w *httptest.ResponseRecorder, status int) {
	t.Helper()

	if w.Code != status {
		t.Errorf("status = %d, body = %s, want %d", w.Code, w.Body.String(), status)
	}
}

func TestTaskHandler_CreateTask(t *testing.T) {
	t.Run("読めない本文", assertCreateMalformed)
	t.Run("201", assertCreateTask)
	t.Run("statusと見積時間", assertCreateDefaults)
	t.Run("必須項目", assertCreateRequired)
	t.Run("複数の失敗", assertCreateMultipleErrors)
	t.Run("他の生徒の目標", func(t *testing.T) {
		e := newEnv(t)
		e.goals.owned = false
		requireErrors(t, e.create(nil), msgOwner)
	})
	t.Run("存在しない単元", func(t *testing.T) {
		e := newEnv(t)
		e.units.missing = true
		requireErrors(t, e.create(input{"unit_ids": `[999]`}), msgUnit)
	})
	t.Run("重複する単元", func(t *testing.T) {
		e := newEnv(t)
		unit := e.unit(0)
		requireErrors(t, e.create(input{"unit_ids": fmt.Sprintf(`[%d,"%d"]`, unit, unit)}),
			msgUnit)
	})
	t.Run("目標の期限", assertCreateGoalDueDate)
	t.Run("未定義の優先度", func(t *testing.T) {
		e := newEnv(t)
		for _, priority := range []string{`9`, `0`, `"urgent"`} {
			requireErrors(t, e.create(input{"priority": priority}), msgPriority)
		}
	})
	t.Run("長いタイトル", func(t *testing.T) {
		e := newEnv(t)
		long := `"` + strings.Repeat("あ", 101) + `"`
		requireErrors(t, e.create(input{"title": long}), msgLong)
	})
	t.Run("taskの形と型", assertCreateShapes)
	t.Run("メッセージの順序", assertCreateMessageOrder)
	t.Run("紐づけの失敗で巻き戻る", assertCreateRollsBack)
	t.Run("依存の失敗", assertCreateDependencyFailures)
	t.Run("未認証", func(t *testing.T) {
		e := newEnv(t)
		id := e.task(e.userID, nil)
		e.userID = 0
		requireStatus(t, e.create(nil), http.StatusUnauthorized)
		requireStatus(t, e.update(id, nil), http.StatusUnauthorized)
	})
}

func assertCreateMalformed(t *testing.T) {
	e := newEnv(t)
	id := e.task(e.userID, nil)

	for _, r := range []struct{ method, path string }{
		{http.MethodPost, tasksPath}, {http.MethodPatch, taskPath(id)},
	} {
		requireResponse(t, e.request(r.method, r.path, `{"task":`), http.StatusBadRequest,
			`{"errors":["リクエストの形式が正しくありません"]}`)
	}
}

func assertCreateTask(t *testing.T) {
	e := newEnv(t)
	unit1, unit2 := e.unit(0), e.unit(0)

	w := e.create(input{
		"memo": `"メモ"`, "unit_ids": fmt.Sprintf(`[%d,"%d",""]`, unit1, unit2),
	})
	requireResponse(t, w, http.StatusCreated, createdBody)
	// 所有の確認と期限日の取得の2回
	call := goalCall{goalID: e.goalID, userID: e.userID}
	requireGoalCalls(t, e, call, call)

	rows := e.rows()
	if len(rows) != 1 {
		t.Fatalf("タスク = %+v", rows)
	}
	got := rows[0]
	if got.GoalID != e.goalID || got.Title != "件名" || got.Content != "本文" ||
		got.Priority != 4 || got.DueDate != "2026-12-20" || got.Memo == nil || *got.Memo != "メモ" {
		t.Errorf("行 = %+v", got)
	}
	if links := e.links(got.ID); !slices.Equal(links, []uint{unit1, unit2}) {
		t.Errorf("紐づけ = %v", links)
	}
}

func assertCreateDefaults(t *testing.T) {
	e := newEnv(t)
	requireStatus(t, e.create(input{
		"status": `2`, "estimated_time": `60`, "completed_at": `"2026-01-01"`,
	}), http.StatusCreated)

	rows := e.rows()
	if len(rows) != 1 || rows[0].Status != 0 || rows[0].EstimatedTime == nil ||
		*rows[0].EstimatedTime != 0 || rows[0].CompletedAt != nil || rows[0].Memo != nil {
		t.Errorf("タスク = %+v", rows)
	}
}

func assertCreateRequired(t *testing.T) {
	e := newEnv(t)
	w := e.request(http.MethodPost, tasksPath, `{"task":{"title":""}}`)

	requireErrors(t, w, msgPriority, msgNoGoal, msgTitle, msgContent, msgDueDate, msgOwner)
}

func assertCreateMultipleErrors(t *testing.T) {
	db := openTaskDB(t)
	e := newEnvOn(t, testdb.Begin(t, db))
	e.userID = e.student()
	e.units.missing, e.goals.owned = true, false
	called := e.watchReferences(db)

	w := e.create(input{"goal_id": `1`, "title": `""`, "unit_ids": `[999]`})

	requireErrors(t, w, msgUnit, msgTitle, msgOwner)
	if rows := e.rows(); len(rows) != 0 {
		t.Errorf("永続化されています: %+v", rows)
	}

	// 成功する作成と更新で、すべての参照がトランザクションの外であることを確かめる
	clear(called)
	e.units.missing, e.goals.owned = false, true
	e.goalID = e.goal(e.userID)
	ids := input{"unit_ids": fmt.Sprintf(`[%d]`, e.unit(0))}
	requireStatus(t, e.create(ids), http.StatusCreated)
	requireStatus(t, e.update(e.rows()[0].ID, ids), http.StatusOK)

	for _, method := range []string{
		"IsOwnedByUser", "FindDueDate", "ExistsAll", "FindStartedUnitIDsByTaskID",
	} {
		if !called[method] {
			t.Errorf("%s が呼ばれていません", method)
		}
	}
}

// watchReferences は、他Contextの参照がトランザクションの中で呼ばれたら失敗にします。
// 返す集合には、呼ばれた操作の名前が入ります。
func (e *env) watchReferences(db *gorm.DB) map[string]bool {
	called := map[string]bool{}
	watch := func(ctx context.Context, method string) {
		called[method] = true
		if _, ok := gormtx.DBFromContext(ctx, db).Statement.ConnPool.(gorm.TxCommitter); ok {
			e.t.Errorf("%s がトランザクションの中で呼ばれています", method)
		}
	}
	e.goals.onCall, e.units.onCall, e.started.onCall = watch, watch, watch

	return called
}

func assertCreateGoalDueDate(t *testing.T) {
	e := newEnv(t)
	e.goals.dueDate = goalDueDate(19)
	requireErrors(t, e.create(nil), msgAfter)

	e.goals.dueDate = goalDueDate(20)
	requireStatus(t, e.create(nil), http.StatusCreated)

	e.goals.dueDate = nil
	requireStatus(t, e.create(nil), http.StatusCreated)

	e.goals.dueDate = goalDueDate(1)
	requireErrors(t, e.create(input{"due_date": `"2026-02-30"`}), msgBadDate)
}

func assertCreateShapes(t *testing.T) {
	e := newEnv(t)
	for _, body := range []string{
		``, `[]`, `"x"`, `{}`, `{"task":null}`, `{"task":{}}`, `{"task":"x"}`,
	} {
		requireResponse(t, e.request(http.MethodPost, tasksPath, body), http.StatusBadRequest,
			`{"errors":["必須パラメータ「task」がありません"]}`)
	}

	w := e.request(http.MethodPost, tasksPath, `{"task":{"title":null}}`)
	requireStatus(t, w, http.StatusUnprocessableEntity)

	e.goals.calls = nil
	requireErrors(t, e.create(input{"goal_id": `null`}), msgNoGoal, msgOwner)
	if len(e.goals.calls) != 0 {
		t.Errorf("goal_id が無いのに目標を問い合わせています: %v", e.goals.calls)
	}

	requireStatus(t, e.create(input{"priority": `3`}), http.StatusCreated)

	unit := e.unit(0)
	requireErrors(t, e.create(input{"unit_ids": fmt.Sprintf(`[%d,%d]`, unit, unit)}), msgUnit)
	for _, ids := range []string{`["1abc"]`, `[-1]`, `["abc"]`} {
		requireErrors(t, e.create(input{"unit_ids": ids}), msgUnit)
	}
}

func assertCreateMessageOrder(t *testing.T) {
	e := newEnv(t)
	e.units.missing, e.goals.owned = true, false
	long := `"` + strings.Repeat("a", 101) + `"`

	requireErrors(t, e.create(input{
		"unit_ids": `[999]`, "priority": `"urgent"`, "title": long, "content": `" "`,
		"due_date": `"x"`,
	}), msgUnit, msgPriority, msgLong, msgContent, msgOwner, msgBadDate)

	e.units.missing = false
	requireErrors(t, e.create(input{"due_date": `""`, "goal_id": `null`, "title": `""`}),
		msgNoGoal, msgTitle, msgDueDate, msgOwner)
}

func assertCreateRollsBack(t *testing.T) {
	e := newEnv(t)

	// fakeUnits は存在すると答えるが、DB には無いため、紐づけが外部キーで失敗する
	requireStatus(t, e.create(input{"unit_ids": `[999999999]`}), http.StatusInternalServerError)

	if rows := e.rows(); len(rows) != 0 {
		t.Errorf("タスクが残っています: %+v", rows)
	}
}

func assertCreateDependencyFailures(t *testing.T) {
	failure := errors.New("失敗")
	for name, setup := range map[string]func(e *env){
		"目標の所有": func(e *env) { e.goals.err = failure },
		"目標の期限": func(e *env) { e.goals.dueErr = failure },
		"単元":    func(e *env) { e.units.err = failure },
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			id := e.task(e.userID, nil)
			setup(e)

			requireStatus(t, e.create(input{"unit_ids": `[1]`}), http.StatusInternalServerError)
			if name != "目標の所有" {
				requireStatus(t, e.update(id, input{"unit_ids": `[]`, "due_date": `"2026-12-01"`}),
					http.StatusInternalServerError)
			}
		})
	}
}

func TestTaskHandler_UpdateTask(t *testing.T) {
	t.Run("idの解釈", assertUpdateID)
	t.Run("200", assertUpdateTask)
	t.Run("goal_idとstatusは不変", assertUpdateKeepsGoalAndStatus)
	t.Run("unit_idsなし", func(t *testing.T) { assertUpdateKeepsLinks(t, "") })
	t.Run("unit_idsが配列でない", func(t *testing.T) {
		for _, ids := range []string{`"1"`, `null`, `[{}]`} {
			assertUpdateKeepsLinks(t, ids)
		}
	})
	t.Run("unit_idsが空配列", assertUpdateRemovesAllLinks)
	t.Run("数値でない単元", func(t *testing.T) {
		e := newEnv(t)
		id := e.task(e.userID, nil)
		for _, ids := range []string{`["abc"]`, `["1abc"]`, `[-1]`} {
			requireErrors(t, e.update(id, input{"unit_ids": ids}), msgUnit)
		}
	})
	t.Run("404", func(t *testing.T) {
		e := newEnv(t)
		other := e.task(e.student(), nil)
		for _, id := range []uint{0, other} {
			requireResponse(t, e.update(id, nil), http.StatusNotFound,
				`{"errors":["タスクが見つかりません"]}`)
		}
	})
	t.Run("開始済みの単元", assertUpdateStartedUnit)
	t.Run("複数の失敗", assertUpdateMultipleErrors)
	t.Run("目標の期限", assertUpdateGoalDueDate)
	t.Run("taskが無い", func(t *testing.T) {
		e := newEnv(t)
		id := e.task(e.userID, nil)
		requireResponse(t, e.request(http.MethodPatch, taskPath(id), `{"task":{"goal_id":1}}`),
			http.StatusBadRequest, `{"errors":["必須パラメータ「task」がありません"]}`)
	})
	t.Run("紐づけの失敗で巻き戻る", assertUpdateRollsBack)
	t.Run("状態が範囲外の行は500", func(t *testing.T) {
		e := newEnv(t)
		id := e.task(e.userID, map[string]any{"status": 9})
		requireStatus(t, e.update(id, nil), http.StatusInternalServerError)
	})
	t.Run("解答の参照の失敗", func(t *testing.T) {
		e := newEnv(t)
		id := e.task(e.userID, nil)
		e.started.err = errors.New("失敗")
		requireStatus(t, e.update(id, input{"unit_ids": `[]`}), http.StatusInternalServerError)
	})
}

func assertUpdateRemovesAllLinks(t *testing.T) {
	e := newEnv(t)
	id := e.task(e.userID, nil)
	e.unit(id)

	requireResponse(t, e.update(id, input{"unit_ids": `[]`}), http.StatusOK, updatedBody)
	if links := e.links(id); len(links) != 0 {
		t.Errorf("紐づけ = %v, want 空", links)
	}
}

func assertUpdateStartedUnit(t *testing.T) {
	e := newEnv(t)
	id := e.task(e.userID, nil)
	started := e.unit(id)
	e.started.ids = []uint{started}

	requireErrors(t, e.update(id, input{"unit_ids": `[]`}), msgStarted)
	if links := e.links(id); !slices.Equal(links, []uint{started}) {
		t.Errorf("紐づけ = %v", links)
	}
	requireStartedCall(t, e, id)
}

func assertUpdateRollsBack(t *testing.T) {
	e := newEnv(t)
	id := e.task(e.userID, nil)

	requireStatus(t, e.update(id, input{"unit_ids": `[999999999]`}),
		http.StatusInternalServerError)
	if got := e.row(id); got.Title != "タスク" {
		t.Errorf("更新が残っています: %+v", got)
	}
}

func assertUpdateID(t *testing.T) {
	e := newEnv(t)
	id := e.task(e.userID, nil)
	other := e.task(e.student(), nil)

	requireStatus(t, e.request(http.MethodPatch, tasksPath+"/abc", valid(nil).body()),
		http.StatusNotFound)
	requireStatus(t, e.request(http.MethodPatch, taskPath(id)+"abc", valid(nil).body()),
		http.StatusOK)
	for _, body := range []string{`{`, `{}`, `{"task":{"title":""}}`} {
		requireStatus(t, e.request(http.MethodPatch, taskPath(other), body), http.StatusNotFound)
	}
}

func assertUpdateTask(t *testing.T) {
	e := newEnv(t)
	id := e.task(e.userID, map[string]any{"memo": "前"})
	keep, drop, add := e.unit(id), e.unit(id), e.unit(0)

	w := e.update(id, input{"unit_ids": fmt.Sprintf(`[%d,%d]`, keep, add)})

	requireResponse(t, w, http.StatusOK, updatedBody)
	got := e.row(id)
	if got.Title != "件名" || got.Content != "本文" || got.Priority != 4 ||
		got.DueDate != "2026-12-20" || got.Memo != nil {
		t.Errorf("行 = %+v", got)
	}
	if links := e.links(id); !slices.Equal(links, []uint{keep, add}) {
		t.Errorf("紐づけ = %v（%d は外れる）", links, drop)
	}
}

func assertUpdateKeepsGoalAndStatus(t *testing.T) {
	e := newEnv(t)
	completedAt := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	id := e.task(e.userID, map[string]any{"status": 2, "completed_at": completedAt})
	other := e.goal(e.userID)

	requireStatus(t, e.update(id, input{
		"goal_id": fmt.Sprint(other), "status": `0`,
	}), http.StatusOK)

	got := e.row(id)
	if got.GoalID != e.goalID || got.Status != 2 || got.CompletedAt == nil ||
		!got.CompletedAt.Equal(completedAt) {
		t.Errorf("行 = %+v", got)
	}
}

// assertUpdateKeepsLinks は、unit_ids に ids を送っても紐づけが変わらないことを確かめます。
func assertUpdateKeepsLinks(t *testing.T, ids string) {
	t.Helper()

	e := newEnv(t)
	id := e.task(e.userID, nil)
	unit := e.unit(id)
	e.started.ids = []uint{unit}

	requireResponse(t, e.update(id, input{"unit_ids": ids}), http.StatusOK, updatedBody)
	if links := e.links(id); !slices.Equal(links, []uint{unit}) {
		t.Errorf("%s: 紐づけ = %v", ids, links)
	}
}

func assertUpdateMultipleErrors(t *testing.T) {
	e := newEnv(t)
	id := e.task(e.userID, nil)
	e.started.ids = []uint{e.unit(id)}
	e.units.missing = true
	e.goals.dueDate = goalDueDate(1)

	requireErrors(t, e.update(id, input{
		"unit_ids": `[]`, "priority": `9`, "title": `""`, "content": `""`,
	}), msgUnit, msgPriority, msgTitle, msgContent, msgStarted, msgAfter)

	requireErrors(t, e.update(id, input{"unit_ids": `[]`, "title": `""`, "due_date": `"x"`}),
		msgUnit, msgTitle, msgBadDate, msgStarted)
	if got := e.row(id); got.Title != "タスク" {
		t.Errorf("更新されています: %+v", got)
	}
}

func assertUpdateGoalDueDate(t *testing.T) {
	e := newEnv(t)
	id := e.task(e.userID, nil)
	e.goals.dueDate = goalDueDate(19)
	requireErrors(t, e.update(id, nil), msgAfter)
	requireGoalCalls(t, e, goalCall{goalID: e.goalID, userID: e.userID})

	for _, dueDate := range []*time.Time{goalDueDate(20), nil} {
		e.goals.dueDate = dueDate
		requireStatus(t, e.update(id, nil), http.StatusOK)
	}

	e.goals.dueDate = goalDueDate(1)
	requireErrors(t, e.update(id, input{"due_date": `"2026-02-30"`}), msgBadDate)

	// 目標が無い場合は、期限を比べない
	e.goals.owned = false
	requireStatus(t, e.update(id, nil), http.StatusOK)
}
