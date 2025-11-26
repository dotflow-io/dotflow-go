package execution

import (
	"reflect"
	"time"

	"github.com/dotflow-io/dotflow-go/pkg/context"
	"github.com/dotflow-io/dotflow-go/pkg/task"
	"github.com/dotflow-io/dotflow-go/pkg/types"
)

type Execution struct {
	Task            *task.Task
	WorkflowID      interface{}
	PreviousContext *context.Context
	FlowCallback    func(*task.Task)
}

func NewExecution(
	t *task.Task,
	workflowID interface{},
	previousContext *context.Context,
	flowCallback func(*task.Task),
) *Execution {
	return &Execution{
		Task:            t,
		WorkflowID:      workflowID,
		PreviousContext: previousContext,
		FlowCallback:    flowCallback,
	}
}

func (e *Execution) Execute() *task.Task {
	e.Task.SetStatus(types.TypeStatusInProgress)
	e.Task.SetPreviousContext(e.PreviousContext)

	start := time.Now()

	defer func() {
		if r := recover(); r != nil {
			var err error
			if errVal, ok := r.(error); ok {
				err = errVal
			} else {
				err = &ExecutionError{Message: "panic occurred", Value: r}
			}
			e.Task.SetError(err)
			e.Task.CurrentContext = nil
			e.Task.SetStatus(types.TypeStatusFailed)
		}

		duration := time.Since(start)
		e.Task.SetDuration(duration)
		_ = e.Task.Callback(e.Task)
		if e.FlowCallback != nil {
			e.FlowCallback(e.Task)
		}
	}()

	currentContext, err := e.Task.Step.Execute(
		e.Task.InitialContext,
		e.PreviousContext,
		e.Task,
	)

	if err != nil {
		e.Task.SetError(err)
		e.Task.CurrentContext = nil
		e.Task.SetStatus(types.TypeStatusFailed)
		return e.Task
	}

	if !isValidObject(currentContext.Storage) {
		currentContext = e.executeWithClass(currentContext.Storage)
	}

	e.Task.SetCurrentContext(currentContext)
	e.Task.SetStatus(types.TypeStatusCompleted)

	return e.Task
}

func isValidObject(obj interface{}) bool {
	if obj == nil {
		return true
	}

	validTypes := []reflect.Kind{
		reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64,
		reflect.Bool,
		reflect.Slice,
		reflect.Array,
		reflect.Map,
		reflect.Struct,
		reflect.Ptr,
	}

	objType := reflect.TypeOf(obj)
	for _, validType := range validTypes {
		if objType.Kind() == validType {
			return true
		}
	}

	return false
}

func (e *Execution) executeWithClass(classInstance interface{}) *context.Context {
	ctx := context.NewContext([]interface{}{}, 0, nil)
	previousContext := e.PreviousContext

	val := reflect.ValueOf(classInstance)
	typ := reflect.TypeOf(classInstance)

	for i := 0; i < typ.NumMethod(); i++ {
		method := typ.Method(i)
		methodName := method.Name

		if methodName[0] < 'A' || methodName[0] > 'Z' {
			continue
		}

		methodType := method.Type
		if methodType.NumOut() > 0 {
			methodVal := val.Method(i)
			args := []reflect.Value{}

			for j := 0; j < methodType.NumIn(); j++ {
				paramType := methodType.In(j)
				if paramType.String() == "*context.Context" {
					args = append(args, reflect.ValueOf(previousContext))
				} else {
					args = append(args, reflect.Zero(paramType))
				}
			}

			results := methodVal.Call(args)
			if len(results) > 0 {
				if subCtx, ok := results[0].Interface().(*context.Context); ok {
					subCtx.TaskID = i
					if storage, ok := ctx.Storage.([]interface{}); ok {
						ctx.Storage = append(storage, subCtx)
					}
					previousContext = subCtx
				}
			}
		}
	}

	if storage, ok := ctx.Storage.([]interface{}); ok && len(storage) == 0 {
		return context.NewContext(classInstance, 0, nil)
	}

	return ctx
}

type ExecutionError struct {
	Message string
	Value   interface{}
}

func (e *ExecutionError) Error() string {
	return e.Message
}
