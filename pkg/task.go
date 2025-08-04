package main

type Task interface {
	add(step string, callback string)
}

type task struct{}

func NewTask() Task {
	return &task{}
}

func (task *task) add(step string, callback string) {}
