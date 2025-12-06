package types

import "time"

type Job struct {
	jobId     int
	timestamp time.Time
	payload   []byte
}
