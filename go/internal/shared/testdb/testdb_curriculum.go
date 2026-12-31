package testdb

// 学習内容のテーブルの CREATE TABLE 文です。定義はRails側の db/schema.rb と同じにします
// （インデックス名・外部キー名もRailsの命名規則による）。
const (
	subjectsDDL = "CREATE TABLE IF NOT EXISTS `subjects` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`name` varchar(255) NOT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)" +
		")" + tableOptions
	coursesDDL = "CREATE TABLE IF NOT EXISTS `courses` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`subject_id` bigint DEFAULT NULL," +
		"`level_number` int NOT NULL DEFAULT '1'," +
		"`level_name` varchar(255) NOT NULL," +
		"`description` text," +
		"`deleted_at` datetime(6) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_courses_on_subject_id` (`subject_id`)" +
		")" + tableOptions
	unitsDDL = "CREATE TABLE IF NOT EXISTS `units` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`course_id` bigint NOT NULL," +
		"`unit_name` varchar(255) NOT NULL," +
		"`deleted_at` datetime(6) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_units_on_course_id` (`course_id`)," +
		"CONSTRAINT `fk_rails_6c4c220fd7` FOREIGN KEY (`course_id`) REFERENCES `courses` (`id`)" +
		")" + tableOptions
	questionsDDL = "CREATE TABLE IF NOT EXISTS `questions` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`unit_id` bigint NOT NULL," +
		"`question_text` text NOT NULL," +
		"`correct_answer` text NOT NULL," +
		"`deleted_at` datetime(6) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_questions_on_unit_id` (`unit_id`)," +
		"CONSTRAINT `fk_rails_d0f0d006bb` FOREIGN KEY (`unit_id`) REFERENCES `units` (`id`)" +
		")" + tableOptions
	questionChoicesDDL = "CREATE TABLE IF NOT EXISTS `question_choices` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`question_id` bigint NOT NULL," +
		"`choice_number` int DEFAULT NULL," +
		"`choice_text` text," +
		"`deleted_at` datetime(6) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `index_question_choices_unique_choice_number` (`question_id`,`choice_number`)," +
		"KEY `index_question_choices_on_question_id` (`question_id`)," +
		"CONSTRAINT `fk_rails_e0c1562c5c` FOREIGN KEY (`question_id`)" +
		" REFERENCES `questions` (`id`)" +
		")" + tableOptions
	questionHintsDDL = "CREATE TABLE IF NOT EXISTS `question_hints` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`question_id` bigint NOT NULL," +
		"`step_number` int DEFAULT NULL," +
		"`hint_text` text," +
		"`deleted_at` datetime(6) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `index_question_hints_unique_step` (`question_id`,`step_number`)," +
		"KEY `index_question_hints_on_question_id` (`question_id`)," +
		"CONSTRAINT `fk_rails_3a1bbd2110` FOREIGN KEY (`question_id`)" +
		" REFERENCES `questions` (`id`)" +
		")" + tableOptions
	questionExplanationsDDL = "CREATE TABLE IF NOT EXISTS `question_explanations` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`question_id` bigint NOT NULL," +
		"`explanation_type` varchar(255) DEFAULT NULL," +
		"`explanation_text` text," +
		"`deleted_at` datetime(6) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_question_explanations_on_explanation_type` (`explanation_type`)," +
		"UNIQUE KEY `index_question_explanations_unique_type` (`question_id`,`explanation_type`)," +
		"KEY `index_question_explanations_on_question_id` (`question_id`)," +
		"CONSTRAINT `fk_rails_421a5de3c7` FOREIGN KEY (`question_id`)" +
		" REFERENCES `questions` (`id`)" +
		")" + tableOptions
)

// curriculumDefinition は、学習内容の table の CREATE TABLE 文と、外部キーの参照先のテーブルを返します。
//
// 概要:
// definition が学習内容のテーブルだと確かめてから呼びます。
//
// 引数:
//   - table: 学習内容のテーブル
//
// 戻り値:
//   - string: CREATE TABLE 文
//   - []Table: 参照先のテーブル
func curriculumDefinition(table Table) (string, []Table) {
	switch table {
	case Subjects:
		return subjectsDDL, nil
	case Courses:
		return coursesDDL, nil
	case Units:
		return unitsDDL, []Table{Courses}
	case Questions:
		return questionsDDL, []Table{Units}
	case QuestionChoices:
		return questionChoicesDDL, []Table{Questions}
	case QuestionHints:
		return questionHintsDDL, []Table{Questions}
	default:
		return questionExplanationsDDL, []Table{Questions}
	}
}
