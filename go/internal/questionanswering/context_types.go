package questionanswering

import "github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"

// 他Contextへ渡す集計の型です。domain/repository の型を再公開します。
type (
	// AnswerCountStats は、解答数と正答数です。
	AnswerCountStats = repository.AnswerCountStats
	// UnitAnswerStats は、コースと単元の組ごとの解答数・正答数と、最初の解答日時です。
	UnitAnswerStats = repository.UnitAnswerStats
	// CourseAnswerStats は、コースごとの解答数・正答数です。
	CourseAnswerStats = repository.CourseAnswerStats
	// UserAnswerStats は、利用者ごとの解答数・正答数です。
	UserAnswerStats = repository.UserAnswerStats
	// UnitAdminAnswerStats は、単元ごとの解答数・正答数です。
	UnitAdminAnswerStats = repository.UnitAdminAnswerStats
	// QuestionAdminAnswerStats は、設問ごとの解答数・正答数です。
	QuestionAdminAnswerStats = repository.QuestionAdminAnswerStats
	// UserAdminAnswerStats は、利用者ごとの解答数・正答数です。
	UserAdminAnswerStats = repository.UserAdminAnswerStats
	// DateAdminAnswerStats は、日本時間の暦日ごとの解答数・正答数です。
	DateAdminAnswerStats = repository.DateAdminAnswerStats
)
