package testdb

// 目標とタスクのテーブルの CREATE TABLE 文です。定義はRails側の db/schema.rb と同じにします
// （インデックス名・外部キー名もRailsの命名規則による）。
const (
	goalsDDL = "CREATE TABLE IF NOT EXISTS `goals` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`user_id` bigint NOT NULL," +
		"`title` varchar(255) NOT NULL," +
		"`description` text," +
		"`due_date` date DEFAULT NULL," +
		"`status` int NOT NULL DEFAULT '0'," +
		"`deleted_at` datetime(6) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_goals_on_user_id` (`user_id`)," +
		"CONSTRAINT `fk_rails_c5fd9c8a38` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)" +
		")" + tableOptions
	tasksDDL = "CREATE TABLE IF NOT EXISTS `tasks` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`user_id` bigint NOT NULL," +
		"`goal_id` bigint DEFAULT NULL," +
		"`title` varchar(100) NOT NULL," +
		"`content` text NOT NULL," +
		"`priority` int NOT NULL DEFAULT '3'," +
		"`due_date` date DEFAULT NULL," +
		"`estimated_time` int DEFAULT NULL," +
		"`status` int NOT NULL DEFAULT '0'," +
		"`memo` text," +
		"`completed_at` datetime(6) DEFAULT NULL," +
		"`deleted_at` datetime(6) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_tasks_on_goal_id` (`goal_id`)," +
		"KEY `index_tasks_on_user_id` (`user_id`)," +
		"CONSTRAINT `fk_rails_4d2a9e4d7e` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)," +
		"CONSTRAINT `fk_rails_b118ee2886` FOREIGN KEY (`goal_id`) REFERENCES `goals` (`id`)" +
		")" + tableOptions
	taskUnitsDDL = "CREATE TABLE IF NOT EXISTS `task_units` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`task_id` bigint NOT NULL," +
		"`unit_id` bigint NOT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `index_task_units_on_task_id_and_unit_id` (`task_id`,`unit_id`)," +
		"KEY `index_task_units_on_task_id` (`task_id`)," +
		"KEY `index_task_units_on_unit_id` (`unit_id`)," +
		"CONSTRAINT `fk_rails_0f875a0717` FOREIGN KEY (`unit_id`) REFERENCES `units` (`id`)," +
		"CONSTRAINT `fk_rails_6b97036463` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`)" +
		")" + tableOptions
)
