package model

import "time"

type Node struct {
	ID, Address, Protocol, Status string
	LastSeen                      time.Time
}
type Link struct {
	From, To, Relation string
	ObservedAt         time.Time
}
type Job struct {
	ID, Type, Status      string
	Progress              int
	StartedAt, FinishedAt *time.Time
	Error                 string
}
type Event struct {
	Time                  time.Time
	Level, Message, JobID string
}
type Topology struct {
	Nodes []Node `json:"nodes"`
	Links []Link `json:"links"`
}
