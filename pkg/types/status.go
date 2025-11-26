package types

type TypeStatus string

const (
	TypeStatusNotStarted TypeStatus = "Not started"
	TypeStatusInProgress TypeStatus = "In progress"
	TypeStatusCompleted  TypeStatus = "Completed"
	TypeStatusPaused     TypeStatus = "Paused"
	TypeStatusRetry      TypeStatus = "Retry"
	TypeStatusFailed     TypeStatus = "Failed"
)
