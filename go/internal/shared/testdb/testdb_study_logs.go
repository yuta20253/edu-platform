package testdb

// 学習ログのテーブルの CREATE TABLE 文です。定義はRails側の db/schema.rb と同じにします
// （インデックス名・外部キー名もRailsの命名規則による）。
const studyLogsDDL = "CREATE TABLE IF NOT EXISTS `study_logs` (" +
	"`id` bigint NOT NULL AUTO_INCREMENT," +
	"`user_id` bigint NOT NULL," +
	"`task_id` bigint NOT NULL," +
	"`started_at` datetime(6) NOT NULL," +
	"`ended_at` datetime(6) DEFAULT NULL," +
	"`duration_minutes` int DEFAULT NULL," +
	"`deleted_at` datetime(6) DEFAULT NULL," +
	"`created_at` datetime(6) NOT NULL," +
	"`updated_at` datetime(6) NOT NULL," +
	"`unit_id` bigint NOT NULL," +
	"`status` int NOT NULL DEFAULT '0'," +
	"PRIMARY KEY (`id`)," +
	"KEY `index_study_logs_on_task_id` (`task_id`)," +
	"KEY `index_study_logs_on_unit_id` (`unit_id`)," +
	"KEY `index_study_logs_on_user_id` (`user_id`)," +
	"CONSTRAINT `fk_rails_8baacbddb4` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`)," +
	"CONSTRAINT `fk_rails_c553991bc0` FOREIGN KEY (`unit_id`) REFERENCES `units` (`id`)," +
	"CONSTRAINT `fk_rails_38ee91a1a6` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)" +
	")" + tableOptions
