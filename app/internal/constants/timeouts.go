package constants

import (
	"fmt"
	"os"
	"time"
)

var timeouts = map[Signal]*time.Duration{
	STOP:   nil,
	DELETE: nil,
}

func GetTimeout(signal Signal) time.Duration {
	cached := timeouts[signal]
	if cached != nil {
		return *cached
	}

	raw := os.Getenv(fmt.Sprintf("%s_TIMEOUT", signal))
	if raw == "" {
		panic("missing env var: " + signal)
	}
	timeout, err := time.ParseDuration(raw)
	if err != nil {
		panic("invalid env var: " + signal)
	}
	timeouts[signal] = &timeout
	return timeout
}
