package gormrepo_test

import (
	"context"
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

func usageCases() []usageCase {
	none := func(usageParents) map[string]any { return map[string]any{} }
	entryDate := time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)
	notification := func(column, other string) usageCase {
		return usageCase{
			name: "teacher_notifications." + column, table: testdb.TeacherNotifications, column: column,
			values: func(p usageParents) map[string]any {
				return map[string]any{other: p.other, "email": "a@example.com"}
			},
		}
	}
	classRequest := func(column string) usageCase {
		return usageCase{
			name: "school_class_requests." + column, table: testdb.SchoolClassRequests, column: column,
			values: func(p usageParents) map[string]any {
				values := map[string]any{"grade_id": p.grade, "action": 0}
				if column != "applicant_id" {
					values["applicant_id"] = p.other
				}

				return values
			},
		}
	}
	interview := func(column, other string) usageCase {
		return usageCase{
			name: "interview_requests." + column, table: testdb.InterviewRequests, column: column,
			values: func(p usageParents) map[string]any {
				return map[string]any{
					other: p.other, "initiator_id": p.other, "initiator_role": 1, "reason_detail": "相談",
				}
			},
		}
	}

	return []usageCase{
		{name: "user_personal_infos", table: testdb.UserPersonalInfos, column: "user_id", values: none},
		{name: "user_overall_question_stats", table: testdb.UserOverallQuestionStats, column: "user_id", values: none},
		{name: "teacher_permissions", table: testdb.TeacherPermissions, column: "user_id", values: none},
		{name: "goals", table: testdb.Goals, column: "user_id", values: func(usageParents) map[string]any {
			return map[string]any{"title": "目標"}
		}},
		{name: "draft_tasks", table: testdb.DraftTasks, column: "user_id", values: func(usageParents) map[string]any {
			return map[string]any{"title": "下書き", "content": "内容"}
		}},
		{name: "tasks", table: testdb.Tasks, column: "user_id", values: func(usageParents) map[string]any {
			return map[string]any{"title": "タスク", "content": "内容"}
		}},
		{name: "study_logs", table: testdb.StudyLogs, column: "user_id", values: func(p usageParents) map[string]any {
			return map[string]any{"task_id": p.task, "unit_id": p.unit, "started_at": entryDate}
		}},
		{name: "reflections", table: testdb.Reflections, column: "user_id", values: func(p usageParents) map[string]any {
			return map[string]any{"course_id": p.course, "note_text": "振り返り", "entry_date": entryDate}
		}},
		{
			name: "question_histories", table: testdb.QuestionHistories, column: "user_id",
			values: func(p usageParents) map[string]any {
				return map[string]any{
					"course_id": p.course, "unit_id": p.unit, "question_id": p.question,
					"question_choice_id": p.choice, "task_id": p.task, "answered_at": entryDate,
				}
			},
		},
		{
			name: "user_subject_question_stats", table: testdb.UserSubjectQuestionStats, column: "user_id",
			values: func(p usageParents) map[string]any { return map[string]any{"subject_id": p.subject} },
		},
		{
			name: "user_unit_question_stats", table: testdb.UserUnitQuestionStats, column: "user_id",
			values: func(p usageParents) map[string]any {
				return map[string]any{"course_id": p.course, "unit_id": p.unit}
			},
		},
		{name: "teacher_grades", table: testdb.TeacherGrades, column: "user_id", values: func(p usageParents) map[string]any {
			return map[string]any{"grade_id": p.grade}
		}},
		{
			name: "teacher_school_classes", table: testdb.TeacherSchoolClasses, column: "user_id",
			values: func(p usageParents) map[string]any {
				return map[string]any{"school_class_id": p.schoolClass, "role": 0}
			},
		},
		{name: "import_histories", table: testdb.ImportHistories, column: "user_id", values: func(usageParents) map[string]any {
			return map[string]any{"file_name": "a.csv"}
		}},
		{name: "announcements", table: testdb.Announcements, column: "publisher_id", values: func(usageParents) map[string]any {
			return map[string]any{"title": "お知らせ", "content": "内容"}
		}},
		notification("sender_user_id", "receiver_user_id"),
		notification("receiver_user_id", "sender_user_id"),
		classRequest("applicant_id"),
		classRequest("approver_id"),
		interview("student_id", "teacher_id"),
		interview("teacher_id", "student_id"),
		{
			name: "announcement_targets", table: testdb.AnnouncementTargets, column: "user_id",
			values: func(p usageParents) map[string]any {
				return map[string]any{"announcement_id": p.announcement}
			},
		},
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

	// goals・tasks 以外は、論理削除の列があっても削除済みの行を数える
	for _, c := range cases {
		switch c.table {
		case testdb.Goals, testdb.Tasks:
			t.Run(c.name+"が削除済みだけならfalse", func(t *testing.T) {
				userID := p.insertUser(t, nil)
				insertUsage(t, p, c, userID, map[string]any{"deleted_at": time.Now().UTC()})

				if exists(t, userID) {
					t.Error("ExistsUsageData() = true, want false")
				}
			})
		case testdb.UserPersonalInfos, testdb.DraftTasks, testdb.StudyLogs, testdb.Reflections,
			testdb.QuestionHistories, testdb.ImportHistories:
			t.Run(c.name+"が削除済みでもtrue", func(t *testing.T) {
				userID := p.insertUser(t, nil)
				insertUsage(t, p, c, userID, map[string]any{"deleted_at": time.Now().UTC()})

				if !exists(t, userID) {
					t.Error("ExistsUsageData() = false, want true")
				}
			})
		}
	}

	t.Run("DBの失敗はエラー", func(t *testing.T) {
		canceled, cancel := context.WithCancel(ctx)
		cancel()

		if _, err := gormrepo.NewAccountRepository(p.db).ExistsUsageData(canceled, 1); err == nil {
			t.Error("error = nil, want error")
		}
	})
}
