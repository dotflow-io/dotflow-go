package abc

type Log interface {
	Info(task interface{}) error
	Error(task interface{}) error
}
