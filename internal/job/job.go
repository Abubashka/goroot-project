package job

import "time"

type Job struct {
	ID       int
	Payload  string
	Duration time.Duration
}