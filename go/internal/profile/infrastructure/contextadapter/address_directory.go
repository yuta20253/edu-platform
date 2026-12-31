// Package contextadapter は、他Contextが公開する参照操作を呼び出して、
// profile Context の application.AddressDirectory を実装します。
package contextadapter

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/profile/application"
)

type addressDirectory struct {
	masterData *masterdata.Context
}

// NewAddressDirectory は、master-data を参照する AddressDirectory を返します。
func NewAddressDirectory(masterDataContext *masterdata.Context) application.AddressDirectory {
	return &addressDirectory{masterData: masterDataContext}
}

// ExistsAddress は、指定した住所が存在するかを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: 住所の識別子
//
// 戻り値:
//   - bool: 存在すれば真
//   - error: 失敗の内容
func (d *addressDirectory) ExistsAddress(ctx context.Context, id uint) (bool, error) {
	refs, err := d.masterData.FindAddresses(ctx, []uint{id})
	if err != nil {
		return false, fmt.Errorf("住所の取得に失敗しました: %w", err)
	}

	return len(refs) > 0, nil
}

// FindAddressByID は、指定した住所を返します。
//
// 概要:
// 都道府県が未設定の住所では、PrefectureID・PrefectureName が nil のままです。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: 住所の識別子
//
// 戻り値:
//   - application.AddressView: 住所
//   - bool: 存在しない場合は偽
//   - error: 失敗の内容
func (d *addressDirectory) FindAddressByID(
	ctx context.Context,
	id uint,
) (application.AddressView, bool, error) {
	refs, err := d.masterData.FindAddresses(ctx, []uint{id})
	if err != nil {
		return application.AddressView{}, false, fmt.Errorf("住所の取得に失敗しました: %w", err)
	}

	if len(refs) == 0 {
		return application.AddressView{}, false, nil
	}

	ref := refs[0]

	return application.AddressView{
		ID:             ref.ID,
		PostalCode:     ref.PostalCode,
		City:           ref.City,
		Town:           ref.Town,
		PrefectureID:   ref.PrefectureID,
		PrefectureName: ref.PrefectureName,
	}, true, nil
}
