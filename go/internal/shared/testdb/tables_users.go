package testdb

// Addresses は addresses テーブルです（prefectures が必要です）。
var Addresses = Table{Name: "addresses", DDL: "CREATE TABLE IF NOT EXISTS addresses (" +
	"id bigint NOT NULL AUTO_INCREMENT PRIMARY KEY, " +
	"postal_code varchar(8) NOT NULL, city varchar(50) NOT NULL, " +
	"town varchar(50), street_address varchar(100), deleted_at datetime(6), " +
	"created_at datetime(6) NOT NULL, updated_at datetime(6) NOT NULL, " +
	"prefecture_id bigint, " +
	"KEY index_addresses_on_prefecture_id (prefecture_id), " +
	"CONSTRAINT fk_rails_addresses_prefecture FOREIGN KEY (prefecture_id) " +
	"REFERENCES prefectures (id))" + tableOptions}

// SchoolClasses は school_classes テーブルです（grades が必要です）。
var SchoolClasses = Table{Name: "school_classes", DDL: "CREATE TABLE IF NOT EXISTS " +
	"school_classes (" +
	"id bigint NOT NULL AUTO_INCREMENT PRIMARY KEY, " +
	"grade_id bigint NOT NULL, name varchar(255) NOT NULL, " +
	"created_at datetime(6) NOT NULL, updated_at datetime(6) NOT NULL, " +
	"KEY index_school_classes_on_grade_id (grade_id), " +
	"CONSTRAINT fk_rails_school_classes_grade FOREIGN KEY (grade_id) " +
	"REFERENCES grades (id))" + tableOptions}

// UserRoles は user_roles テーブルです。
var UserRoles = Table{Name: "user_roles", DDL: "CREATE TABLE IF NOT EXISTS user_roles (" +
	"id bigint NOT NULL AUTO_INCREMENT PRIMARY KEY, " +
	"name int NOT NULL DEFAULT 1, " +
	"created_at datetime(6) NOT NULL, updated_at datetime(6) NOT NULL, " +
	"UNIQUE KEY index_user_roles_on_name (name))" + tableOptions}

// Users は users テーブルです。
// addresses・grades・high_schools・school_classes・user_roles が必要です。
var Users = Table{Name: "users", DDL: "CREATE TABLE IF NOT EXISTS users (" +
	"id bigint NOT NULL AUTO_INCREMENT PRIMARY KEY, " +
	"email varchar(255) NOT NULL, encrypted_password varchar(255) NOT NULL, " +
	"reset_password_token varchar(255), reset_password_sent_at datetime(6), " +
	"remember_created_at datetime(6), name varchar(100), name_kana varchar(100), " +
	"user_role_id bigint, jti varchar(255) NOT NULL, deleted_at datetime(6), " +
	"created_at datetime(6) NOT NULL, updated_at datetime(6) NOT NULL, " +
	"high_school_id bigint, address_id bigint, grade_id bigint, " +
	"password_reset_required tinyint(1) NOT NULL DEFAULT 0, activated_at datetime(6), " +
	"school_class_id bigint, student_number varchar(255), " +
	"KEY index_users_on_address_id (address_id), " +
	"UNIQUE KEY index_users_on_email (email), " +
	"KEY index_users_on_grade_id (grade_id), " +
	"KEY index_users_on_high_school_id (high_school_id), " +
	"UNIQUE KEY index_users_on_jti (jti), " +
	"UNIQUE KEY index_users_on_reset_password_token (reset_password_token), " +
	"KEY index_users_on_school_class_id (school_class_id), " +
	"UNIQUE KEY index_users_on_student_number (student_number), " +
	"KEY index_users_on_user_role_id (user_role_id), " +
	"CONSTRAINT fk_rails_users_address FOREIGN KEY (address_id) REFERENCES addresses (id), " +
	"CONSTRAINT fk_rails_users_grade FOREIGN KEY (grade_id) REFERENCES grades (id), " +
	"CONSTRAINT fk_rails_users_high_school FOREIGN KEY (high_school_id) " +
	"REFERENCES high_schools (id), " +
	"CONSTRAINT fk_rails_users_school_class FOREIGN KEY (school_class_id) " +
	"REFERENCES school_classes (id), " +
	"CONSTRAINT fk_rails_users_user_role FOREIGN KEY (user_role_id) REFERENCES user_roles (id))" +
	tableOptions}
