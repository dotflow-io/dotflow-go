package context

import (
	"time"

	"github.com/google/uuid"
)

type ContextInstance struct {
	time       *time.Time
	taskID     *int
	workflowID *uuid.UUID
	storage    interface{}
}

type Context struct {
	Time       time.Time
	TaskID     int
	WorkflowID *uuid.UUID
	Storage    interface{}
}

func NewContext(storage interface{}, taskID int, workflowID *uuid.UUID) *Context {
	now := time.Now()
	return &Context{
		Time:       now,
		TaskID:     taskID,
		WorkflowID: workflowID,
		Storage:    storage,
	}
}

func NewEmptyContext(workflowID *uuid.UUID) *Context {
	return NewContext(nil, 0, workflowID)
}
