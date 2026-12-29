package testdb

// 下書きタスクのテーブルの CREATE TABLE 文です。定義はRails側の db/schema.rb と同じにします
// （インデックス名・外部キー名もRailsの命名規則による）。
const (
	draftTasksDDL = "CREATE TABLE IF NOT EXISTS `draft_tasks` (" +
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
		"KEY `index_draft_tasks_on_goal_id` (`goal_id`)," +
		"KEY `index_draft_tasks_on_user_id` (`user_id`)," +
		"CONSTRAINT `fk_rails_197f729b8f` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)," +
		"CONSTRAINT `fk_rails_a27c7e1dda` FOREIGN KEY (`goal_id`) REFERENCES `goals` (`id`)" +
		")" + tableOptions
	draftTaskUnitsDDL = "CREATE TABLE IF NOT EXISTS `draft_task_units` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`draft_task_id` bigint NOT NULL," +
		"`unit_id` bigint NOT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `index_draft_task_units_on_draft_task_id_and_unit_id` (`draft_task_id`,`unit_id`)," +
		"KEY `index_draft_task_units_on_draft_task_id` (`draft_task_id`)," +
		"KEY `index_draft_task_units_on_unit_id` (`unit_id`)," +
		"CONSTRAINT `fk_rails_26879cca26` FOREIGN KEY (`draft_task_id`)" +
		" REFERENCES `draft_tasks` (`id`)," +
		"CONSTRAINT `fk_rails_795346e356` FOREIGN KEY (`unit_id`) REFERENCES `units` (`id`)" +
		")" + tableOptions
)
