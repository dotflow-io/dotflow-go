package abc

import "github.com/dotflow-io/dotflow-go/pkg/context"

type Storage interface {
	Post(key string, ctx *context.Context) error
	Get(key string) (*context.Context, error)
	Key(task interface{}) string
}
