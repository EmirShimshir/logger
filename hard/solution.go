package main

import (
	"bytes"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Logger interface {
	Log(message string) error
	Close() error
}

/*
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

type Config struct {
	messagesChSize int           // размер канала сообщений
	bufferSize     int			 // размер буфера логов в байтах
	flushInterval  time.Duration // интервал записи на диск
}
*/

// ---

var ErrLoggerClosed = errors.New("logger is already closed")

type SequentialLogger struct {
	wrappedLogger Logger
	errorsChannel chan error    // канал ошибок
	buffer        bytes.Buffer  // буфер сообщений
	bufferSize    int           // размер буфера сообщений в байтах
	flushInterval time.Duration // интервал записи буфера на диск
	done          chan struct{} // сигнал завершения работы горутины обработчика сообщений

	rw       sync.RWMutex // rw мьютекс синхронизирует запись сообщений при закрытии логгера
	closed   bool         // статус работы логгера
	messages chan string  // канал сообщений
}

func NewSequentialLogger(wrappedLogger Logger, cfg Config) Logger {
	sl := &SequentialLogger{
		wrappedLogger: wrappedLogger,
		errorsChannel: cfg.errorsChannel,
		buffer:        bytes.Buffer{},
		bufferSize:    cfg.bufferSize,
		flushInterval: cfg.flushInterval,
		done:          make(chan struct{}),
		rw:            sync.RWMutex{},
		closed:        false,
		messages:      make(chan string, cfg.messagesChannelSize),
	}
	go sl.runWrappedLogger()
	return sl
}

func (sl *SequentialLogger) Log(message string) error {
	// устанавливаем timestamp в сообщение
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	msgWithTime := fmt.Sprintf("[%s] %s\n", timestamp, message)

	// в критической секции проверяем был ли закрыт логгер, пишем сообщение в канал
	sl.rw.RLock()
	defer sl.rw.RUnlock()

	// проверяем был ли закрыт логгер, чтобы записать в открытый канал сообщений (иначе паника)
	if sl.closed {
		return ErrLoggerClosed
	}
	sl.messages <- msgWithTime
	return nil
}

func (sl *SequentialLogger) Close() error {
	// в критической секции проверяем был ли закрыт логгер, ожидаем завершения записи сообщений на диск, освобождаем ресурсы
	sl.rw.Lock()
	defer sl.rw.Unlock()

	// проверяем был ли закрыт логгер, чтобы закрыть канал сообщений ровно один раз (иначе паника)
	if sl.closed {
		return ErrLoggerClosed
	}
	sl.closed = true

	close(sl.messages)

	// ожидаем сигнал завершения работы горутины обработчика сообщений
	<-sl.done
	return sl.wrappedLogger.Close() // закрываем основной логгер
}

func (sl *SequentialLogger) runWrappedLogger() {
	defer close(sl.done) // сообщаем о завершении работы

	ticker := time.NewTicker(sl.flushInterval)
	defer ticker.Stop()

	for {
		select {
		case msg, ok := <-sl.messages: // записываем буфер на диск при закрытии канала сообщений и выходим
			if !ok {
				if err := sl.flush(); err != nil {
					sl.errorsChannel <- err
				}
				return
			}
			sl.buffer.WriteString(msg)
			if sl.buffer.Len() >= sl.bufferSize { // записываем буфер на диск при переполнении
				if err := sl.flush(); err != nil {
					sl.errorsChannel <- err
				}
			}
		case <-ticker.C: // записываем буфер на диск по истечении временного интервала
			if err := sl.flush(); err != nil {
				sl.errorsChannel <- err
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
