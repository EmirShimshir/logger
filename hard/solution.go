package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"time"
)

type Logger interface {
	Log(message string) error
	Close() error
}

type FileLogger struct{ file *os.File }

func NewFileLogger(fileName string) (*FileLogger, error) {
	f, err := os.Create(fileName)
	if err != nil {
		return nil, err
	}
	return &FileLogger{f}, nil
}

func (f FileLogger) Log(message string) error {
	_, err := f.file.WriteString(message + "\n")
	return err
}

func (f FileLogger) Close() error {
	return f.file.Close()
}

// ---

/*
type Config struct {
	messagesChSize int           // размер канала сообщений
	bufferSize     int			 // размер буфера логов в байтах
	flushInterval  time.Duration // интервал записи на диск
}
*/

var ErrLoggerClosed = errors.New("logger is already closed")

type SequentialLogger struct {
	wrappedLogger Logger
	closed        atomic.Bool
	messages      chan string
	startStop     chan struct{}
	endStop       chan struct{}
	buffer        bytes.Buffer
	bufferSize    int
	flushInterval time.Duration
}

func NewSequentialLogger(wrappedLogger Logger, cfg Config) Logger {
	sl := &SequentialLogger{
		wrappedLogger: wrappedLogger,
		closed:        atomic.Bool{},
		messages:      make(chan string, cfg.messagesChSize),
		startStop:     make(chan struct{}),
		endStop:       make(chan struct{}),
		buffer:        bytes.Buffer{},
		bufferSize:    cfg.bufferSize,
		flushInterval: cfg.flushInterval,
	}
	go sl.runWrappedLogger()
	return sl
}

func (sl *SequentialLogger) Log(message string) error {
	if sl.closed.Load() {
		return ErrLoggerClosed
	}
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	msgWithTime := fmt.Sprintf("[%s] %s\n", timestamp, message)
	select {
	case sl.messages <- msgWithTime:
		return nil
	case <-sl.startStop:
		return ErrLoggerClosed
	}
}

func (sl *SequentialLogger) Close() error {
	if !sl.closed.CompareAndSwap(false, true) {
		return ErrLoggerClosed
	}

	close(sl.startStop)
	close(sl.messages)
	<-sl.endStop

	return sl.wrappedLogger.Close()
}

func (sl *SequentialLogger) runWrappedLogger() {
	defer close(sl.endStop)

	ticker := time.NewTicker(sl.flushInterval)
	defer ticker.Stop()

	for {
		select {
		case msg, ok := <-sl.messages:
			if !ok {
				if err := sl.flush(); err != nil {
					fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
				}
				return
			}
			sl.buffer.WriteString(msg)
			if sl.buffer.Len() >= sl.bufferSize {
				if err := sl.flush(); err != nil {
					fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
				}
			}
		case <-ticker.C:
			if err := sl.flush(); err != nil {
				fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
			}

		}
	}
}

func (sl *SequentialLogger) flush() error {
	if sl.buffer.Len() == 0 {
		return nil
	}
	data := sl.buffer.String()
	sl.buffer.Reset()
	return sl.wrappedLogger.Log(data)
}
