package testdb

import "testing"

// アカウント連携で利用データの有無を調べるテーブルのうち、他の機能の定義に無いものの CREATE TABLE 文です。
// 定義はRails側の db/schema.rb と同じにします（インデックス名・外部キー名もRailsの命名規則による）。
const (
	userOverallQuestionStatsDDL = "CREATE TABLE IF NOT EXISTS `user_overall_question_stats` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`user_id` bigint NOT NULL," +
		"`total_questions` int NOT NULL DEFAULT '0'," +
		"`correct_questions` int NOT NULL DEFAULT '0'," +
		"`total_time_sec` int NOT NULL DEFAULT '0'," +
		"`accuracy_rate` decimal(5,2) NOT NULL DEFAULT '0.00'," +
		"`avg_time_sec` decimal(6,2) NOT NULL DEFAULT '0.00'," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `index_user_overall_question_stats_on_user_id` (`user_id`)," +
		"CONSTRAINT `fk_rails_0c3392604a` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)" +
		")" + tableOptions
	reflectionsDDL = "CREATE TABLE IF NOT EXISTS `reflections` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`user_id` bigint NOT NULL," +
		"`course_id` bigint NOT NULL," +
		"`note_text` text NOT NULL," +
		"`entry_date` date NOT NULL," +
		"`deleted_at` datetime(6) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_reflections_on_course_id` (`course_id`)," +
		"KEY `index_reflections_on_user_id` (`user_id`)," +
		"CONSTRAINT `fk_rails_a4f131b406` FOREIGN KEY (`course_id`) REFERENCES `courses` (`id`)," +
		"CONSTRAINT `fk_rails_eecc3bd090` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)" +
		")" + tableOptions
	userSubjectQuestionStatsDDL = "CREATE TABLE IF NOT EXISTS `user_subject_question_stats` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`user_id` bigint NOT NULL," +
		"`subject_id` bigint NOT NULL," +
		"`total_questions` int DEFAULT NULL," +
		"`correct_questions` int DEFAULT NULL," +
		"`total_time_sec` int DEFAULT NULL," +
		"`accuracy_rate` decimal(10,0) DEFAULT NULL," +
		"`avg_time_sec` decimal(10,0) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_user_subject_question_stats_on_subject_id` (`subject_id`)," +
		"UNIQUE KEY `index_user_subject_question_stats_on_user_id_and_subject_id`" +
		" (`user_id`,`subject_id`)," +
		"KEY `index_user_subject_question_stats_on_user_id` (`user_id`)," +
		"CONSTRAINT `fk_rails_b8f257b25f` FOREIGN KEY (`subject_id`) REFERENCES `subjects` (`id`)," +
		"CONSTRAINT `fk_rails_ad8b0171ed` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)" +
		")" + tableOptions
	userUnitQuestionStatsDDL = "CREATE TABLE IF NOT EXISTS `user_unit_question_stats` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`user_id` bigint NOT NULL," +
		"`course_id` bigint NOT NULL," +
		"`unit_id` bigint NOT NULL," +
		"`total_questions` int DEFAULT NULL," +
		"`correct_questions` int DEFAULT NULL," +
		"`total_time_sec` int DEFAULT NULL," +
		"`accuracy_rate` decimal(10,0) DEFAULT NULL," +
		"`avg_time_sec` decimal(10,0) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_user_unit_question_stats_on_course_id` (`course_id`)," +
		"KEY `index_user_unit_question_stats_on_unit_id` (`unit_id`)," +
		"UNIQUE KEY `index_user_unit_stats_unique` (`user_id`,`course_id`,`unit_id`)," +
		"KEY `index_user_unit_question_stats_on_user_id` (`user_id`)," +
		"CONSTRAINT `fk_rails_188386951f` FOREIGN KEY (`course_id`) REFERENCES `courses` (`id`)," +
		"CONSTRAINT `fk_rails_6368cf4d5e` FOREIGN KEY (`unit_id`) REFERENCES `units` (`id`)," +
		"CONSTRAINT `fk_rails_943873c24e` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)" +
		")" + tableOptions
	teacherGradesDDL = "CREATE TABLE IF NOT EXISTS `teacher_grades` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`user_id` bigint NOT NULL," +
		"`grade_id` bigint NOT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_teacher_grades_on_grade_id` (`grade_id`)," +
		"UNIQUE KEY `index_teacher_grades_on_user_id_and_grade_id` (`user_id`,`grade_id`)," +
		"KEY `index_teacher_grades_on_user_id` (`user_id`)," +
		"CONSTRAINT `fk_rails_efe5146d39` FOREIGN KEY (`grade_id`) REFERENCES `grades` (`id`)," +
		"CONSTRAINT `fk_rails_2076cc2733` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)" +
		")" + tableOptions
	teacherSchoolClassesDDL = "CREATE TABLE IF NOT EXISTS `teacher_school_classes` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`user_id` bigint NOT NULL," +
		"`school_class_id` bigint NOT NULL," +
		"`role` int NOT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_teacher_school_classes_on_school_class_id` (`school_class_id`)," +
		"UNIQUE KEY `index_teacher_school_classes_on_school_class_id_homeroom` (`school_class_id`)," +
		"UNIQUE KEY `index_teacher_school_classes_on_user_id_and_school_class_id`" +
		" (`user_id`,`school_class_id`)," +
		"KEY `index_teacher_school_classes_on_user_id` (`user_id`)," +
		"CONSTRAINT `fk_rails_3273aa39fc` FOREIGN KEY (`school_class_id`)" +
		" REFERENCES `school_classes` (`id`)," +
		"CONSTRAINT `fk_rails_7eed4afd0a` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)" +
		")" + tableOptions
	importHistoriesDDL = "CREATE TABLE IF NOT EXISTS `import_histories` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`user_id` bigint NOT NULL," +
		"`unit_id` bigint DEFAULT NULL," +
		"`file_name` varchar(255) NOT NULL," +
		"`file_size` bigint DEFAULT NULL," +
		"`content_type` varchar(255) DEFAULT NULL," +
		"`status` int NOT NULL DEFAULT '0'," +
		"`total_count` int NOT NULL DEFAULT '0'," +
		"`success_count` int NOT NULL DEFAULT '0'," +
		"`error_count` int NOT NULL DEFAULT '0'," +
		"`started_at` datetime(6) DEFAULT NULL," +
		"`finished_at` datetime(6) DEFAULT NULL," +
		"`deleted_at` datetime(6) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"`mode` int NOT NULL DEFAULT '0'," +
		"`import_type` int NOT NULL DEFAULT '0'," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_import_histories_on_unit_id` (`unit_id`)," +
		"KEY `index_import_histories_on_user_id` (`user_id`)," +
		"CONSTRAINT `fk_rails_dcda845ea6` FOREIGN KEY (`unit_id`) REFERENCES `units` (`id`)," +
		"CONSTRAINT `fk_rails_9a766fd79b` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)" +
		")" + tableOptions
	announcementsDDL = "CREATE TABLE IF NOT EXISTS `announcements` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`title` varchar(255) NOT NULL," +
		"`content` text NOT NULL," +
		"`status` int NOT NULL DEFAULT '0'," +
		"`published_at` datetime(6) DEFAULT NULL," +
		"`publisher_id` bigint NOT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"`scheduled_at` datetime(6) DEFAULT NULL," +
		"`system_generated` tinyint(1) NOT NULL DEFAULT '0'," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_announcements_on_publisher_id` (`publisher_id`)," +
		"KEY `index_announcements_on_status_and_scheduled_at` (`status`,`scheduled_at`)," +
		"CONSTRAINT `fk_rails_435957c7c2` FOREIGN KEY (`publisher_id`) REFERENCES `users` (`id`)" +
		")" + tableOptions
	teacherNotificationsDDL = "CREATE TABLE IF NOT EXISTS `teacher_notifications` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`sender_user_id` bigint NOT NULL," +
		"`receiver_user_id` bigint NOT NULL," +
		"`email` varchar(255) NOT NULL," +
		"`sent_at` datetime(6) DEFAULT NULL," +
		"`status` varchar(255) NOT NULL DEFAULT 'pending'," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_teacher_notifications_on_receiver_user_id` (`receiver_user_id`)," +
		"KEY `index_teacher_notifications_on_sender_user_id` (`sender_user_id`)," +
		"CONSTRAINT `fk_rails_b274d7cd1c` FOREIGN KEY (`receiver_user_id`) REFERENCES `users` (`id`)," +
		"CONSTRAINT `fk_rails_15c8285b5a` FOREIGN KEY (`sender_user_id`) REFERENCES `users` (`id`)" +
		")" + tableOptions
	schoolClassRequestsDDL = "CREATE TABLE IF NOT EXISTS `school_class_requests` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`school_class_id` bigint DEFAULT NULL," +
		"`applicant_id` bigint NOT NULL," +
		"`approver_id` bigint DEFAULT NULL," +
		"`grade_id` bigint NOT NULL," +
		"`action` int NOT NULL," +
		"`status` int NOT NULL DEFAULT '0'," +
		"`name` varchar(255) DEFAULT NULL," +
		"`approved_at` datetime(6) DEFAULT NULL," +
		"`cancelled_at` datetime(6) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"`lock_version` int NOT NULL DEFAULT '0'," +
		"`reason` text," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_school_class_requests_on_applicant_id` (`applicant_id`)," +
		"KEY `index_school_class_requests_on_approver_id` (`approver_id`)," +
		"KEY `index_school_class_requests_on_grade_id` (`grade_id`)," +
		"KEY `index_school_class_requests_on_school_class_id` (`school_class_id`)," +
		"CONSTRAINT `fk_rails_86afc2a94f` FOREIGN KEY (`grade_id`) REFERENCES `grades` (`id`)," +
		"CONSTRAINT `fk_rails_409645a479` FOREIGN KEY (`school_class_id`)" +
		" REFERENCES `school_classes` (`id`)," +
		"CONSTRAINT `fk_rails_11ac10b029` FOREIGN KEY (`applicant_id`) REFERENCES `users` (`id`)," +
		"CONSTRAINT `fk_rails_92921ec19d` FOREIGN KEY (`approver_id`) REFERENCES `users` (`id`)" +
		")" + tableOptions
	interviewRequestsDDL = "CREATE TABLE IF NOT EXISTS `interview_requests` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`student_id` bigint NOT NULL," +
		"`teacher_id` bigint NOT NULL," +
		"`initiator_id` bigint NOT NULL," +
		"`initiator_role` int NOT NULL," +
		"`status` int NOT NULL DEFAULT '0'," +
		"`reason_category` int DEFAULT NULL," +
		"`reason_detail` text NOT NULL," +
		"`scheduled_at` datetime(6) DEFAULT NULL," +
		"`completed_at` datetime(6) DEFAULT NULL," +
		"`cancelled_at` datetime(6) DEFAULT NULL," +
		"`cancelled_by_id` bigint DEFAULT NULL," +
		"`cancel_reason` text," +
		"`lock_version` int NOT NULL DEFAULT '0'," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"`active_pair_key` varchar(255)" +
		" GENERATED ALWAYS AS ((case when (`status` in (0,1,2))" +
		" then concat(`student_id`,_utf8mb4'-',`teacher_id`) else NULL end)) STORED," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `index_interview_requests_on_active_pair_key` (`active_pair_key`)," +
		"KEY `index_interview_requests_on_cancelled_by_id` (`cancelled_by_id`)," +
		"KEY `index_interview_requests_on_initiator_id` (`initiator_id`)," +
		"KEY `index_interview_requests_on_student_teacher_status` (`student_id`,`teacher_id`,`status`)," +
		"KEY `index_interview_requests_on_student_id` (`student_id`)," +
		"KEY `index_interview_requests_on_teacher_id` (`teacher_id`)," +
		"CONSTRAINT `fk_rails_e6f0ed3a03` FOREIGN KEY (`cancelled_by_id`) REFERENCES `users` (`id`)," +
		"CONSTRAINT `fk_rails_fa3670379b` FOREIGN KEY (`initiator_id`) REFERENCES `users` (`id`)," +
		"CONSTRAINT `fk_rails_8cdae9e763` FOREIGN KEY (`student_id`) REFERENCES `users` (`id`)," +
		"CONSTRAINT `fk_rails_01734e4098` FOREIGN KEY (`teacher_id`) REFERENCES `users` (`id`)" +
		")" + tableOptions
	announcementTargetsDDL = "CREATE TABLE IF NOT EXISTS `announcement_targets` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`announcement_id` bigint NOT NULL," +
		"`user_role_id` bigint DEFAULT NULL," +
		"`grade_id` bigint DEFAULT NULL," +
		"`high_school_id` bigint DEFAULT NULL," +
		"`user_id` bigint DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"`target_type` int NOT NULL DEFAULT '0'," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_announcement_targets_on_announcement_id` (`announcement_id`)," +
		"KEY `index_announcement_targets_on_grade_id` (`grade_id`)," +
		"KEY `index_announcement_targets_on_high_school_id` (`high_school_id`)," +
		"KEY `index_announcement_targets_on_target_type_and_high_school_id`" +
		" (`target_type`,`high_school_id`)," +
		"KEY `index_announcement_targets_on_user_id` (`user_id`)," +
		"KEY `index_announcement_targets_on_user_role_id` (`user_role_id`)," +
		"CONSTRAINT `fk_rails_51380429e3` FOREIGN KEY (`announcement_id`)" +
		" REFERENCES `announcements` (`id`)," +
		"CONSTRAINT `fk_rails_edc9169e0c` FOREIGN KEY (`grade_id`) REFERENCES `grades` (`id`)," +
		"CONSTRAINT `fk_rails_7391663428` FOREIGN KEY (`high_school_id`)" +
		" REFERENCES `high_schools` (`id`)," +
		"CONSTRAINT `fk_rails_a2fb54027e` FOREIGN KEY (`user_role_id`) REFERENCES `user_roles` (`id`)," +
		"CONSTRAINT `fk_rails_e7c4dc29ab` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)" +
		")" + tableOptions
)

// usageDataDefinition は、利用データの確認に使う table の CREATE TABLE 文と、外部キーの参照先のテーブルを返します。
//
// 概要:
// 定義の無いテーブルは t.Fatalf します。
//
// 引数:
//   - t: 実行中のテスト
//   - table: テーブル
//
// 戻り値:
//   - string: CREATE TABLE 文
//   - []Table: 参照先のテーブル
func usageDataDefinition(t testing.TB, table Table) (string, []Table) {
	t.Helper()

	switch table {
	case UserOverallQuestionStats:
		return userOverallQuestionStatsDDL, []Table{Users}
	case Reflections:
		return reflectionsDDL, []Table{Courses, Users}
	case UserSubjectQuestionStats:
		return userSubjectQuestionStatsDDL, []Table{Subjects, Users}
	case UserUnitQuestionStats:
		return userUnitQuestionStatsDDL, []Table{Courses, Units, Users}
	case TeacherGrades:
		return teacherGradesDDL, []Table{Grades, Users}
	case TeacherSchoolClasses:
		return teacherSchoolClassesDDL, []Table{SchoolClasses, Users}
	case ImportHistories:
		return importHistoriesDDL, []Table{Units, Users}
	case Announcements:
		return announcementsDDL, []Table{Users}
	case TeacherNotifications:
		return teacherNotificationsDDL, []Table{Users}
	case SchoolClassRequests:
		return schoolClassRequestsDDL, []Table{Grades, SchoolClasses, Users}
	case InterviewRequests:
		return interviewRequestsDDL, []Table{Users}
	case AnnouncementTargets:
		return announcementTargetsDDL, []Table{Announcements, Grades, HighSchools, UserRoles, Users}
	default:
		t.Fatalf("テーブル%sの定義がありません", table)

		return "", nil
	}
}
