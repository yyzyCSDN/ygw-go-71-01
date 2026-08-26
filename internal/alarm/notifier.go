package alarm

import (
	"sort"
	"sync"
	"time"

	"greenhouse/internal/model"
)

type Notifier struct {
	mu     sync.Mutex
	alerts []model.Alert
	nextID uint64
}

func NewNotifier() *Notifier {
	return &Notifier{nextID: 1}
}

func (n *Notifier) Send(zoneID, level, message string) error {
	if zoneID == "" || message == "" {
		return model.ErrZoneRequired
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.alerts = append(n.alerts, model.Alert{
		ID:        n.nextID,
		ZoneID:    zoneID,
		Level:     level,
		Message:   message,
		CreatedAt: time.Now().UTC(),
	})
	n.nextID++
	return nil
}

func (n *Notifier) Recent(zoneID string, since time.Time, limit int) []model.Alert {
	n.mu.Lock()
	defer n.mu.Unlock()
	if limit <= 0 {
		limit = 20
	}
	var selected []model.Alert
	for index := len(n.alerts) - 1; index >= 0 && len(selected) < limit; index-- {
		alert := n.alerts[index]
		if zoneID != "" && alert.ZoneID != zoneID {
			continue
		}
		if alert.CreatedAt.Before(since) {
			continue
		}
		selected = append(selected, alert)
	}
	sort.Slice(selected, func(i, j int) bool { return selected[i].CreatedAt.Before(selected[j].CreatedAt) })
	return selected
}

func (n *Notifier) Count() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.alerts)
}
