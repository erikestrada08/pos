package domain

import "time"

const timestampLayout = "2006-01-02T15:04:05.000Z07:00"

func CurrentTimestamp() string {
	return time.Now().UTC().Format(timestampLayout)
}
