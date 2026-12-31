package dto

// SubmissionResult は、提出で判定したタスクの状態です。
type SubmissionResult struct {
	// Status は not_started・in_progress・completed のいずれかです。
	Status string
}
