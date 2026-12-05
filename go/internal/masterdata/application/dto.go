package application

// HighSchoolRef は、他Contextへ渡す高校の属性です。
type HighSchoolRef struct {
	ID           uint
	Name         string
	PrefectureID uint
	SchoolCode   *string
	CSVManaged   bool
}

// GradeRef は、他Contextへ渡す学年の属性です。DisplayName は年次から導出した表示名です。
type GradeRef struct {
	ID           uint
	HighSchoolID uint
	Year         int
	DisplayName  string
}

// AddressRef は、他Contextへ渡す住所の属性です。都道府県は識別子と名称を含みます。
// 都道府県が未設定の住所では、PrefectureID・PrefectureName はいずれも nil になります。
type AddressRef struct {
	ID             uint
	PostalCode     string
	City           string
	Town           *string
	PrefectureID   *uint
	PrefectureName *string
}

// AddressCandidate は、他Contextへ渡す住所の候補です。都道府県の名称を含みます。
// 都道府県が未設定の住所では Prefecture が nil になります。
type AddressCandidate struct {
	ID         uint
	PostalCode string
	City       string
	Town       *string
	Prefecture *PrefectureRef
}

// PrefectureRef は、AddressCandidate に含まれる都道府県です。
type PrefectureRef struct {
	ID   uint
	Name string
}
