package testdb

// 認証が使うテーブルの CREATE TABLE 文です。定義はRails側の db/schema.rb と同じにします
// （インデックス名・外部キー名もRailsの命名規則による）。
// DDLが長いため、testdb.go から分けています。
const (
	schoolClassesDDL = "CREATE TABLE IF NOT EXISTS `school_classes` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`grade_id` bigint NOT NULL," +
		"`name` varchar(255) NOT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_school_classes_on_grade_id` (`grade_id`)," +
		"CONSTRAINT `fk_rails_dd2c130d97` FOREIGN KEY (`grade_id`) REFERENCES `grades` (`id`)" +
		")" + tableOptions
	userRolesDDL = "CREATE TABLE IF NOT EXISTS `user_roles` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`name` int NOT NULL DEFAULT '1'," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `index_user_roles_on_name` (`name`)" +
		")" + tableOptions
	usersDDL = "CREATE TABLE IF NOT EXISTS `users` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`email` varchar(255) NOT NULL," +
		"`encrypted_password` varchar(255) NOT NULL," +
		"`reset_password_token` varchar(255) DEFAULT NULL," +
		"`reset_password_sent_at` datetime(6) DEFAULT NULL," +
		"`remember_created_at` datetime(6) DEFAULT NULL," +
		"`name` varchar(100) DEFAULT NULL," +
		"`name_kana` varchar(100) DEFAULT NULL," +
		"`user_role_id` bigint DEFAULT NULL," +
		"`jti` varchar(255) NOT NULL," +
		"`deleted_at` datetime(6) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"`high_school_id` bigint DEFAULT NULL," +
		"`address_id` bigint DEFAULT NULL," +
		"`grade_id` bigint DEFAULT NULL," +
		"`password_reset_required` tinyint(1) NOT NULL DEFAULT '0'," +
		"`activated_at` datetime(6) DEFAULT NULL," +
		"`school_class_id` bigint DEFAULT NULL," +
		"`student_number` varchar(255) DEFAULT NULL," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `index_users_on_email` (`email`)," +
		"UNIQUE KEY `index_users_on_jti` (`jti`)," +
		"UNIQUE KEY `index_users_on_reset_password_token` (`reset_password_token`)," +
		"UNIQUE KEY `index_users_on_student_number` (`student_number`)," +
		"KEY `index_users_on_address_id` (`address_id`)," +
		"KEY `index_users_on_grade_id` (`grade_id`)," +
		"KEY `index_users_on_high_school_id` (`high_school_id`)," +
		"KEY `index_users_on_school_class_id` (`school_class_id`)," +
		"KEY `index_users_on_user_role_id` (`user_role_id`)," +
		"CONSTRAINT `fk_rails_eb2fc738e4` FOREIGN KEY (`address_id`) REFERENCES `addresses` (`id`)," +
		"CONSTRAINT `fk_rails_6bdbc6c887` FOREIGN KEY (`grade_id`) REFERENCES `grades` (`id`)," +
		"CONSTRAINT `fk_rails_b118942d0f` FOREIGN KEY (`high_school_id`)" +
		" REFERENCES `high_schools` (`id`)," +
		"CONSTRAINT `fk_rails_cd47c15ffb` FOREIGN KEY (`school_class_id`)" +
		" REFERENCES `school_classes` (`id`)," +
		"CONSTRAINT `fk_rails_fa83e8f093` FOREIGN KEY (`user_role_id`) REFERENCES `user_roles` (`id`)" +
		")" + tableOptions
)
