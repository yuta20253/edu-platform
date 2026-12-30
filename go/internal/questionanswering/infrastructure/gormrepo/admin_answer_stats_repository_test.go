package gormrepo_test

import (
	"cmp"
	"slices"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/gormrepo"
)

// adminData は、管理者向けの集計の対象の解答履歴です。期間は日本時間の 2031/3/1〜3/3 です。
//
// 期間内の解答は、userA が unit1 に2件（正解1件）と最終日の unit2 に1件、userB が unit1 に
// 正解1件です。userA は2日目に、論理削除した問題への正解を unit1 と deletedQOnly に1件ずつ
// 持ちます。これは設問ごとの集計だけが数えません。そのほかに、数えてはいけない解答があります。
type adminData struct {
	historyData
	userA, userB, other       uint
	unit1, unit2              uint
	deletedOnly, deletedQOnly uint // 削除した解答しかない単元・削除した問題への解答しかない単元
	otherOnly                 uint // 集計の対象でない利用者だけが解答した単元
	q1, q2, q3, q4            uint
	from, to                  time.Time
}

func day(d int) time.Time { return time.Date(2031, 3, d, 0, 0, 0, 0, time.UTC) }

func newAdminData(t *testing.T) adminData {
	t.Helper()

	d := adminData{historyData: newHistoryData(t), from: day(1), to: day(3)}
	d.userA, d.userB, d.other = d.user(), d.user(), d.user()
	taskA, taskB, taskC := d.task(d.userA), d.task(d.userB), d.task(d.other)
	d.unit1, d.unit2 = d.unit(), d.unit()
	d.deletedOnly, d.deletedQOnly, d.otherOnly = d.unit(), d.unit(), d.unit()
	at := func(day, hour, minute, second int) time.Time {
		return time.Date(2031, 3, day, hour, minute, second, 0, jst).UTC()
	}
	answer := func(userID, taskID, unitID uint, when time.Time, correct bool) uint {
		return d.answer(userID, taskID, unitID,
			map[string]any{"answered_at": when, "is_correct": correct})
	}

	d.q1 = answer(d.userA, taskA, d.unit1, at(1, 0, 0, 0), true)
	d.q2 = answer(d.userA, taskA, d.unit1, at(1, 12, 0, 0), false)
	d.q3 = answer(d.userB, taskB, d.unit1, at(1, 9, 0, 0), true)
	d.q4 = answer(d.userA, taskA, d.unit2, at(3, 23, 59, 59), false)
	answer(d.userA, taskA, d.unit1, at(1, 0, 0, 0).Add(-time.Second), true)
	answer(d.userA, taskA, d.unit1, at(4, 0, 0, 0), true)
	answer(d.other, taskC, d.otherOnly, at(2, 10, 0, 0), true)

	for _, unitID := range []uint{d.unit1, d.deletedOnly} {
		d.answer(d.userA, taskA, unitID,
			map[string]any{"answered_at": at(2, 10, 0, 0), "deleted_at": at(2, 11, 0, 0)})
	}
	for _, unitID := range []uint{d.unit1, d.deletedQOnly} {
		question := answer(d.userA, taskA, unitID, at(2, 10, 0, 0), true)
		err := d.tx.Exec("UPDATE questions SET deleted_at = ? WHERE id = ?",
			at(2, 11, 0, 0), question).Error
		if err != nil {
			t.Fatalf("問題の論理削除に失敗しました: %v", err)
		}
	}

	return d
}

func (d adminData) repo() repository.AdminAnswerStatsRepository {
	return gormrepo.NewAdminAnswerStatsRepository(d.tx)
}

func (d adminData) users() []uint { return []uint{d.userA, d.userB} }

func failingAdminRepo(t *testing.T) repository.AdminAnswerStatsRepository {
	t.Helper()

	return gormrepo.NewAdminAnswerStatsRepository(closedDB(t))
}

func (d adminData) byUnit(t *testing.T, unitIDs []uint) []repository.UnitAdminAnswerStats {
	t.Helper()

	got, err := d.repo().AggregateByUnit(t.Context(), d.users(), unitIDs, d.from, d.to)
	if err != nil {
		t.Fatalf("AggregateByUnit() error = %v", err)
	}
	slices.SortFunc(got, func(a, b repository.UnitAdminAnswerStats) int {
		return cmp.Compare(a.UnitID, b.UnitID)
	})

	return got
}

func (d adminData) byQuestion(t *testing.T, unitIDs []uint) []repository.QuestionAdminAnswerStats {
	t.Helper()

	got, err := d.repo().AggregateByQuestion(t.Context(), d.users(), unitIDs, d.from, d.to)
	if err != nil {
		t.Fatalf("AggregateByQuestion() error = %v", err)
	}
	slices.SortFunc(got, func(a, b repository.QuestionAdminAnswerStats) int {
		return cmp.Compare(a.QuestionID, b.QuestionID)
	})

	return got
}

func (d adminData) byUser(t *testing.T, unitIDs []uint) []repository.UserAdminAnswerStats {
	t.Helper()

	got, err := d.repo().AggregateByUser(t.Context(), d.users(), unitIDs, d.from, d.to)
	if err != nil {
		t.Fatalf("AggregateByUser() error = %v", err)
	}
	slices.SortFunc(got, func(a, b repository.UserAdminAnswerStats) int {
		return cmp.Compare(a.UserID, b.UserID)
	})

	return got
}

func (d adminData) byDate(t *testing.T, unitIDs []uint) []repository.DateAdminAnswerStats {
	t.Helper()

	got, err := d.repo().AggregateByDate(t.Context(), d.users(), unitIDs, d.from, d.to)
	if err != nil {
		t.Fatalf("AggregateByDate() error = %v", err)
	}
	slices.SortFunc(got, func(a, b repository.DateAdminAnswerStats) int {
		return a.Date.Compare(b.Date)
	})

	return got
}

func TestAdminAnswerStatsRepository_AggregateByUnit(t *testing.T) {
	d := newAdminData(t)

	want := []repository.UnitAdminAnswerStats{
		{UnitID: d.unit1, Total: 4, Correct: 3}, {UnitID: d.unit2, Total: 1, Correct: 0},
		{UnitID: d.deletedQOnly, Total: 1, Correct: 1},
	}
	slices.SortFunc(want, func(a, b repository.UnitAdminAnswerStats) int {
		return cmp.Compare(a.UnitID, b.UnitID)
	})
	if got := d.byUnit(t, nil); !slices.Equal(got, want) {
		t.Errorf("AggregateByUnit() = %+v, want %+v", got, want)
	}

	_, err := failingAdminRepo(t).AggregateByUnit(t.Context(), d.users(), nil, d.from, d.to)
	if err == nil {
		t.Error("AggregateByUnit() error = nil, want error")
	}
}

func TestAdminAnswerStatsRepository_AggregateByQuestion(t *testing.T) {
	d := newAdminData(t)

	want := []repository.QuestionAdminAnswerStats{
		{QuestionID: d.q1, UnitID: d.unit1, Total: 1, Correct: 1},
		{QuestionID: d.q2, UnitID: d.unit1, Total: 1, Correct: 0},
		{QuestionID: d.q3, UnitID: d.unit1, Total: 1, Correct: 1},
		{QuestionID: d.q4, UnitID: d.unit2, Total: 1, Correct: 0},
	}
	if got := d.byQuestion(t, nil); !slices.Equal(got, want) {
		t.Errorf("AggregateByQuestion() = %+v, want %+v", got, want)
	}

	_, err := failingAdminRepo(t).AggregateByQuestion(t.Context(), d.users(), nil, d.from, d.to)
	if err == nil {
		t.Error("AggregateByQuestion() error = nil, want error")
	}
}

func TestAdminAnswerStatsRepository_AggregateByUser(t *testing.T) {
	d := newAdminData(t)

	want := []repository.UserAdminAnswerStats{
		{UserID: d.userA, Total: 5, Correct: 3}, {UserID: d.userB, Total: 1, Correct: 1},
	}
	if got := d.byUser(t, nil); !slices.Equal(got, want) {
		t.Errorf("AggregateByUser() = %+v, want %+v", got, want)
	}

	_, err := failingAdminRepo(t).AggregateByUser(t.Context(), d.users(), nil, d.from, d.to)
	if err == nil {
		t.Error("AggregateByUser() error = nil, want error")
	}
}

func TestAdminAnswerStatsRepository_AggregateByDate(t *testing.T) {
	d := newAdminData(t)

	// 3/1 は userA が2回解答しているが、重複排除数は userB と合わせて2
	want := []repository.DateAdminAnswerStats{
		{Date: day(1), ActiveUserCount: 2, Total: 3, Correct: 2},
		{Date: day(2), ActiveUserCount: 1, Total: 2, Correct: 2},
		{Date: day(3), ActiveUserCount: 1, Total: 1, Correct: 0},
	}
	if got := d.byDate(t, nil); !slices.Equal(got, want) {
		t.Errorf("AggregateByDate() = %+v, want %+v", got, want)
	}

	_, err := failingAdminRepo(t).AggregateByDate(t.Context(), d.users(), nil, d.from, d.to)
	if err == nil {
		t.Error("AggregateByDate() error = nil, want error")
	}
}

func TestAdminAnswerStatsRepository_UnitIDs(t *testing.T) {
	d := newAdminData(t)
	ids := []uint{d.unit2}

	t.Run("単元別", func(t *testing.T) {
		want := []repository.UnitAdminAnswerStats{{UnitID: d.unit2, Total: 1}}
		if got := d.byUnit(t, ids); !slices.Equal(got, want) {
			t.Errorf("AggregateByUnit() = %+v, want %+v", got, want)
		}
	})
	t.Run("設問別", func(t *testing.T) {
		want := []repository.QuestionAdminAnswerStats{
			{QuestionID: d.q4, UnitID: d.unit2, Total: 1},
		}
		if got := d.byQuestion(t, ids); !slices.Equal(got, want) {
			t.Errorf("AggregateByQuestion() = %+v, want %+v", got, want)
		}
	})
	t.Run("利用者別", func(t *testing.T) {
		want := []repository.UserAdminAnswerStats{{UserID: d.userA, Total: 1}}
		if got := d.byUser(t, ids); !slices.Equal(got, want) {
			t.Errorf("AggregateByUser() = %+v, want %+v", got, want)
		}
	})
	t.Run("日別", func(t *testing.T) {
		want := []repository.DateAdminAnswerStats{
			{Date: day(3), ActiveUserCount: 1, Total: 1},
		}
		if got := d.byDate(t, ids); !slices.Equal(got, want) {
			t.Errorf("AggregateByDate() = %+v, want %+v", got, want)
		}
	})
}

func TestAdminAnswerStatsRepository_FindUnitIDsAnsweredInPeriod(t *testing.T) {
	d := newAdminData(t)
	task := d.task(d.other)
	// 境界の時刻の解答だけがある単元。期間は日本時間の 3/1 0時から 3/4 0時の手前まで
	only := func(when time.Time) uint {
		unitID := d.unit()
		d.answer(d.other, task, unitID, map[string]any{"answered_at": when})

		return unitID
	}
	start := time.Date(2031, 3, 1, 0, 0, 0, 0, jst).UTC()
	atStart := only(start)
	only(start.Add(-time.Second))
	only(time.Date(2031, 3, 4, 0, 0, 0, 0, jst).UTC())

	got, err := d.repo().FindUnitIDsAnsweredInPeriod(t.Context(), d.from, d.to)
	slices.Sort(got)
	want := []uint{d.unit1, d.unit2, d.deletedQOnly, d.otherOnly, atStart}
	slices.Sort(want)
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("FindUnitIDsAnsweredInPeriod() = %v, %v, want %v", got, err, want)
	}

	_, err = failingAdminRepo(t).FindUnitIDsAnsweredInPeriod(t.Context(), d.from, d.to)
	if err == nil {
		t.Error("FindUnitIDsAnsweredInPeriod() error = nil, want error")
	}
}

func TestAdminAnswerStatsRepository_FindUserIDsAnsweredSince(t *testing.T) {
	d := newHistoryData(t)
	since := time.Date(2041, 5, 1, 3, 0, 0, 0, time.UTC)
	answered := func(extra map[string]any) (userID, questionID uint) {
		userID = d.user()

		return userID, d.answer(userID, d.task(userID), d.unit(), extra)
	}

	onTime, _ := answered(map[string]any{"answered_at": since})
	d.answer(onTime, d.task(onTime), d.unit(),
		map[string]any{"answered_at": since.Add(time.Hour)})
	answered(map[string]any{"answered_at": since.Add(-time.Second)})
	answered(map[string]any{"answered_at": since, "deleted_at": since})
	deletedQ, question := answered(map[string]any{"answered_at": since})
	err := d.tx.Exec("UPDATE questions SET deleted_at = ? WHERE id = ?", since, question).Error
	if err != nil {
		t.Fatalf("問題の論理削除に失敗しました: %v", err)
	}

	got, err := gormrepo.NewAdminAnswerStatsRepository(d.tx).
		FindUserIDsAnsweredSince(t.Context(), since)
	slices.Sort(got)
	if want := []uint{onTime, deletedQ}; err != nil || !slices.Equal(got, want) {
		t.Errorf("FindUserIDsAnsweredSince() = %v, %v, want %v", got, err, want)
	}

	_, err = failingAdminRepo(t).FindUserIDsAnsweredSince(t.Context(), since)
	if err == nil {
		t.Error("FindUserIDsAnsweredSince() error = nil, want error")
	}
}
