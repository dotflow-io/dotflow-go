package action

import (
	"context"
	"fmt"
	"reflect"
	"time"

	ctx "github.com/dotflow-io/dotflow-go/pkg/context"
)

type ActionFunc func(initialContext *ctx.Context, previousContext *ctx.Context, task interface{}) (*ctx.Context, error)

type ActionConfig struct {
	Retry      int
	Timeout    time.Duration
	RetryDelay time.Duration
	Backoff    bool
}

func DefaultActionConfig() *ActionConfig {
	return &ActionConfig{
		Retry:      1,
		Timeout:    0,
		RetryDelay: 1 * time.Second,
		Backoff:    false,
	}
}

type Action struct {
	Func   ActionFunc
	Config *ActionConfig
}

func NewAction(fn ActionFunc, config *ActionConfig) *Action {
	if config == nil {
		config = DefaultActionConfig()
	}
	return &Action{
		Func:   fn,
		Config: config,
	}
}

func (a *Action) Execute(initialContext *ctx.Context, previousContext *ctx.Context, task interface{}) (*ctx.Context, error) {
	var lastErr error
	retryDelay := a.Config.RetryDelay

	for attempt := 1; attempt <= a.Config.Retry; attempt++ {
		var result *ctx.Context
		var err error

		if a.Config.Timeout > 0 {
			timeoutCtx, cancel := context.WithTimeout(context.Background(), a.Config.Timeout)
			defer cancel()

			done := make(chan struct{})
			go func() {
				result, err = a.Func(initialContext, previousContext, task)
				close(done)
			}()

			select {
			case <-done:
				if err == nil {
					return result, nil
				}
				lastErr = err
			case <-timeoutCtx.Done():
				lastErr = fmt.Errorf("action timeout after %v", a.Config.Timeout)
			}
		} else {
			result, err = a.Func(initialContext, previousContext, task)
			if err == nil {
				return result, nil
			}
			lastErr = err
		}

		if attempt < a.Config.Retry {
			time.Sleep(retryDelay)
			if a.Config.Backoff {
				retryDelay *= 2
			}
		}
	}

	return nil, lastErr
}

func ActionFromFunc(fn interface{}) *Action {
	fnValue := reflect.ValueOf(fn)
	fnType := fnValue.Type()

	if fnType.Kind() != reflect.Func {
		panic("ActionFromFunc: argument must be a function")
	}

	actionFunc := func(initialContext *ctx.Context, previousContext *ctx.Context, task interface{}) (*ctx.Context, error) {
		numIn := fnType.NumIn()
		args := make([]reflect.Value, 0, numIn)

		for i := 0; i < numIn; i++ {
			paramType := fnType.In(i)
			switch {
			case paramType.String() == "*context.Context" || paramType.String() == "context.Context":
				args = append(args, reflect.ValueOf(previousContext))
			default:
				args = append(args, reflect.Zero(paramType))
			}
		}

		results := fnValue.Call(args)

		if len(results) == 0 {
			return ctx.NewContext(nil, 0, nil), nil
		}

		var storage interface{}
		var err error

		if len(results) > 0 {
			storage = results[0].Interface()
		}
		if len(results) > 1 {
			if errVal, ok := results[1].Interface().(error); ok {
				err = errVal
			}
		}

		if err != nil {
			return nil, err
		}

		return ctx.NewContext(storage, 0, nil), nil
	}

	return NewAction(actionFunc, DefaultActionConfig())
}
