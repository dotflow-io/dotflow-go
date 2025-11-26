package abc

type Notify interface {
	Send(task interface{}) error
}
