package testdb

import "testing"

// アカウント連携の監査ログのテーブルの CREATE TABLE 文です。定義はRails側の db/schema.rb と同じにします。
const accountLinkAuditsDDL = "CREATE TABLE IF NOT EXISTS `account_link_audits` (" +
	"`id` bigint NOT NULL AUTO_INCREMENT," +
	"`user_id` bigint NOT NULL," +
	"`merged_user_id` bigint NOT NULL," +
	"`student_number` varchar(255) NOT NULL," +
	"`high_school_id` bigint NOT NULL," +
	"`grade_id` bigint NOT NULL," +
	"`school_class_id` bigint DEFAULT NULL," +
	"`result` varchar(255) NOT NULL," +
	"`created_at` datetime(6) NOT NULL," +
	"`updated_at` datetime(6) NOT NULL," +
	"PRIMARY KEY (`id`)," +
	"KEY `index_account_link_audits_on_user_id` (`user_id`)," +
	"CONSTRAINT `fk_rails_account_link_audits_user` FOREIGN KEY (`user_id`)" +
	" REFERENCES `users` (`id`)" +
	")" + tableOptions

// accountLinkDefinition は、アカウント連携で使う table の CREATE TABLE 文と、外部キーの参照先のテーブルを返します。
//
// 引数:
//   - t: 実行中のテスト
//   - table: テーブル
//
// 戻り値:
//   - string: CREATE TABLE 文
//   - []Table: 参照先のテーブル
func accountLinkDefinition(t testing.TB, table Table) (string, []Table) {
	t.Helper()

	if table == AccountLinkAudits {
		return accountLinkAuditsDDL, []Table{Users}
	}

	return usageDataDefinition(t, table)
}
