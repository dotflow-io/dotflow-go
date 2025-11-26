package dotflow

import (
	"github.com/google/uuid"
	"github.com/dotflow-io/dotflow-go/pkg/action"
	"github.com/dotflow-io/dotflow-go/pkg/config"
	"github.com/dotflow-io/dotflow-go/pkg/context"
	"github.com/dotflow-io/dotflow-go/pkg/dotflow"
	"github.com/dotflow-io/dotflow-go/pkg/task"
	"github.com/dotflow-io/dotflow-go/pkg/types"
)

type (
	DotFlow = dotflow.DotFlow
	Task = task.Task
	TaskBuilder = task.TaskBuilder
	Action = action.Action
	ActionFunc = action.ActionFunc
	ActionConfig = action.ActionConfig
	Context = context.Context
	Config = config.Config
	TypeStatus = types.TypeStatus
	TypeExecution = types.TypeExecution
)

const (
	TypeStatusNotStarted = types.TypeStatusNotStarted
	TypeStatusInProgress = types.TypeStatusInProgress
	TypeStatusCompleted  = types.TypeStatusCompleted
	TypeStatusPaused     = types.TypeStatusPaused
	TypeStatusRetry      = types.TypeStatusRetry
	TypeStatusFailed     = types.TypeStatusFailed

	TypeExecutionSequential = types.TypeExecutionSequential
	TypeExecutionBackground = types.TypeExecutionBackground
	TypeExecutionParallel   = types.TypeExecutionParallel
)

func NewDotFlow(cfg *Config) *DotFlow {
	return dotflow.NewDotFlow(cfg)
}

func NewConfig() *Config {
	return config.NewConfig()
}

func NewAction(fn ActionFunc, config *ActionConfig) *Action {
	return action.NewAction(fn, config)
}

func DefaultActionConfig() *ActionConfig {
	return action.DefaultActionConfig()
}

func ActionFromFunc(fn interface{}) *Action {
	return action.ActionFromFunc(fn)
}

func NewContext(storage interface{}, taskID int, workflowID interface{}) *Context {
	var wfID *uuid.UUID
	if id, ok := workflowID.(*uuid.UUID); ok {
		wfID = id
	}
	return context.NewContext(storage, taskID, wfID)
}

func NewEmptyContext(workflowID interface{}) *Context {
	var wfID *uuid.UUID
	if id, ok := workflowID.(*uuid.UUID); ok {
		wfID = id
	}
	return context.NewEmptyContext(wfID)
}

