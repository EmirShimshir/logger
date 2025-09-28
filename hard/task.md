# Логгер


Дан интерфейс `Logger` и его реализация `FileLogger`. \
Основная проблема - очень медленная запись в файл, которая блокирует main-горутину. Ничего с `FileLogger` мы сделать не можем, это готовая реализация. Требуется реализовать декоратор `SequentialLogger`, который решит проблемы с медленной записью.

## Требования:
1) Логгер не должен блокировать код, который его использует
2) Чтобы снизить количество системных вызовов, необходимо предварительно писать логи в буфер.
3) Буфер должен записываться на диск при переполнений или при истечении фиксированного времени в конфиге.
4) Логгер должен оставлять метки времени в сообщениях
5) Ошибки логгера необходимо писать в StdErr
6) Логгер должен иметь возможность конкурентного использования

## ДОП ВОПРОСЫ:
1) Чтобы снизить количество системных вызовов, необходимо предварительно писать логи в буфер. ПОКАЗЫВАТЬ ИЛИ НЕТ?

## Стартовый шаблон:
```golang
package main

import "os"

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

type SequentialLogger struct{
	wrappedLogger Logger
}

func NewSequentialLogger(wrappedLogger Logger, cfg Config) Logger {

}

func (sl *SequentialLogger) Log(message string) error {

}

func  (sl *SequentialLogger) Close() error {

}
```
