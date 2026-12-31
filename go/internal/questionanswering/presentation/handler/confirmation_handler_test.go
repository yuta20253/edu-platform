package handler_test

import (
	"maps"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

const confirmationPath = "/api/v1/student/tasks/5/units/3/confirmation"

func unansweredBody(questionID float64) map[string]any {
	return map[string]any{
		"question_id": questionID, "question_text": "問題", "correct_answer": nil,
		"is_correct": nil, "selected_choice_number": nil, "status": "unanswered",
		"time_spent_sec": nil,
	}
}

// requireRequested は、query を付けた GET で、want の問題の解答履歴を1回調べることを確かめます。
// want が空なら、解答履歴を調べないことを確かめます。
func requireRequested(t *testing.T, query string, want ...uint) {
	t.Helper()

	f := newFixture(t)
	array(t, f.get(confirmationPath+query))

	var sets []valueobject.QuestionIDSet
	if len(want) > 0 {
		sets = []valueobject.QuestionIDSet{valueobject.NewQuestionIDSet(want)}
	}
	if !reflect.DeepEqual(f.histories.requested, sets) {
		t.Errorf("%s: 調べた問題 = %v, want %v", query, f.histories.requested, sets)
	}
}

func TestConfirmationHandler_ShowConfirmation(t *testing.T) {
	t.Run("200で配列を返す", testConfirmationArray)

	t.Run("question_idキーで返す", func(t *testing.T) {
		for i, item := range array(t, newFixture(t).get(confirmationPath)) {
			_, hasID := item["id"]
			if hasID || item["question_id"] != float64(i+1) {
				t.Errorf("item = %v", item)
			}
		}
	})

	t.Run("履歴が無い項目はnull", testConfirmationNullFields)

	t.Run("未指定はすべてunanswered", testConfirmationUnspecified)

	t.Run("カンマ区切りを分解する", func(t *testing.T) {
		requireRequested(t, "?answered_question_ids=1,2,3", 1, 2, 3)
	})

	t.Run("読めない要素は無視する", func(t *testing.T) {
		requireRequested(t, "?answered_question_ids=,1,abc,0,-2,,2,", 1, 2)
		requireRequested(t, "?answered_question_ids=abc,")
	})

	t.Run("空白や後ろの文字を読み飛ばす", func(t *testing.T) {
		requireRequested(t, "?answered_question_ids=%202,1abc", 1, 2)
	})

	t.Run("同じキーは後の値を読む", testConfirmationLastValueWins)
	t.Run("壊れたエンコードの組は無視する", testConfirmationBrokenEncoding)
	t.Run("配列の形は400", testConfirmationArrayForm)
	t.Run("対象が無いと404", testConfirmationNotFound)
	t.Run("対象が無ければ配列の形でも404", testConfirmationNotFoundBeforeInput)
	t.Run("型が衝突すれば対象が無くても400", testConfirmationConflictBeforeTarget)

	t.Run("current userが無いと401", func(t *testing.T) {
		f := newFixture(t)
		f.userID = 0

		requireResponse(t, f.get(confirmationPath), http.StatusUnauthorized,
			`{"errors":["ログインしてください"]}`)
	})
}

func testConfirmationBrokenEncoding(t *testing.T) {
	requireRequested(t, "?answered_question_ids=%zz,2")
	requireRequested(t, "?answered_question_ids=1&answered_question_ids=%zz", 1)
	requireRequested(t, "?answered_question_ids=1&answered_question_ids%zz=2", 1)
	requireRequested(t, "?answered_question_ids=1&answered_question_ids[]=%zz", 1)
}

func testConfirmationArrayForm(t *testing.T) {
	const body = `{"errors":["必須パラメータ「answered_question_ids」がありません"]}`
	for _, query := range []string{
		"?answered_question_ids[]=1", "?answered_question_ids%5B%5D=1",
		"?answered_question_ids[a]=1", "?answered_question_ids[a]", "?answered_question_ids[]=",
		// 値のある指定の後は、「=」が無くても400
		"?answered_question_ids=1&answered_question_ids[]",
		"?answered_question_ids[]=1&answered_question_ids[]",
		// 文字列（空を含む）の後に配列の形が来る
		"?answered_question_ids=1&answered_question_ids[]=2",
		"?answered_question_ids=&answered_question_ids[]=2",
		"?answered_question_ids=1&answered_question_ids[a]=2",
		// 文字列の後の配列の形は、後ろに文字列があっても400
		"?answered_question_ids=1&answered_question_ids[]=2&answered_question_ids=3",
		// 「=」の無いキーは値が無いので、後の配列の形が残る
		"?answered_question_ids&answered_question_ids[]=2",
	} {
		f := newFixture(t)

		requireResponse(t, f.get(confirmationPath+query), http.StatusBadRequest, body)
		if len(f.histories.requested) != 0 {
			t.Errorf("%s: 調べた問題 = %v", query, f.histories.requested)
		}
	}

	// 「=」の無い「[]」は値を持たないので、未指定と同じ
	for _, query := range []string{
		"?answered_question_ids[]", "?answered_question_ids%5B%5D",
		"?answered_question_ids[]&answered_question_ids[]",
		"?answered_question_ids&answered_question_ids[]",
	} {
		requireRequested(t, query)
	}
	requireRequested(t, "?answered_question_ids[]&answered_question_ids=1", 1)
}

// 同じキーが複数あるときは、出現順で後の値が残ります。
func testConfirmationLastValueWins(t *testing.T) {
	requireRequested(t, "?answered_question_ids=1&answered_question_ids=2", 2)
	requireRequested(t, "?answered_question_ids[]=2&answered_question_ids=1", 1)
	requireRequested(t, "?answered_question_ids[a]=1&answered_question_ids=2", 2)
	requireRequested(t, "?answered_question_ids=1&answered_question_ids=")
	requireRequested(t, "?answered_question_ids=1&answered_question_ids")
	requireRequested(t, "?answered_question_ids[]=2&answered_question_ids")
	// 「[」だけで終わるキーは別のキーで、配列の形ではない
	requireRequested(t, "?answered_question_ids=1&answered_question_ids[=2", 1)
	requireRequested(t, "?answered_question_ids[=2")
}

func testConfirmationNotFound(t *testing.T) {
	for path, body := range map[string]string{
		"/api/v1/student/tasks/6/units/3/confirmation": taskNotFoundBody,
		"/api/v1/student/tasks/5/units/4/confirmation": unitNotFoundBody,
	} {
		requireResponse(t, newFixture(t).get(path), http.StatusNotFound, body)
	}
}

func testConfirmationArray(t *testing.T) {
	body := array(t, newFixture(t).get(confirmationPath+"?answered_question_ids=1"))

	want := map[string]any{
		"question_id": float64(1), "question_text": "問題", "correct_answer": "1",
		"is_correct": true, "selected_choice_number": float64(3), "status": "answered",
		"time_spent_sec": float64(30),
	}
	if len(body) != 2 || !maps.Equal(body[0], want) {
		t.Errorf("body = %v", body)
	}
}

func testConfirmationNullFields(t *testing.T) {
	body := array(t, newFixture(t).get(confirmationPath+"?answered_question_ids=1,2"))

	// キーを省かず、null で返す
	if len(body) != 2 || !maps.Equal(body[1], unansweredBody(2)) {
		t.Errorf("body = %v", body)
	}
}

func testConfirmationUnspecified(t *testing.T) {
	for _, query := range []string{"", "?answered_question_ids="} {
		f := newFixture(t)

		body := array(t, f.get(confirmationPath+query))
		want := []map[string]any{unansweredBody(1), unansweredBody(2)}
		if !slices.EqualFunc(body, want, maps.Equal) || len(f.histories.requested) != 0 {
			t.Errorf("%s: body = %v, 調べた問題 = %v", query, body, f.histories.requested)
		}
	}
}

func testConfirmationNotFoundBeforeInput(t *testing.T) {
	// タスク6は操作者のものではなく、単元4はタスクに紐づかない
	for path, body := range map[string]string{
		"/api/v1/student/tasks/6/units/3/confirmation": taskNotFoundBody,
		"/api/v1/student/tasks/5/units/4/confirmation": unitNotFoundBody,
	} {
		w := newFixture(t).get(path + "?answered_question_ids[]=1")
		requireResponse(t, w, http.StatusNotFound, body)
	}
}

func testConfirmationConflictBeforeTarget(t *testing.T) {
	const body = `{"errors":["必須パラメータ「answered_question_ids」がありません"]}`
	for _, path := range []string{
		"/api/v1/student/tasks/6/units/3/confirmation",
		"/api/v1/student/tasks/5/units/4/confirmation",
	} {
		w := newFixture(t).get(path + "?answered_question_ids=1&answered_question_ids[]=2")
		requireResponse(t, w, http.StatusBadRequest, body)
	}
}
