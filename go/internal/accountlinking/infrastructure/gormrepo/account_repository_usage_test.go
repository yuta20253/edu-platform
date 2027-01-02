package gormrepo_test

import (
	"context"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// usageParents は、利用データの行が参照する行のIDです。
type usageParents struct {
	fixture
	other        uint // 確認の対象ではない利用者
	subject      uint
	course       uint
	unit         uint
	question     uint
	choice       uint
	goal         uint
	task         uint
	announcement uint
}

func newUsageParents(t *testing.T) usageParents {
	t.Helper()

	p := usageParents{fixture: setup(t,
		testdb.UserPersonalInfos, testdb.UserOverallQuestionStats, testdb.TeacherPermissions,
		testdb.Goals, testdb.DraftTasks, testdb.Tasks, testdb.StudyLogs, testdb.Reflections,
		testdb.QuestionHistories, testdb.UserSubjectQuestionStats, testdb.UserUnitQuestionStats,
		testdb.TeacherGrades, testdb.TeacherSchoolClasses, testdb.ImportHistories, testdb.Announcements,
		testdb.TeacherNotifications, testdb.SchoolClassRequests, testdb.InterviewRequests,
		testdb.AnnouncementTargets,
	)}
	insert := func(table testdb.Table, values map[string]any) uint {
		return testdb.Insert(t, p.tx, table, values)
	}
	p.other = p.insertUser(t, nil)
	p.subject = insert(testdb.Subjects, map[string]any{"name": "数学"})
	p.course = insert(testdb.Courses, map[string]any{"level_name": "基礎"})
	p.unit = insert(testdb.Units, map[string]any{"course_id": p.course, "unit_name": "単元"})
	p.question = insert(testdb.Questions, map[string]any{
		"unit_id": p.unit, "question_text": "問", "correct_answer": "答",
	})
	p.choice = insert(testdb.QuestionChoices, map[string]any{"question_id": p.question})
	p.goal = insert(testdb.Goals, map[string]any{"user_id": p.other, "title": "目標"})
	p.task = insert(testdb.Tasks, map[string]any{"user_id": p.other, "title": "タスク", "content": "内容"})
	p.announcement = insert(testdb.Announcements, map[string]any{
		"title": "お知らせ", "content": "内容", "publisher_id": p.other,
	})

	return p
}

// usageCase は、利用データの確認対象の表と列の1組です。
type usageCase struct {
	name   string
	table  testdb.Table
	column string
	values func(p usageParents) map[string]any // 利用者の列以外の必須の列
}

var entryDate = time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)

// newUsageCase は、表の名前と列をケースの名前にします。
func newUsageCase(
	table testdb.Table, column string, values func(p usageParents) map[string]any,
) usageCase {
	return usageCase{
		name: string(table) + "." + column, table: table, column: column, values: values,
	}
}

// fixed は、参照する行が要らない表の必須の列を返す関数を返します。
func fixed(values map[string]any) func(usageParents) map[string]any {
	return func(usageParents) map[string]any { return maps.Clone(values) }
}

// usageCases は、確認対象の22の表と列の組です。
func usageCases() []usageCase {
	return slices.Concat(learningCases(), operationCases(), relationCases())
}

// learningCases は、学習の記録の表のケースです。
func learningCases() []usageCase {
	title := map[string]any{"title": "目標"}
	task := map[string]any{"title": "タスク", "content": "内容"}

	return []usageCase{
		newUsageCase(testdb.Goals, "user_id", fixed(title)),
		newUsageCase(testdb.DraftTasks, "user_id", fixed(task)),
		newUsageCase(testdb.Tasks, "user_id", fixed(task)),
		newUsageCase(testdb.StudyLogs, "user_id", func(p usageParents) map[string]any {
			return map[string]any{"task_id": p.task, "unit_id": p.unit, "started_at": entryDate}
		}),
		newUsageCase(testdb.Reflections, "user_id", func(p usageParents) map[string]any {
			return map[string]any{"course_id": p.course, "note_text": "記録", "entry_date": entryDate}
		}),
		newUsageCase(testdb.QuestionHistories, "user_id", func(p usageParents) map[string]any {
			return map[string]any{
				"course_id": p.course, "unit_id": p.unit, "question_id": p.question,
				"question_choice_id": p.choice, "task_id": p.task, "answered_at": entryDate,
			}
		}),
		newUsageCase(testdb.UserOverallQuestionStats, "user_id", fixed(map[string]any{})),
		newUsageCase(testdb.UserSubjectQuestionStats, "user_id", func(p usageParents) map[string]any {
			return map[string]any{"subject_id": p.subject}
		}),
		newUsageCase(testdb.UserUnitQuestionStats, "user_id", func(p usageParents) map[string]any {
			return map[string]any{"course_id": p.course, "unit_id": p.unit}
		}),
	}
}

// operationCases は、プロフィール・担当・操作の記録の表のケースです。
func operationCases() []usageCase {
	return []usageCase{
		newUsageCase(testdb.UserPersonalInfos, "user_id", fixed(map[string]any{})),
		newUsageCase(testdb.TeacherPermissions, "user_id", fixed(map[string]any{})),
		newUsageCase(testdb.TeacherGrades, "user_id", func(p usageParents) map[string]any {
			return map[string]any{"grade_id": p.grade}
		}),
		newUsageCase(testdb.TeacherSchoolClasses, "user_id", func(p usageParents) map[string]any {
			return map[string]any{"school_class_id": p.schoolClass, "role": 0}
		}),
		newUsageCase(testdb.ImportHistories, "user_id", fixed(map[string]any{"file_name": "a.csv"})),
		newUsageCase(testdb.Announcements, "publisher_id",
			fixed(map[string]any{"title": "お知らせ", "content": "内容"})),
		newUsageCase(testdb.AnnouncementTargets, "user_id", func(p usageParents) map[string]any {
			return map[string]any{"announcement_id": p.announcement}
		}),
	}
}

// relationCases は、利用者を指す列が2つある表のケースです。
func relationCases() []usageCase {
	notification := func(column, other string) usageCase {
		return newUsageCase(testdb.TeacherNotifications, column, func(p usageParents) map[string]any {
			return map[string]any{other: p.other, "email": "a@example.com"}
		})
	}
	interview := func(column, other string) usageCase {
		return newUsageCase(testdb.InterviewRequests, column, func(p usageParents) map[string]any {
			return map[string]any{
				other: p.other, "initiator_id": p.other, "initiator_role": 1, "reason_detail": "相談",
			}
		})
	}

	return []usageCase{
		notification("sender_user_id", "receiver_user_id"),
		notification("receiver_user_id", "sender_user_id"),
		newUsageCase(testdb.SchoolClassRequests, "applicant_id", func(p usageParents) map[string]any {
			return map[string]any{"grade_id": p.grade, "action": 0}
		}),
		newUsageCase(testdb.SchoolClassRequests, "approver_id", func(p usageParents) map[string]any {
			return map[string]any{"grade_id": p.grade, "action": 0, "applicant_id": p.other}
		}),
		interview("student_id", "teacher_id"),
		interview("teacher_id", "student_id"),
	}
}

// insertUsage は、userID が利用者の列に入った行を作ります。
func insertUsage(t *testing.T, p usageParents, c usageCase, userID uint, extra map[string]any) {
	t.Helper()

	values := c.values(p)
	values[c.column] = userID
	for column, value := range extra {
		values[column] = value
	}
	testdb.Insert(t, p.tx, c.table, values)
}

func TestAccountRepository_ExistsUsageData(t *testing.T) {
	p := newUsageParents(t)
	repo := gormrepo.NewAccountRepository(p.tx)
	ctx := context.Background()
	exists := func(t *testing.T, userID uint) bool {
		t.Helper()

		got, err := repo.ExistsUsageData(ctx, userID)
		if err != nil {
			t.Fatalf("ExistsUsageData() error = %v", err)
		}

		return got
	}

	t.Run("利用データが無ければfalse", func(t *testing.T) {
		if exists(t, p.insertUser(t, nil)) {
			t.Error("ExistsUsageData() = true, want false")
		}
	})

	cases := usageCases()
	if len(cases) != 22 {
		t.Fatalf("確認対象の数 = %d, want 22", len(cases))
	}
	for _, c := range cases {
		t.Run(c.name+"に行があればtrue", func(t *testing.T) {
			userID := p.insertUser(t, nil)
			insertUsage(t, p, c, userID, nil)

			if !exists(t, userID) {
				t.Error("ExistsUsageData() = false, want true")
			}
		})
	}

	t.Run("DBの失敗はエラー", func(t *testing.T) {
		canceled, cancel := context.WithCancel(ctx)
		cancel()

		if _, err := gormrepo.NewAccountRepository(p.db).ExistsUsageData(canceled, 1); err == nil {
			t.Error("error = nil, want error")
		}
	})
}

// goals・tasks 以外は、論理削除の列があっても削除済みの行を数える
func TestAccountRepository_ExistsUsageData_論理削除(t *testing.T) {
	p := newUsageParents(t)
	repo := gormrepo.NewAccountRepository(p.tx)
	deleted := map[string]any{"deleted_at": entryDate}
	softDeletable := map[testdb.Table]bool{
		testdb.Goals: false, testdb.Tasks: false,
		testdb.UserPersonalInfos: true, testdb.DraftTasks: true, testdb.StudyLogs: true,
		testdb.Reflections: true, testdb.QuestionHistories: true, testdb.ImportHistories: true,
	}

	for _, c := range usageCases() {
		want, ok := softDeletable[c.table]
		if !ok {
			continue
		}
		t.Run(c.name+"が削除済みだけの場合", func(t *testing.T) {
			userID := p.insertUser(t, nil)
			insertUsage(t, p, c, userID, deleted)

			got, err := repo.ExistsUsageData(context.Background(), userID)

			if err != nil || got != want {
				t.Errorf("ExistsUsageData() = %v, %v, want %v", got, err, want)
			}
		})
	}
}
