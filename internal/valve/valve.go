package valve

import (
	"fmt"
	"sync"
	"time"

	"greenhouse/internal/model"
)

type Controller struct {
	mu            sync.RWMutex
	table         *stateTable
	sessions      *sessionRegistry
	commands      map[string]model.Command
	history       []model.Command
	nextVersion   uint64
	nextSessionID uint64
	failWriteback bool
}

func NewController() *Controller {
	return &Controller{
		table:    newStateTable(),
		sessions: newSessionRegistry(),
		commands: make(map[string]model.Command),
	}
}

func (c *Controller) Open(zoneID string) (*Session, error) {
	if zoneID == "" {
		return nil, model.ErrZoneRequired
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	version := c.bumpVersionLocked()
	openedAt := time.Now().UTC()
	c.table.Put(ValveState{
		ZoneID:      zoneID,
		Open:        true,
		Version:     version,
		LastChanged: openedAt,
	})
	session := &Session{
		ID:       fmt.Sprintf("sess-%d", c.nextSessionID),
		ZoneID:   zoneID,
		OpenedAt: openedAt,
		version:  version,
	}
	c.nextSessionID++
	c.sessions.Track(session)
	return session, nil
}

func (c *Controller) Close(session *Session) error {
	if session == nil || session.closed {
		return model.ErrSessionClosed
	}
	c.mu.Lock()
	current, ok := c.table.Get(session.ZoneID)
	if !ok || current.Version != session.version {
		c.mu.Unlock()
		return model.ErrVersionConflict
	}
	closedAt := time.Now().UTC()
	c.table.Put(ValveState{
		ZoneID:      session.ZoneID,
		Open:        false,
		Version:     c.bumpVersionLocked(),
		LastChanged: closedAt,
	})
	session.closed = true
	c.mu.Unlock()
	c.sessions.Untrack(session.ID)
	return nil
}

func (c *Controller) State(zoneID string) (ValveState, bool) {
	return c.table.Get(zoneID)
}

func (c *Controller) Capture() map[string]ValveState {
	return c.table.Snapshot()
}

func (c *Controller) Load(entries map[string]ValveState) {
	c.table.Replace(entries)
}

func (c *Controller) OpenCount() int {
	return c.sessions.OpenCount()
}

func (c *Controller) ApplyWriteback(writeback Writeback) error {
	if writeback.ZoneID == "" {
		return model.ErrZoneRequired
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	current, ok := c.table.Get(writeback.ZoneID)
	if !ok {
		return model.ErrUnknownZone
	}
	if writeback.Snapshot.Version > current.Version {
		return model.ErrVersionConflict
	}
	merged := ValveState{
		ZoneID:      writeback.ZoneID,
		Open:        writeback.Snapshot.Open,
		Version:     current.Version,
		LastChanged: writeback.Snapshot.LastChanged,
	}
	c.table.Put(merged)
	return nil
}

func (c *Controller) SetFailWriteback(failing bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.failWriteback = failing
}

func (c *Controller) WritebackDone(zoneID string, record model.IrrigationRecord) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.failWriteback {
		return fmt.Errorf("%w: zone %s", model.ErrWriteback, zoneID)
	}
	if zoneID == "" || record.ID == "" {
		return model.ErrZoneRequired
	}
	if record.ZoneID != "" && record.ZoneID != zoneID {
		return model.ErrVersionConflict
	}
	if record.FinishedAt.Before(record.StartedAt) {
		return model.ErrVersionConflict
	}
	if record.VolumeL < 0 {
		return model.ErrInvalidCrop
	}
	command := model.Command{
		ID:         record.ID,
		ZoneID:     zoneID,
		Action:     "irrigate_done",
		Status:     model.CommandDone,
		IssuedAt:   record.StartedAt,
		FinishedAt: record.FinishedAt,
	}
	c.commands[zoneID] = command
	c.history = append(c.history, command)
	if len(c.history) > 100 {
		c.history = c.history[len(c.history)-100:]
	}
	return nil
}

func (c *Controller) LastDone(zoneID string) (model.Command, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	command, ok := c.commands[zoneID]
	return command, ok
}

func (c *Controller) DoneHistory(zoneID string, limit int) []model.Command {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if limit <= 0 {
		limit = 20
	}
	selected := make([]model.Command, 0, limit)
	for index := len(c.history) - 1; index >= 0 && len(selected) < limit; index-- {
		command := c.history[index]
		if zoneID != "" && command.ZoneID != zoneID {
			continue
		}
		selected = append(selected, command)
	}
	reversed := make([]model.Command, len(selected))
	for index := range selected {
		reversed[len(selected)-1-index] = selected[index]
	}
	return reversed
}

func (c *Controller) bumpVersionLocked() uint64 {
	c.nextVersion++
	return c.nextVersion
}
