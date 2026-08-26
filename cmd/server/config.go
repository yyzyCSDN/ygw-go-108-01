package main

import (
	"flag"
	"time"
)

type Config struct {
	Addr           string
	Dir            string
	ConfirmTimeout time.Duration
	TickInterval   time.Duration
}

func LoadConfig() Config {
	addr := flag.String("addr", "0.0.0.0:8090", "listen address")
	dir := flag.String("dir", "./data", "record directory")
	confirmTimeout := flag.Duration("confirm-timeout", 8*time.Second, "stop speed confirmation timeout")
	tickInterval := flag.Duration("tick", 500*time.Millisecond, "service tick interval")
	flag.Parse()
	return Config{
		Addr:           *addr,
		Dir:            *dir,
		ConfirmTimeout: *confirmTimeout,
		TickInterval:   *tickInterval,
	}
}
