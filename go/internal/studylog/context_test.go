package studylog_test

import (
	"slices"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/studylog"
)

// env は、利用者・タスク・単元を持つテスト用のトランザクションです。
type env struct {
	tx                     *gorm.DB
	userID, taskID, unitID uint
}

func newEnv(t *testing.T) env {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.StudyLogs, testdb.TaskUnits)
	e := env{tx: testdb.Begin(t, db)}
	suffix := testdb.Unique(t)
	e.userID = testdb.Insert(t, e.tx, testdb.Users, map[string]any{
		"email": "studylogctx" + suffix + "@example.com", "encrypted_password": "x",
		"jti": "jti-" + suffix,
	})
	e.taskID = testdb.Insert(t, e.tx, testdb.Tasks,
		map[string]any{"user_id": e.userID, "title": "タスク", "content": "内容"})
	subject := testdb.Insert(t, e.tx, testdb.Subjects, map[string]any{"name": "教科" + suffix})
	course := testdb.Insert(t, e.tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})
	e.unitID = testdb.Insert(t, e.tx, testdb.Units,
		map[string]any{"course_id": course, "unit_name": "単元"})

	return e
}

func (e env) log(t *testing.T, startedAt time.Time, minutes int) {
	t.Helper()

	testdb.Insert(t, e.tx, testdb.StudyLogs, map[string]any{
		"user_id": e.userID, "task_id": e.taskID, "unit_id": e.unitID,
		"started_at": startedAt, "duration_minutes": minutes,
	})
}

// studiedAt は、公開操作のテストで使う開始時刻です。日本時間では 11/6 です。
var studiedAt = time.Date(2026, 11, 5, 15, 0, 0, 0, time.UTC)

// studiedDay は、studiedAt の日本時間の暦日です。
var studiedDay = time.Date(2026, 11, 6, 0, 0, 0, 0, time.UTC)

// publicContext は、11/6 に30分の学習ログを持つ Context と env を返します。
func publicContext(t *testing.T) (*studylog.Context, env) {
	t.Helper()

	e := newEnv(t)
	e.log(t, studiedAt, 30)

	return studylog.NewContext(e.tx), e
}

func TestContext_FindStudiedDates(t *testing.T) {
	c, e := publicContext(t)

	got, err := c.FindStudiedDates(t.Context(), e.userID)

	if err != nil || !slices.Equal(got, []time.Time{studiedDay}) {
		t.Errorf("FindStudiedDates() = %v, %v, want %v", got, err, studiedDay)
	}
}

func TestContext_SumStudyMinutesByDate(t *testing.T) {
	c, e := publicContext(t)

	got, err := c.SumStudyMinutesByDate(t.Context(), e.userID, studiedDay, studiedDay)

	want := []studylog.DailyStudyMinutes{{Date: studiedDay, Minutes: 30}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("SumStudyMinutesByDate() = %v, %v, want %v", got, err, want)
	}
}

func TestContext_FindActiveUserIDsAndSumStudyMinutesInPeriod(t *testing.T) {
	c, e := publicContext(t)

	users, total, err := c.FindActiveUserIDsAndSumStudyMinutesInPeriod(
		t.Context(), []uint{e.userID}, studiedDay, studiedDay)

	if err != nil || !slices.Equal(users, []uint{e.userID}) || total != 30 {
		t.Errorf("= %v, %d, %v, want [%d], 30", users, total, err, e.userID)
	}
}

func TestContext_FindActiveUserIDsSince(t *testing.T) {
	c, e := publicContext(t)

	got, err := c.FindActiveUserIDsSince(t.Context(), studiedAt)

	if err != nil || !slices.Contains(got, e.userID) {
		t.Errorf("FindActiveUserIDsSince() = %v, %v, want %d を含む", got, err, e.userID)
	}
}
