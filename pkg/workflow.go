package main

type Workflow interface {
	start()
}

type workflow struct{}

func NewWorkflow() Workflow {
	return &workflow{}
}

func (Workflow *workflow) start() {}
