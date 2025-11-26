package providers

import "github.com/dotflow-io/dotflow-go/pkg/abc"

// NotifyDefault is the default notification implementation (no-op)
type NotifyDefault struct{}

// NewNotifyDefault creates a new default notify instance
func NewNotifyDefault() abc.Notify {
	return &NotifyDefault{}
}

// Send sends a notification (no-op by default)
func (n *NotifyDefault) Send(task interface{}) error {
	return nil
}

