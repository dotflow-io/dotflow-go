package task

import (
	"time"

	"github.com/dotflow-io/dotflow-go/pkg/action"
	"github.com/dotflow-io/dotflow-go/pkg/config"
	"github.com/dotflow-io/dotflow-go/pkg/context"
	"github.com/dotflow-io/dotflow-go/pkg/types"
	"github.com/google/uuid"
)

type TaskError struct {
	Exception error
	Traceback string
	Message   string
}

type Task struct {
	TaskID          int
	WorkflowID      *uuid.UUID
	Step            *action.Action
	Callback        func(*Task) error
	InitialContext  *context.Context
	PreviousContext *context.Context
	CurrentContext  *context.Context
	Duration        *time.Duration
	Error           *TaskError
	Status          types.TypeStatus
	Config          *config.Config
	GroupName       string
}

func NewTask(
	taskID int,
	step *action.Action,
	callback func(*Task) error,
	initialContext *context.Context,
	workflowID *uuid.UUID,
	cfg *config.Config,
	groupName string,
) *Task {
	if callback == nil {
		callback = func(*Task) error { return nil }
	}
	if cfg == nil {
		cfg = config.NewConfig()
	}
	if groupName == "" {
		groupName = "default"
	}

	return &Task{
		TaskID:         taskID,
		WorkflowID:     workflowID,
		Step:           step,
		Callback:       callback,
		InitialContext: initialContext,
		Status:         types.TypeStatusNotStarted,
		Config:         cfg,
		GroupName:      groupName,
	}
}

func (t *Task) SetPreviousContext(ctx *context.Context) {
	t.PreviousContext = ctx
}

func (t *Task) SetCurrentContext(ctx *context.Context) {
	t.CurrentContext = ctx
	if ctx != nil {
		key := t.Config.Storage.Key(t)
		_ = t.Config.Storage.Post(key, ctx)
	}
}

func (t *Task) SetDuration(d time.Duration) {
	t.Duration = &d
}

func (t *Task) SetError(err error) {
	if err == nil {
		t.Error = nil
		return
	}

	t.Error = &TaskError{
		Exception: err,
		Message:   err.Error(),
		Traceback: err.Error(),
	}
	_ = t.Config.Log.Error(t)
}

func (t *Task) SetStatus(status types.TypeStatus) {
	t.Status = status
	_ = t.Config.Notify.Send(t)
	_ = t.Config.Log.Info(t)
}
