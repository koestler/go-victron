package velog

import (
	"fmt"
	"log"
)

// Logger is the interface for a logger. It is implemented by e.g. DefaultLogger and *log.Logger.
type Logger interface {
	Printf(format string, a ...any)
}

type NoOpLogger struct{}

func (NoOpLogger) Printf(string, ...any) {}

type DefaultLogger struct {
	Prefix string
}

func (l DefaultLogger) Printf(format string, a ...any) {
	log.Print(l.Prefix + fmt.Sprintf(format, a...))
}
