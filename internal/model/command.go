package model

import "time"

type CommandStatus string

const (
	CommandDone CommandStatus = "done"
)

type Command struct {
	ID         string
	ZoneID     string
	Action     string
	Args       string
	DedupKey   uint64
	Status     CommandStatus
	IssuedAt   time.Time
	FinishedAt time.Time
	Error      string
}

func (c Command) Done() bool {
	return c.Status == CommandDone
}

type Alert struct {
	ID        uint64
	ZoneID    string
	Level     string
	Message   string
	CreatedAt time.Time
}
