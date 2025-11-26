package config

import (
	"github.com/dotflow-io/dotflow-go/pkg/abc"
	"github.com/dotflow-io/dotflow-go/pkg/providers"
)

type Config struct {
	Storage abc.Storage
	Notify  abc.Notify
	Log     abc.Log
}

func NewConfig() *Config {
	return &Config{
		Storage: providers.NewStorageDefault(),
		Notify:  providers.NewNotifyDefault(),
		Log:     providers.NewLogDefault(),
	}
}

func NewConfigWithProviders(storage abc.Storage, notify abc.Notify, log abc.Log) *Config {
	return &Config{
		Storage: storage,
		Notify:  notify,
		Log:     log,
	}
}
