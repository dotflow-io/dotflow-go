package types

type TypeExecution string

const (
	TypeExecutionSequential TypeExecution = "sequential"
	TypeExecutionBackground TypeExecution = "background"
	TypeExecutionParallel   TypeExecution = "parallel"
)
