package workflow

import (
	"sync"
	"time"

	"github.com/dotflow-io/dotflow-go/pkg/context"
	"github.com/dotflow-io/dotflow-go/pkg/execution"
	"github.com/dotflow-io/dotflow-go/pkg/task"
	"github.com/dotflow-io/dotflow-go/pkg/types"
	"github.com/google/uuid"
)

type Manager struct {
	Tasks      []*task.Task
	OnSuccess  func([]*task.Task) error
	OnFailure  func([]*task.Task) error
	Mode       types.TypeExecution
	KeepGoing  bool
	WorkflowID *uuid.UUID
	Started    time.Time
}

func NewManager(
	tasks []*task.Task,
	onSuccess func([]*task.Task) error,
	onFailure func([]*task.Task) error,
	mode types.TypeExecution,
	keepGoing bool,
	workflowID *uuid.UUID,
) *Manager {
	if onSuccess == nil {
		onSuccess = func([]*task.Task) error { return nil }
	}
	if onFailure == nil {
		onFailure = func([]*task.Task) error { return nil }
	}
	if workflowID == nil {
		id := uuid.New()
		workflowID = &id
	}
	if mode == "" {
		mode = types.TypeExecutionSequential
	}

	return &Manager{
		Tasks:      tasks,
		OnSuccess:  onSuccess,
		OnFailure:  onFailure,
		Mode:       mode,
		KeepGoing:  keepGoing,
		WorkflowID: workflowID,
		Started:    time.Now(),
	}
}

func (m *Manager) Start() []*task.Task {
	groups := grouper(m.Tasks)

	var executedTasks []*task.Task

	switch m.Mode {
	case types.TypeExecutionSequential:
		executedTasks = m.sequential(groups)
	case types.TypeExecutionParallel:
		executedTasks = m.parallel(groups)
	case types.TypeExecutionBackground:
		executedTasks = m.background(groups)
	default:
		executedTasks = m.sequential(groups)
	}

	m.callbackWorkflow(executedTasks)
	return executedTasks
}

func (m *Manager) callbackWorkflow(tasks []*task.Task) {
	hasFailed := false
	for _, t := range tasks {
		if t.Status == types.TypeStatusFailed {
			hasFailed = true
			break
		}
	}

	if hasFailed {
		_ = m.OnFailure(tasks)
	} else {
		_ = m.OnSuccess(tasks)
	}
}

func (m *Manager) sequential(groups map[string][]*task.Task) []*task.Task {
	previousContext := context.NewEmptyContext(m.WorkflowID)
	executedTasks := make([]*task.Task, 0, len(m.Tasks))

	for _, t := range m.Tasks {
		exec := execution.NewExecution(t, m.WorkflowID, previousContext, nil)
		executedTask := exec.Execute()
		executedTasks = append(executedTasks, executedTask)

		key := t.Config.Storage.Key(t)
		if ctx, err := t.Config.Storage.Get(key); err == nil {
			previousContext = ctx
		}

		if !m.KeepGoing && executedTask.Status == types.TypeStatusFailed {
			break
		}
	}

	return executedTasks
}

func (m *Manager) parallel(groups map[string][]*task.Task) []*task.Task {
	var wg sync.WaitGroup
	results := make(map[int]*task.Task)
	var mu sync.Mutex
	previousContext := context.NewEmptyContext(m.WorkflowID)

	for _, t := range m.Tasks {
		wg.Add(1)
		go func(currentTask *task.Task) {
			defer wg.Done()
			exec := execution.NewExecution(currentTask, m.WorkflowID, previousContext, nil)
			executedTask := exec.Execute()

			mu.Lock()
			results[currentTask.TaskID] = executedTask
			mu.Unlock()
		}(t)
	}

	wg.Wait()

	executedTasks := make([]*task.Task, len(m.Tasks))
	for i, t := range m.Tasks {
		if result, ok := results[t.TaskID]; ok {
			executedTasks[i] = result
		} else {
			executedTasks[i] = t
		}
	}

	return executedTasks
}

func (m *Manager) background(groups map[string][]*task.Task) []*task.Task {
	done := make(chan []*task.Task)
	go func() {
		done <- m.sequential(groups)
	}()
	return <-done
}

func grouper(tasks []*task.Task) map[string][]*task.Task {
	groups := make(map[string][]*task.Task)
	for _, t := range tasks {
		groups[t.GroupName] = append(groups[t.GroupName], t)
	}
	return groups
}
