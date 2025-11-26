package main

import (
	"fmt"

	"github.com/dotflow-io/dotflow-go"
	"github.com/dotflow-io/dotflow-go/pkg/action"
	"github.com/dotflow-io/dotflow-go/pkg/context"
)

func myCallback(task *dotflow.Task) error {
	fmt.Printf("Callback called for task %d with status: %s\n", task.TaskID, task.Status)
	return nil
}

func main() {
	workflow := dotflow.NewDotFlow(nil)

	myAction := action.NewAction(func(initialContext, previousContext *context.Context, task interface{}) (*context.Context, error) {
		fmt.Println("Executing my_task")
		return context.NewContext("task completed", 0, nil), nil
	}, nil)

	workflow.Task().Add(myAction, myCallback, nil, "default")
	workflow.Start()

	fmt.Println("Workflow completed!")
}
