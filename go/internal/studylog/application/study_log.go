package application

import "time"

// StudyLog は、単元の学習1回分の記録です。study_logs テーブルに対応します。
type StudyLog struct {
	ID              uint
	UserID          uint
	TaskID          uint
	UnitID          uint
	Status          StudyLogStatus
	StartedAt       time.Time
	EndedAt         *time.Time
	DurationMinutes *int
	// DeletedAt は gorm.DeletedAt にしません。削除済みの行も検索の対象にするためです。
	DeletedAt *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

// DailyStudyMinutes は、日本時間の暦日ごとの学習時間の合計です。
type DailyStudyMinutes struct {
	// Date は暦日です。時刻は0時、ロケーションは time.UTC です。
	Date    time.Time
	Minutes int
}

// IsCompleted は、完了済みかを返します。
//
// 戻り値:
//   - bool: 完了済みなら真
func (l StudyLog) IsCompleted() bool {
	return l.Status == StudyLogStatusCompleted
}

// Complete は、学習ログを完了にします。
//
// 概要:
// 終了時刻・所要時間・状態を設定します。失敗した場合は何も変更しません。
//
// 引数:
//   - now: 終了時刻
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrInvalidStudyLogStatus: 状態が許容値の範囲外
//   - ErrAlreadyCompleted: 完了済み
func (l *StudyLog) Complete(now time.Time) error {
	if !l.Status.IsValid() {
		return ErrInvalidStudyLogStatus
	}
	if l.IsCompleted() {
		return ErrAlreadyCompleted
	}

	minutes := NewDuration(l.StartedAt, now).Minutes()
	l.EndedAt = &now
	l.DurationMinutes = &minutes
	l.Status = StudyLogStatusCompleted

	return nil
}
