package application

// Service は、study-log が他Contextへ公開する操作を持ちます。
type Service struct {
	stats *StudyLogStatsStore
}

// NewService は Service を返します。
func NewService(stats *StudyLogStatsStore) *Service {
	return &Service{stats: stats}
}
