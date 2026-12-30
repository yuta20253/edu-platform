package gormrepo_test

import (
	"cmp"
	"slices"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// statsData は、集計の対象の解答履歴です。
//
// user は unit1 に3件（正解1件、論理削除した履歴1件、論理削除した問題への解答1件を含む）、
// 別のコースの unit2 に1件の正解があります。other は unit1 に1件の正解があります。
type statsData struct {
	historyData
	user1, user2     uint
	course2          uint
	unit1, unit2     uint
	firstAt          time.Time
	from, to         time.Time // unit1 の解答がある日本時間の暦日の範囲
	inStart, inEnd   time.Time
	outBefore, after time.Time
}

var jst = time.FixedZone("Asia/Tokyo", 9*60*60)

func newStatsData(t *testing.T) statsData {
	t.Helper()

	d := statsData{historyData: newHistoryData(t)}
	d.from = time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	d.to = time.Date(2026, 4, 3, 0, 0, 0, 0, time.UTC)
	d.inStart = time.Date(2026, 4, 1, 0, 0, 0, 0, jst).UTC()
	d.inEnd = time.Date(2026, 4, 3, 23, 59, 59, 0, jst).UTC()
	d.outBefore = d.inStart.Add(-time.Second)
	d.after = d.inEnd.Add(time.Second)
	d.firstAt = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

	d.user1, d.user2 = d.user(), d.user()
	task1, task2 := d.task(d.user1), d.task(d.user2)
	d.unit1 = d.unit()
	course1 := d.courseID
	subject := testdb.Insert(t, d.tx, testdb.Subjects,
		map[string]any{"name": "教科" + testdb.Unique(t)})
	d.course2 = testdb.Insert(t, d.tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "発展"})
	d.courseID = d.course2
	d.unit2 = d.unit()
	d.answer(d.user1, task1, d.unit2,
		map[string]any{"is_correct": true, "answered_at": d.outBefore})
	d.courseID = course1

	d.answer(d.user1, task1, d.unit1, map[string]any{
		"is_correct": true, "answered_at": d.inStart, "created_at": d.firstAt.Add(time.Hour)})
	d.answer(d.user1, task1, d.unit1, map[string]any{
		"answered_at": d.inEnd, "created_at": d.firstAt, "deleted_at": d.firstAt})
	question := d.answer(d.user1, task1, d.unit1, map[string]any{
		"answered_at": d.after, "created_at": d.firstAt.Add(2 * time.Hour)})
	err := d.tx.Exec("UPDATE questions SET deleted_at = ? WHERE id = ?",
		d.firstAt, question).Error
	if err != nil {
		t.Fatalf("問題の論理削除に失敗しました: %v", err)
	}
	d.answer(d.user2, task2, d.unit1,
		map[string]any{"is_correct": true, "answered_at": d.inStart})

	return d
}

func (d statsData) repo() repository.AnswerStatsRepository {
	return gormrepo.NewAnswerStatsRepository(d.tx)
}

func TestAnswerStatsRepository_CountAnswers(t *testing.T) {
	d := newStatsData(t)

	got, err := d.repo().CountAnswers(t.Context(), d.user1)
	if want := (repository.AnswerCountStats{Total: 4, Correct: 2}); err != nil || got != want {
		t.Errorf("CountAnswers() = %+v, %v, want %+v", got, err, want)
	}

	got, err = d.repo().CountAnswers(t.Context(), d.user())
	if err != nil || got != (repository.AnswerCountStats{}) {
		t.Errorf("解答が無い生徒の CountAnswers() = %+v, %v, want 0件", got, err)
	}

	failing := gormrepo.NewAnswerStatsRepository(closedDB(t))
	if _, err = failing.CountAnswers(t.Context(), d.user1); err == nil {
		t.Error("CountAnswers() error = nil, want error")
	}
}

func TestAnswerStatsRepository_CountAnswersForUsers(t *testing.T) {
	d := newStatsData(t)

	got, err := d.repo().CountAnswersForUsers(t.Context(), []uint{d.user1, d.user2})
	if want := (repository.AnswerCountStats{Total: 5, Correct: 3}); err != nil || got != want {
		t.Errorf("CountAnswersForUsers() = %+v, %v, want %+v", got, err, want)
	}

	failing := gormrepo.NewAnswerStatsRepository(closedDB(t))
	for _, ids := range [][]uint{nil, {}} {
		got, err = failing.CountAnswersForUsers(t.Context(), ids)
		if err != nil || got != (repository.AnswerCountStats{}) {
			t.Errorf("空の CountAnswersForUsers() = %+v, %v, want 問い合わせず0件", got, err)
		}
	}
	if _, err = failing.CountAnswersForUsers(t.Context(), []uint{d.user1}); err == nil {
		t.Error("CountAnswersForUsers() error = nil, want error")
	}
}

func TestAnswerStatsRepository_AggregateAnswersByUnit(t *testing.T) {
	d := newStatsData(t)

	got, err := d.repo().AggregateAnswersByUnit(t.Context(), d.user1)
	if err != nil {
		t.Fatalf("AggregateAnswersByUnit() error = %v", err)
	}
	slices.SortFunc(got, func(a, b repository.UnitAnswerStats) int {
		return cmp.Compare(a.UnitID, b.UnitID)
	})
	if len(got) != 2 {
		t.Fatalf("件数 = %d, want 2: %+v", len(got), got)
	}
	first := got[0]
	if first.UnitID != d.unit1 || first.CourseID != d.courseID || first.Total != 3 ||
		first.Correct != 1 || !first.FirstAnsweredAt.Equal(d.firstAt) {
		t.Errorf("unit1 = %+v", first)
	}
	if got[1].UnitID != d.unit2 || got[1].CourseID != d.course2 ||
		got[1].Total != 1 || got[1].Correct != 1 {
		t.Errorf("unit2 = %+v", got[1])
	}

	failing := gormrepo.NewAnswerStatsRepository(closedDB(t))
	if _, err = failing.AggregateAnswersByUnit(t.Context(), d.user1); err == nil {
		t.Error("AggregateAnswersByUnit() error = nil, want error")
	}
}

func TestAnswerStatsRepository_AggregateAnswersByCourse(t *testing.T) {
	d := newStatsData(t)
	// 期間内の、論理削除した問題への解答も数える
	question := d.answer(d.user1, d.task(d.user1), d.unit1,
		map[string]any{"is_correct": true, "answered_at": d.inStart})
	err := d.tx.Exec("UPDATE questions SET deleted_at = ? WHERE id = ?",
		d.firstAt, question).Error
	if err != nil {
		t.Fatalf("問題の論理削除に失敗しました: %v", err)
	}

	got, err := d.repo().AggregateAnswersByCourse(t.Context(), d.user1, d.from, d.to)
	want := []repository.CourseAnswerStats{{CourseID: d.courseID, Total: 3, Correct: 2}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("AggregateAnswersByCourse() = %+v, %v, want %+v", got, err, want)
	}

	failing := gormrepo.NewAnswerStatsRepository(closedDB(t))
	if _, err = failing.AggregateAnswersByCourse(t.Context(), d.user1, d.from, d.to); err == nil {
		t.Error("AggregateAnswersByCourse() error = nil, want error")
	}
}

func sortByUser(stats []repository.UserAnswerStats) []repository.UserAnswerStats {
	slices.SortFunc(stats, func(a, b repository.UserAnswerStats) int {
		return cmp.Compare(a.UserID, b.UserID)
	})

	return stats
}

func TestAnswerStatsRepository_AggregateAnswersByUserForCourse(t *testing.T) {
	d := newStatsData(t)

	got, err := d.repo().AggregateAnswersByUserForCourse(t.Context(), d.courseID)
	want := []repository.UserAnswerStats{
		{UserID: d.user1, Total: 3, Correct: 1}, {UserID: d.user2, Total: 1, Correct: 1},
	}
	if err != nil || !slices.Equal(sortByUser(got), want) {
		t.Errorf("AggregateAnswersByUserForCourse() = %+v, %v, want %+v", got, err, want)
	}

	failing := gormrepo.NewAnswerStatsRepository(closedDB(t))
	if _, err = failing.AggregateAnswersByUserForCourse(t.Context(), d.courseID); err == nil {
		t.Error("AggregateAnswersByUserForCourse() error = nil, want error")
	}
}

func TestAnswerStatsRepository_AggregateAnswersByUserForUnit(t *testing.T) {
	d := newStatsData(t)

	got, err := d.repo().AggregateAnswersByUserForUnit(t.Context(), d.unit2)
	want := []repository.UserAnswerStats{{UserID: d.user1, Total: 1, Correct: 1}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("AggregateAnswersByUserForUnit() = %+v, %v, want %+v", got, err, want)
	}

	// unit1 は、論理削除した履歴と、論理削除した問題への解答も数える
	got, err = d.repo().AggregateAnswersByUserForUnit(t.Context(), d.unit1)
	want = []repository.UserAnswerStats{
		{UserID: d.user1, Total: 3, Correct: 1}, {UserID: d.user2, Total: 1, Correct: 1},
	}
	if err != nil || !slices.Equal(sortByUser(got), want) {
		t.Errorf("AggregateAnswersByUserForUnit() = %+v, %v, want %+v", got, err, want)
	}

	failing := gormrepo.NewAnswerStatsRepository(closedDB(t))
	if _, err = failing.AggregateAnswersByUserForUnit(t.Context(), d.unit2); err == nil {
		t.Error("AggregateAnswersByUserForUnit() error = nil, want error")
	}
}
