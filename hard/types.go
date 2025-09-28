package main

import "time"

type Config struct {
	messagesChannelSize int
	bufferSize          int
	flushInterval       time.Duration
	errorsChannel       chan error
}
