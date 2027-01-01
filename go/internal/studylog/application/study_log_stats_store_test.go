package application_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/studylog/application"
)

// utc は、2026年11月の UTC の日時を返します。日本時間では9時間後です。
func utc(day, hour, minute int) time.Time {
	return time.Date(2026, 11, day, hour, minute, 0, 0, time.UTC)
}

// calendarDay は、2026年11月の暦日を返します。
func calendarDay(day int) time.Time {
	return utc(day, 0, 0)
}

// statsEnv は、集計の対象と対象外の学習ログを持つ env です。
//
// 日本時間の暦日で、利用者は 11/5 に10分、11/6 に20分と未記録、11/8 に40分を学習しています。
// 別の利用者は 11/6 に100分を学習しています。11/7 と 11/9 のログは論理削除済みです。
func statsEnv(t *testing.T) env {
	t.Helper()

	e := newEnv(t)
	// UTC の15時は、日本時間の翌日になる
	e.log(t, map[string]any{"started_at": utc(4, 15, 0), "duration_minutes": 10})
	e.log(t, map[string]any{"started_at": utc(5, 15, 30), "duration_minutes": 20})
	e.log(t, map[string]any{"started_at": utc(6, 14, 59)})
	e.log(t, map[string]any{"started_at": utc(8, 1, 0), "duration_minutes": 40})
	e.log(t, map[string]any{
		"started_at": utc(7, 1, 0), "duration_minutes": 1000, "deleted_at": utc(7, 2, 0),
	})
	e.log(t, map[string]any{
		"started_at": utc(9, 1, 0), "duration_minutes": 1000, "deleted_at": utc(9, 2, 0),
	})
	e.log(t, map[string]any{
		"user_id": e.otherUserID, "task_id": e.otherUsersTaskID,
		"started_at": utc(6, 1, 0), "duration_minutes": 100,
	})

	return e
}

func TestStudyLogStatsStore_FindStudiedDates(t *testing.T) {
	e := statsEnv(t)
	store := application.NewStudyLogStatsStore(e.tx)

	t.Run("日本時間の暦日を重複なく返す", func(t *testing.T) {
		got, err := store.FindStudiedDates(t.Context(), e.userID)
		if err != nil {
			t.Fatalf("FindStudiedDates() error = %v", err)
		}

		slices.SortFunc(got, time.Time.Compare)
		want := []time.Time{calendarDay(5), calendarDay(6), calendarDay(8)}
		if !slices.Equal(got, want) {
			t.Errorf("FindStudiedDates() = %v, want %v", got, want)
		}
	})

	t.Run("失敗を返す", func(t *testing.T) {
		_, err := store.FindStudiedDates(canceled(), e.userID)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("FindStudiedDates() error = %v, want context.Canceled", err)
		}
	})
}

func TestStudyLogStatsStore_SumStudyMinutesByDate(t *testing.T) {
	e := statsEnv(t)
	store := application.NewStudyLogStatsStore(e.tx)
	tests := []struct {
		name     string
		from, to int
		want     map[time.Time]int
	}{
		{name: "両端の日を含めて暦日ごとに合計する", from: 5, to: 8,
			want: map[time.Time]int{calendarDay(5): 10, calendarDay(6): 20, calendarDay(8): 40}},
		{name: "範囲の外は含めない", from: 6, to: 7,
			want: map[time.Time]int{calendarDay(6): 20}},
		{name: "ログのない期間は空", from: 10, to: 11, want: map[time.Time]int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, err := store.SumStudyMinutesByDate(
				t.Context(), e.userID, calendarDay(tt.from), calendarDay(tt.to))
			if err != nil {
				t.Fatalf("SumStudyMinutesByDate() error = %v", err)
			}

			got := make(map[time.Time]int, len(rows))
			for _, row := range rows {
				got[row.Date] = row.Minutes
			}
			if len(rows) != len(got) || !maps.Equal(got, tt.want) {
				t.Errorf("SumStudyMinutesByDate() = %v, want %v", rows, tt.want)
			}
		})
	}

	t.Run("未記録だけの日は0分", func(t *testing.T) {
		e.log(t, map[string]any{"started_at": utc(12, 1, 0)})

		got, err := store.SumStudyMinutesByDate(
			t.Context(), e.userID, calendarDay(12), calendarDay(12))
		want := []application.DailyStudyMinutes{{Date: calendarDay(12), Minutes: 0}}
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("SumStudyMinutesByDate() = %v, %v, want %v", got, err, want)
		}
	})

	t.Run("失敗を返す", func(t *testing.T) {
		_, err := store.SumStudyMinutesByDate(canceled(), e.userID, calendarDay(5), calendarDay(8))
		if !errors.Is(err, context.Canceled) {
			t.Errorf("SumStudyMinutesByDate() error = %v, want context.Canceled", err)
		}
	})
}

func TestStudyLogStatsStore_FindActiveUserIDsAndSumStudyMinutesInPeriod(t *testing.T) {
	e := statsEnv(t)
	store := application.NewStudyLogStatsStore(e.tx)
	inactive := e.user(t)
	both := []uint{e.userID, e.otherUserID, inactive}
	tests := []struct {
		name      string
		userIDs   []uint
		from, to  int
		wantUsers []uint
		wantTotal int
	}{
		{name: "学習記録のある利用者を重複なく返す", userIDs: both, from: 5, to: 8,
			wantUsers: []uint{e.userID, e.otherUserID}, wantTotal: 170},
		{name: "指定していない利用者は含めない", userIDs: []uint{e.userID}, from: 5, to: 8,
			wantUsers: []uint{e.userID}, wantTotal: 70},
		{name: "境界の日だけを指定する", userIDs: both, from: 5, to: 5,
			wantUsers: []uint{e.userID}, wantTotal: 10},
		{name: "論理削除済みだけの期間は空", userIDs: both, from: 9, to: 9},
		{name: "利用者の指定が空", userIDs: nil, from: 5, to: 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users, total, err := store.FindActiveUserIDsAndSumStudyMinutesInPeriod(
				t.Context(), tt.userIDs, calendarDay(tt.from), calendarDay(tt.to))
			if err != nil {
				t.Fatalf("error = %v", err)
			}

			slices.Sort(users)
			if !slices.Equal(users, tt.wantUsers) || total != tt.wantTotal {
				t.Errorf("= %v, %d, want %v, %d", users, total, tt.wantUsers, tt.wantTotal)
			}
		})
	}

	t.Run("失敗を返す", func(t *testing.T) {
		_, _, err := store.FindActiveUserIDsAndSumStudyMinutesInPeriod(
			canceled(), both, calendarDay(5), calendarDay(8))
		if !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, want context.Canceled", err)
		}
	})
}

func TestStudyLogStatsStore_FindActiveUserIDsSince(t *testing.T) {
	e := newEnv(t)
	store := application.NewStudyLogStatsStore(e.tx)
	since := utc(6, 12, 0)
	exact, older, deleted := e.userID, e.otherUserID, e.user(t)
	e.log(t, map[string]any{"started_at": since})
	e.log(t, map[string]any{"started_at": since.Add(time.Hour)})
	e.log(t, map[string]any{
		"user_id": older, "task_id": e.otherUsersTaskID,
		"started_at": since.Add(-time.Microsecond),
	})
	e.log(t, map[string]any{"user_id": deleted, "started_at": since, "deleted_at": since})

	t.Run("起点以降の利用者を重複なく返す", func(t *testing.T) {
		got, err := store.FindActiveUserIDsSince(t.Context(), since)
		if err != nil {
			t.Fatalf("FindActiveUserIDsSince() error = %v", err)
		}

		// 他のテストの行が見えても結果が変わらないように、自分の利用者だけを数える
		count := map[uint]int{}
		for _, id := range got {
			count[id]++
		}
		if count[exact] != 1 || count[older] != 0 || count[deleted] != 0 {
			t.Errorf("FindActiveUserIDsSince() = %v, want %d を1件だけ含む", got, exact)
		}
	})

	t.Run("失敗を返す", func(t *testing.T) {
		_, err := store.FindActiveUserIDsSince(canceled(), since)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("FindActiveUserIDsSince() error = %v, want context.Canceled", err)
		}
	})
}
