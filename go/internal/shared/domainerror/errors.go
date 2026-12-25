// Package domainerror は、複数のContextが共有するDomain Error（センチネルエラー）を定義します。
package domainerror

import "errors"

// ErrOptimisticLockConflict は、更新の条件に使った版が現在の版と一致せず、
// 他の利用者が先に更新したために更新が行われなかったことを表します。
// Repository実装が返し、UseCaseが409のAppErrorへ変換します。
var ErrOptimisticLockConflict = errors.New("他のユーザーによってデータが更新されています")
