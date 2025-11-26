package providers

import (
	"log"

	"github.com/dotflow-io/dotflow-go/pkg/abc"
)

type LogDefault struct{}

func NewLogDefault() abc.Log {
	return &LogDefault{}
}

func (l *LogDefault) Info(task interface{}) error {
	log.Printf("[INFO] Task: %+v\n", task)
	return nil
}

func (l *LogDefault) Error(task interface{}) error {
	log.Printf("[ERROR] Task: %+v\n", task)
	return nil
}
