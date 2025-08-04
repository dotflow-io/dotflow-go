package main

type Dotflow interface {
	Task() Task
	Start()
}

type flow struct {
	task     Task
	workflow Workflow
}

func NewDotflow() Dotflow {
	task := NewTask()
	workflow := NewWorkflow()

	return &flow{task, workflow}
}

func (flow *flow) Task() Task {
	return flow.task
}

func (flow *flow) Start() {
	flow.workflow.start()
}
