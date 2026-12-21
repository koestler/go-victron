package vedirect

import (
	"bufio"
	"fmt"
	"os"
	"sync"
)

// FileLogger implements the velog.Logger interface and simply writes all log lines to a file.
// Usage:
//
//	logger, err := NewFileLogger("io.log")
//	if err != nil {
//	  panic(err)
//	}
//	defer logger.Close()
type FileLogger struct {
	mu sync.Mutex
	f  *os.File
	w  *bufio.Writer
}

// NewFileLogger creates a new FileLogger instance.
func NewFileLogger(path string) (*FileLogger, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("cannot open io log file: %w", err)
	}
	w := bufio.NewWriter(f)
	return &FileLogger{f: f, w: w}, nil
}

// Printf writes the formatted line to the log file. A trailing newline is added.
func (l *FileLogger) Printf(format string, a ...any) {
	line := fmt.Sprintf(format, a...) + "\n" // format outside the lock

	l.mu.Lock()
	defer l.mu.Unlock()
	_, err := l.w.WriteString(line)
	if err != nil {
		fmt.Printf("error writing to io log: %s\n", err)
	}
}

// Close flushes the log file and closes it.
func (l *FileLogger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	flushErr := l.w.Flush()
	if err := l.f.Close(); err != nil {
		return err
	}
	return flushErr
}
