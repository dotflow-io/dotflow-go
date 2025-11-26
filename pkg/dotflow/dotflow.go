package dotflow

import (
	"github.com/dotflow-io/dotflow-go/pkg/config"
	"github.com/dotflow-io/dotflow-go/pkg/task"
	"github.com/dotflow-io/dotflow-go/pkg/types"
	"github.com/dotflow-io/dotflow-go/pkg/workflow"
	"github.com/google/uuid"
)

type DotFlow struct {
	workflowID uuid.UUID
	task       *task.TaskBuilder
	start      func(
		onSuccess func([]*task.Task) error,
		onFailure func([]*task.Task) error,
		mode types.TypeExecution,
		keepGoing bool,
	) []*task.Task
}

func NewDotFlow(cfg *config.Config) *DotFlow {
	if cfg == nil {
		cfg = config.NewConfig()
	}

	workflowID := uuid.New()
	taskBuilder := task.NewTaskBuilder(cfg, &workflowID)

	return &DotFlow{
		workflowID: workflowID,
		task:       taskBuilder,
		start: func(
			onSuccess func([]*task.Task) error,
			onFailure func([]*task.Task) error,
			mode types.TypeExecution,
			keepGoing bool,
		) []*task.Task {
			manager := workflow.NewManager(
				taskBuilder.Queue,
				onSuccess,
				onFailure,
				mode,
				keepGoing,
				&workflowID,
			)
			return manager.Start()
		},
	}
}

func (df *DotFlow) Task() *task.TaskBuilder {
	return df.task
}

func (df *DotFlow) Start() []*task.Task {
	return df.start(nil, nil, types.TypeExecutionSequential, false)
}

func (df *DotFlow) StartWithOptions(
	onSuccess func([]*task.Task) error,
	onFailure func([]*task.Task) error,
	mode types.TypeExecution,
	keepGoing bool,
) []*task.Task {
	return df.start(onSuccess, onFailure, mode, keepGoing)
}

func (df *DotFlow) ResultTask() []*task.Task {
	return df.task.Queue
}

func (df *DotFlow) ResultContext() []*task.Task {
	return df.task.Queue
}

func (df *DotFlow) ResultStorage() []interface{} {
	result := make([]interface{}, 0, len(df.task.Queue))
	for _, t := range df.task.Queue {
		if t.CurrentContext != nil {
			result = append(result, t.CurrentContext.Storage)
		}
	}
	return result
}

func (df *DotFlow) WorkflowID() uuid.UUID {
	return df.workflowID
}
