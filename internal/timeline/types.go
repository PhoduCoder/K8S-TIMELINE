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

type FilterOptions struct {
	Namespace string
	Kind      string
	Since     string
	Watch     bool
}

//https://pkg.go.dev/k8s.io/api/core/v1#Event
//Figuring out for Events
