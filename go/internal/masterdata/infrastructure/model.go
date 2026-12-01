// Package infrastructure は、master-data Context が所有するマスタ（都道府県・住所・高校・学年）を
// 読む検索関数を提供します。
package infrastructure

import "time"

// GORMモデルは非公開の型名（xxxModel）のため、既定の命名規則では xxx_models となりテーブル名と一致しない。
// 各モデルに TableName を定義してテーブル名を指定する。

// prefectureModel は prefectures テーブルとの対応を表します。
type prefectureModel struct {
	ID   uint
	Name string
}

// TableName は対応するテーブル名を返します。
func (prefectureModel) TableName() string { return "prefectures" }

// addressModel は addresses テーブルとの対応を表します。
type addressModel struct {
	ID           uint
	PostalCode   string
	City         string
	Town         *string
	PrefectureID *uint
	// 本Contextは住所の削除操作を持たず、論理削除済みも返す検索があるため、
	// deleted_at IS NULL を自動付与する gorm.DeletedAt を使わない
	DeletedAt *time.Time
}

// TableName は対応するテーブル名を返します。
func (addressModel) TableName() string { return "addresses" }

// highSchoolModel は high_schools テーブルとの対応を表します。
type highSchoolModel struct {
	ID           uint
	Name         string
	PrefectureID uint
	SchoolCode   *string
	CSVManaged   bool `gorm:"column:csv_managed"`
}

// TableName は対応するテーブル名を返します。
func (highSchoolModel) TableName() string { return "high_schools" }

// gradeModel は grades テーブルとの対応を表します。
type gradeModel struct {
	ID           uint
	HighSchoolID uint
	Year         int
}

// TableName は対応するテーブル名を返します。
func (gradeModel) TableName() string { return "grades" }

// PrefectureRow は、都道府県の検索が返す行です。
type PrefectureRow struct {
	ID   uint
	Name string
}

// AddressRow は、住所の属性の取得が返す行です。
type AddressRow struct {
	ID           uint
	PostalCode   string
	City         string
	Town         *string
	PrefectureID *uint
}

// AddressWithPrefectureRow は、住所の検索が返す、都道府県名を含む行です。
// 都道府県が無い住所では PrefectureName が nil になります。
type AddressWithPrefectureRow struct {
	ID             uint
	PostalCode     string
	City           string
	Town           *string
	PrefectureID   *uint
	PrefectureName *string
}

// HighSchoolRow は、高校の検索が返す行です。
type HighSchoolRow struct {
	ID           uint
	Name         string
	PrefectureID uint
	SchoolCode   *string
	CSVManaged   bool `gorm:"column:csv_managed"`
}

// GradeRow は、学年の検索が返す行です。
type GradeRow struct {
	ID           uint
	HighSchoolID uint
	Year         int
}
