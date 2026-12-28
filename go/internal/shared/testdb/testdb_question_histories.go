package testdb

// 解答履歴のテーブルの CREATE TABLE 文です。定義はRails側の db/schema.rb と同じにします
// （インデックス名・外部キー名もRailsの命名規則による）。
const questionHistoriesDDL = "CREATE TABLE IF NOT EXISTS `question_histories` (" +
	"`id` bigint NOT NULL AUTO_INCREMENT," +
	"`user_id` bigint NOT NULL," +
	"`course_id` bigint NOT NULL," +
	"`unit_id` bigint NOT NULL," +
	"`question_id` bigint NOT NULL," +
	"`question_choice_id` bigint NOT NULL," +
	"`answer_text` text," +
	"`time_spent_sec` int DEFAULT NULL," +
	"`is_correct` tinyint(1) NOT NULL DEFAULT '0'," +
	"`explanation_viewed` tinyint(1) NOT NULL DEFAULT '0'," +
	"`answered_at` datetime(6) NOT NULL," +
	"`deleted_at` datetime(6) DEFAULT NULL," +
	"`created_at` datetime(6) NOT NULL," +
	"`updated_at` datetime(6) NOT NULL," +
	"`task_id` bigint NOT NULL," +
	"PRIMARY KEY (`id`)," +
	"KEY `index_question_histories_on_course_id` (`course_id`)," +
	"KEY `index_question_histories_on_question_choice_id` (`question_choice_id`)," +
	"KEY `index_question_histories_on_question_id` (`question_id`)," +
	"KEY `index_question_histories_on_task_id` (`task_id`)," +
	"KEY `index_question_histories_on_unit_id` (`unit_id`)," +
	"KEY `index_question_histories_on_user_id_and_answered_at` (`user_id`,`answered_at`)," +
	"KEY `index_question_histories_on_user_id_and_course_id` (`user_id`,`course_id`)," +
	"KEY `index_question_histories_on_user_id_and_is_correct` (`user_id`,`is_correct`)," +
	"KEY `index_question_histories_on_user_id_and_question_id` (`user_id`,`question_id`)," +
	"UNIQUE KEY `idx_question_histories_unique_answer`" +
	" (`user_id`,`task_id`,`unit_id`,`question_id`)," +
	"KEY `index_question_histories_on_user_id` (`user_id`)," +
	"CONSTRAINT `fk_rails_da0bd8e8ed` FOREIGN KEY (`course_id`) REFERENCES `courses` (`id`)," +
	"CONSTRAINT `fk_rails_c06b31aa3a` FOREIGN KEY (`question_choice_id`)" +
	" REFERENCES `question_choices` (`id`)," +
	"CONSTRAINT `fk_rails_09c4b9fbbf` FOREIGN KEY (`question_id`)" +
	" REFERENCES `questions` (`id`)," +
	"CONSTRAINT `fk_rails_cd6d272f4b` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`)," +
	"CONSTRAINT `fk_rails_8cb2d37417` FOREIGN KEY (`unit_id`) REFERENCES `units` (`id`)," +
	"CONSTRAINT `fk_rails_6d57d3a89e` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)" +
	")" + tableOptions
