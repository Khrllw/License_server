package client

import "time"

func TimeParser(timeToParse string) time.Time {
	parsed, _ := time.Parse(time.RFC3339, timeToParse)
	return parsed
}
