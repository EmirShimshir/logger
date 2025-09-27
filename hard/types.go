package main

import "time"

type Config struct {
	messagesChSize int
	bufferSize     int
	flushInterval  time.Duration
}
