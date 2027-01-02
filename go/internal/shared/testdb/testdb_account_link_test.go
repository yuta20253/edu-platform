package testdb_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestCreateTables_AccountLinkTables(t *testing.T) {
	db := openScratchDB(t)
	// 参照先は呼び出しで指定しない。先に作られていなければ外部キーの定義でDDLが失敗する
	testdb.CreateTables(t, db, testdb.AccountLinkAudits, testdb.UserOverallQuestionStats,
		testdb.Reflections, testdb.UserSubjectQuestionStats, testdb.UserUnitQuestionStats,
		testdb.TeacherGrades, testdb.TeacherSchoolClasses, testdb.ImportHistories,
		testdb.TeacherNotifications, testdb.SchoolClassRequests, testdb.InterviewRequests,
		testdb.AnnouncementTargets, testdb.Announcements)

	tables := slices.Concat(
		auditAndStatsTables(), teacherTables(), requestTables(), announcementTables())
	if len(tables) != 13 {
		t.Fatalf("照合するテーブルの数 = %d, want 13", len(tables))
	}
	for _, tt := range tables {
		t.Run(tt.table, func(t *testing.T) {
			requireColumnDefinitions(t, db, tt.table, withCommonColumns(tt.columns))

			// 主キー以外の一意インデックスが、過不足なく一致することを確かめる
			want := map[string]bool{"id": true}
			for _, columns := range tt.uniques {
				want[columns] = true
			}
			if got := mustUniqueIndexColumns(t, db, tt.table); !maps.Equal(got, want) {
				t.Errorf("%sの一意インデックス = %v, want %v", tt.table, got, want)
			}
			if got := mustForeignKeys(t, db, tt.table); !maps.Equal(got, tt.fks) {
				t.Errorf("%sの外部キー = %v, want %v", tt.table, got, tt.fks)
			}
		})
	}

	t.Run("interview_requestsのactive_pair_keyは保存される生成列", func(t *testing.T) {
		requireActivePairKey(t, db)
	})
}

// withCommonColumns は、columns にどのテーブルにもある列を加えます。
func withCommonColumns(columns []usersColumn) []usersColumn {
	return append(slices.Clone(columns),
		required("id", "bigint"),
		required("created_at", "datetime(6)"),
		required("updated_at", "datetime(6)"))
}

func required(column, typ string) usersColumn {
	return usersColumn{column: column, typ: typ}
}

func nullable(column, typ string) usersColumn {
	return usersColumn{column: column, typ: typ, null: true}
}

func defaulted(column, typ, value string) usersColumn {
	return usersColumn{column: column, typ: typ, deflt: ptr(value)}
}

// auditAndStatsTables は、Railsの db/schema.rb の監査ログ・振り返り・成績のテーブルの定義です。
func auditAndStatsTables() []curriculumTable {
	stats := []usersColumn{
		nullable("total_questions", "int"), nullable("correct_questions", "int"),
		nullable("total_time_sec", "int"), nullable("accuracy_rate", "decimal(10,0)"),
		nullable("avg_time_sec", "decimal(10,0)"), required("user_id", "bigint"),
	}

	return []curriculumTable{
		{table: "account_link_audits", columns: []usersColumn{
			required("user_id", "bigint"), required("merged_user_id", "bigint"),
			required("student_number", "varchar(255)"), required("high_school_id", "bigint"),
			required("grade_id", "bigint"), nullable("school_class_id", "bigint"),
			required("result", "varchar(255)"),
		}, fks: map[string][2]string{"fk_rails_account_link_audits_user": {"user_id", "users"}}},
		{table: "user_overall_question_stats", columns: []usersColumn{
			required("user_id", "bigint"), defaulted("total_questions", "int", "0"),
			defaulted("correct_questions", "int", "0"), defaulted("total_time_sec", "int", "0"),
			defaulted("accuracy_rate", "decimal(5,2)", "0.00"),
			defaulted("avg_time_sec", "decimal(6,2)", "0.00"),
		}, uniques: []string{"user_id"},
			fks: map[string][2]string{"fk_rails_0c3392604a": {"user_id", "users"}}},
		{table: "reflections", columns: []usersColumn{
			required("user_id", "bigint"), required("course_id", "bigint"),
			required("note_text", "text"), required("entry_date", "date"),
			nullable("deleted_at", "datetime(6)"),
		}, fks: map[string][2]string{
			"fk_rails_a4f131b406": {"course_id", "courses"},
			"fk_rails_eecc3bd090": {"user_id", "users"},
		}},
		{table: "user_subject_question_stats",
			columns: append(slices.Clone(stats), required("subject_id", "bigint")),
			uniques: []string{"user_id,subject_id"},
			fks: map[string][2]string{
				"fk_rails_b8f257b25f": {"subject_id", "subjects"},
				"fk_rails_ad8b0171ed": {"user_id", "users"},
			}},
		{table: "user_unit_question_stats",
			columns: append(slices.Clone(stats),
				required("course_id", "bigint"), required("unit_id", "bigint")),
			uniques: []string{"user_id,course_id,unit_id"},
			fks: map[string][2]string{
				"fk_rails_188386951f": {"course_id", "courses"},
				"fk_rails_6368cf4d5e": {"unit_id", "units"},
				"fk_rails_943873c24e": {"user_id", "users"},
			}},
	}
}

// teacherTables は、Railsの db/schema.rb の教員の担当・取り込み・通知のテーブルの定義です。
func teacherTables() []curriculumTable {
	return []curriculumTable{
		{table: "teacher_grades", columns: []usersColumn{
			required("user_id", "bigint"), required("grade_id", "bigint"),
		}, uniques: []string{"user_id,grade_id"}, fks: map[string][2]string{
			"fk_rails_efe5146d39": {"grade_id", "grades"},
			"fk_rails_2076cc2733": {"user_id", "users"},
		}},
		{table: "teacher_school_classes", columns: []usersColumn{
			required("user_id", "bigint"), required("school_class_id", "bigint"),
			required("role", "int"),
		}, uniques: []string{"school_class_id", "user_id,school_class_id"}, fks: map[string][2]string{
			"fk_rails_3273aa39fc": {"school_class_id", "school_classes"},
			"fk_rails_7eed4afd0a": {"user_id", "users"},
		}},
		{table: "import_histories", columns: []usersColumn{
			required("user_id", "bigint"), nullable("unit_id", "bigint"),
			required("file_name", "varchar(255)"), nullable("file_size", "bigint"),
			nullable("content_type", "varchar(255)"), defaulted("status", "int", "0"),
			defaulted("total_count", "int", "0"), defaulted("success_count", "int", "0"),
			defaulted("error_count", "int", "0"), nullable("started_at", "datetime(6)"),
			nullable("finished_at", "datetime(6)"), nullable("deleted_at", "datetime(6)"),
			defaulted("mode", "int", "0"), defaulted("import_type", "int", "0"),
		}, fks: map[string][2]string{
			"fk_rails_dcda845ea6": {"unit_id", "units"},
			"fk_rails_9a766fd79b": {"user_id", "users"},
		}},
		{table: "teacher_notifications", columns: []usersColumn{
			required("sender_user_id", "bigint"), required("receiver_user_id", "bigint"),
			required("email", "varchar(255)"), nullable("sent_at", "datetime(6)"),
			defaulted("status", "varchar(255)", "pending"),
		}, fks: map[string][2]string{
			"fk_rails_b274d7cd1c": {"receiver_user_id", "users"},
			"fk_rails_15c8285b5a": {"sender_user_id", "users"},
		}},
	}
}

// requestTables は、Railsの db/schema.rb の申請と面談のテーブルの定義です。
func requestTables() []curriculumTable {
	return []curriculumTable{
		{table: "school_class_requests", columns: []usersColumn{
			nullable("school_class_id", "bigint"), required("applicant_id", "bigint"),
			nullable("approver_id", "bigint"), required("grade_id", "bigint"),
			required("action", "int"), defaulted("status", "int", "0"),
			nullable("name", "varchar(255)"), nullable("approved_at", "datetime(6)"),
			nullable("cancelled_at", "datetime(6)"), defaulted("lock_version", "int", "0"),
			nullable("reason", "text"),
		}, fks: map[string][2]string{
			"fk_rails_86afc2a94f": {"grade_id", "grades"},
			"fk_rails_409645a479": {"school_class_id", "school_classes"},
			"fk_rails_11ac10b029": {"applicant_id", "users"},
			"fk_rails_92921ec19d": {"approver_id", "users"},
		}},
		{table: "interview_requests", columns: []usersColumn{
			required("student_id", "bigint"), required("teacher_id", "bigint"),
			required("initiator_id", "bigint"), required("initiator_role", "int"),
			defaulted("status", "int", "0"), nullable("reason_category", "int"),
			required("reason_detail", "text"), nullable("scheduled_at", "datetime(6)"),
			nullable("completed_at", "datetime(6)"), nullable("cancelled_at", "datetime(6)"),
			nullable("cancelled_by_id", "bigint"), nullable("cancel_reason", "text"),
			defaulted("lock_version", "int", "0"), nullable("active_pair_key", "varchar(255)"),
		}, uniques: []string{"active_pair_key"}, fks: map[string][2]string{
			"fk_rails_e6f0ed3a03": {"cancelled_by_id", "users"},
			"fk_rails_fa3670379b": {"initiator_id", "users"},
			"fk_rails_8cdae9e763": {"student_id", "users"},
			"fk_rails_01734e4098": {"teacher_id", "users"},
		}},
	}
}

// announcementTables は、Railsの db/schema.rb のお知らせのテーブルの定義です。
func announcementTables() []curriculumTable {
	return []curriculumTable{
		{table: "announcements", columns: []usersColumn{
			required("title", "varchar(255)"), required("content", "text"),
			defaulted("status", "int", "0"), nullable("published_at", "datetime(6)"),
			required("publisher_id", "bigint"), nullable("scheduled_at", "datetime(6)"),
			defaulted("system_generated", "tinyint(1)", "0"),
		}, fks: map[string][2]string{"fk_rails_435957c7c2": {"publisher_id", "users"}}},
		{table: "announcement_targets", columns: []usersColumn{
			required("announcement_id", "bigint"), nullable("user_role_id", "bigint"),
			nullable("grade_id", "bigint"), nullable("high_school_id", "bigint"),
			nullable("user_id", "bigint"), defaulted("target_type", "int", "0"),
		}, fks: map[string][2]string{
			"fk_rails_51380429e3": {"announcement_id", "announcements"},
			"fk_rails_edc9169e0c": {"grade_id", "grades"},
			"fk_rails_7391663428": {"high_school_id", "high_schools"},
			"fk_rails_a2fb54027e": {"user_role_id", "user_roles"},
			"fk_rails_e7c4dc29ab": {"user_id", "users"},
		}},
	}
}

// requireActivePairKey は、interview_requests.active_pair_key が保存される生成列であることを確かめます。
func requireActivePairKey(t *testing.T, db *gorm.DB) {
	t.Helper()

	var got struct {
		Extra      string `gorm:"column:EXTRA"`
		Expression string `gorm:"column:GENERATION_EXPRESSION"`
	}
	err := db.Raw(
		"SELECT EXTRA, GENERATION_EXPRESSION FROM information_schema.COLUMNS" +
			" WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'interview_requests'" +
			" AND COLUMN_NAME = 'active_pair_key'",
	).Scan(&got).Error
	if err != nil {
		t.Fatalf("生成列の定義の取得に失敗しました: %v", err)
	}

	if got.Extra != "STORED GENERATED" {
		t.Errorf("EXTRA = %q, want STORED GENERATED", got.Extra)
	}
	for _, want := range []string{"(0,1,2)", "`student_id`", "`teacher_id`"} {
		if !strings.Contains(got.Expression, want) {
			t.Errorf("生成式 = %q, want %qを含む", got.Expression, want)
		}
	}
}
