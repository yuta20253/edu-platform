package application_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
)

// validDraftTask は、検証を通る下書きタスクを返します。
func validDraftTask(t *testing.T) application.DraftTask {
	t.Helper()

	due, err := application.NewDueDate("2026-12-31")
	if err != nil {
		t.Fatalf("NewDueDate() error = %v", err)
	}

	return application.DraftTask{
		Title: "タイトル", Content: "内容",
		Priority: application.DraftTaskPriorityNormal, DueDate: due,
	}
}

// requireErrors は、err が want のすべてを含み、件数も同じことを確かめます。
func requireErrors(t *testing.T, err error, want ...error) {
	t.Helper()

	if len(want) == 0 {
		if err != nil {
			t.Errorf("Validate() error = %v, want nil", err)
		}

		return
	}

	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		t.Fatalf("Validate() error = %v, want %v", err, want)
	}
	got := joined.Unwrap()
	if len(got) != len(want) {
		t.Fatalf("Validate() = %v, want %v", got, want)
	}
	for i := range want {
		if !errors.Is(got[i], want[i]) {
			t.Errorf("Validate()[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

type validateCase struct {
	name   string
	change func(d *application.DraftTask)
	want   []error
}

func runValidateCases(t *testing.T, cases []validateCase) {
	t.Helper()

	for _, tt := range cases {
		d := validDraftTask(t)
		tt.change(&d)
		t.Logf("ケース: %s", tt.name)
		requireErrors(t, d.Validate(), tt.want...)
	}
}

// assertTextLength は、内容とメモの文字数の境界を確かめます。
func assertTextLength(t *testing.T) {
	long := strings.Repeat("あ", 10000)
	emoji := strings.Repeat("🙂", 10000)
	tooLong := long + "あ"
	blank := strings.Repeat(" ", 10001)
	runValidateCases(t, []validateCase{
		{name: "全角10000文字", change: func(d *application.DraftTask) {
			d.Content, d.Memo = long, &long
		}},
		{name: "絵文字10000文字", change: func(d *application.DraftTask) {
			d.Content, d.Memo = emoji, &emoji
		}},
		{name: "10001文字", change: func(d *application.DraftTask) {
			d.Content, d.Memo = tooLong, &tooLong
		}, want: []error{application.ErrContentTooLong, application.ErrMemoTooLong}},
		{name: "メモが未指定", change: func(d *application.DraftTask) { d.Memo = nil }},
		{name: "空白だけで10001文字", change: func(d *application.DraftTask) { d.Content = blank },
			want: []error{application.ErrContentRequired, application.ErrContentTooLong}},
	})
}

func TestDraftTask_Validate(t *testing.T) {
	t.Run("タイトルと内容が空白だけ", func(t *testing.T) {
		runValidateCases(t, []validateCase{
			{name: "タイトルが空", change: func(d *application.DraftTask) { d.Title = "" },
				want: []error{application.ErrTitleRequired}},
			{name: "タイトルが全角空白", change: func(d *application.DraftTask) { d.Title = " 　" },
				want: []error{application.ErrTitleRequired}},
			{name: "内容が全角空白", change: func(d *application.DraftTask) { d.Content = "　\n" },
				want: []error{application.ErrContentRequired}},
		})
	})

	t.Run("タイトルの文字数", func(t *testing.T) {
		runValidateCases(t, []validateCase{
			{name: "全角100文字", change: func(d *application.DraftTask) {
				d.Title = strings.Repeat("あ", 100)
			}},
			{name: "101文字", change: func(d *application.DraftTask) {
				d.Title = strings.Repeat("a", 101)
			}, want: []error{application.ErrTitleTooLong}},
		})
	})

	t.Run("内容とメモの文字数", assertTextLength)

	t.Run("期限が未設定", func(t *testing.T) {
		runValidateCases(t, []validateCase{
			{name: "未設定", change: func(d *application.DraftTask) {
				d.DueDate = application.DueDate{}
			}, want: []error{application.ErrDueDateRequired}},
		})
	})

	t.Run("複数の失敗", func(t *testing.T) {
		runValidateCases(t, []validateCase{
			{name: "全項目", change: func(d *application.DraftTask) {
				memo := strings.Repeat("あ", 10001)
				*d = application.DraftTask{Memo: &memo, Status: 9}
			}, want: []error{
				application.ErrTitleRequired, application.ErrContentRequired,
				application.ErrInvalidPriority, application.ErrDueDateRequired,
				application.ErrMemoTooLong, application.ErrInvalidDraftTaskStatus,
			}},
		})
	})

	t.Run("妥当な入力", func(t *testing.T) {
		d := validDraftTask(t)
		requireErrors(t, d.Validate())
	})
}
