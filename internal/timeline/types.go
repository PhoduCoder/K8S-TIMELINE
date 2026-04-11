package timeline

import "time"

type Entry struct {
	Time         time.Time
	Kind         string
	Namespace    string
	Name         string
	EventType    string
	Reason       string
	Message      string
	InvolvedKind string
}
