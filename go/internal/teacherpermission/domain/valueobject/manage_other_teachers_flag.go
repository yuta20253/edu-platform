package valueobject

// ManageOtherTeachersFlag は、他の教員の権限を管理できるかを表します。
type ManageOtherTeachersFlag struct {
	value bool
}

// NewManageOtherTeachersFlag は ManageOtherTeachersFlag を生成します。
// bool は真偽値以外を取り得ないため、エラーは返しません。
func NewManageOtherTeachersFlag(raw bool) ManageOtherTeachersFlag {
	return ManageOtherTeachersFlag{value: raw}
}

// CanManage は、他の教員を管理できるかを返します。
//
// 戻り値:
//   - bool: 管理できれば真
func (f ManageOtherTeachersFlag) CanManage() bool {
	return f.value
}
