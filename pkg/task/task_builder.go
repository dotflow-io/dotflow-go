package task

import (
	"github.com/google/uuid"
	"github.com/dotflow-io/dotflow-go/pkg/action"
	"github.com/dotflow-io/dotflow-go/pkg/config"
	"github.com/dotflow-io/dotflow-go/pkg/context"
)

// TaskBuilder builds tasks for a workflow
type TaskBuilder struct {
	Queue      []*Task
	WorkflowID *uuid.UUID
	Config     *config.Config
}

// NewTaskBuilder creates a new TaskBuilder
func NewTaskBuilder(cfg *config.Config, workflowID *uuid.UUID) *TaskBuilder {
	if cfg == nil {
		cfg = config.NewConfig()
	}
	return &TaskBuilder{
		Queue:      make([]*Task, 0),
		WorkflowID: workflowID,
		Config:     cfg,
	}
}

// Add adds a task to the queue
func (tb *TaskBuilder) Add(
	step *action.Action,
	callback func(*Task) error,
	initialContext *context.Context,
	groupName string,
) *TaskBuilder {
	if step == nil {
		return tb
	}

	task := NewTask(
		len(tb.Queue),
		step,
		callback,
		initialContext,
		tb.WorkflowID,
		tb.Config,
		groupName,
	)

	tb.Queue = append(tb.Queue, task)
	return tb
}

// Count returns the number of tasks in the queue
func (tb *TaskBuilder) Count() int {
	return len(tb.Queue)
}

// Clear clears all tasks from the queue
func (tb *TaskBuilder) Clear() {
	tb.Queue = make([]*Task, 0)
}

// Reverse reverses the order of tasks in the queue
func (tb *TaskBuilder) Reverse() {
	for i, j := 0, len(tb.Queue)-1; i < j; i, j = i+1, j-1 {
		tb.Queue[i], tb.Queue[j] = tb.Queue[j], tb.Queue[i]
	}
}

