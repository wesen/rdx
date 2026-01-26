package session_registry

import (
	"sort"
	"sync"
	"time"

	"github.com/go-go-golems/rdx/pkg/rtk"
)

type Session struct {
	InstanceID string
	AppName    string
	FirstSeen  time.Time
	LastSeen   time.Time
	Meta       map[string]interface{}
	Label      string
}

type Registry struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

func NewRegistry() *Registry {
	return &Registry{sessions: map[string]*Session{}}
}

func (r *Registry) Observe(msg *rtk.SocketClusterRelayMessage, now time.Time) {
	if msg == nil {
		return
	}
	instanceID := msg.EffectiveInstanceID()
	if instanceID == "" {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	entry, ok := r.sessions[instanceID]
	if !ok {
		entry = &Session{
			InstanceID: instanceID,
			FirstSeen:  now,
			Meta: map[string]interface{}{
				"transport": "socketcluster",
				"id":        msg.ID,
				"name":      msg.Name,
				"type":      msg.Type,
			},
		}
		r.sessions[instanceID] = entry
	}

	entry.LastSeen = now
	if entry.AppName == "" && msg.Name != "" {
		entry.AppName = msg.Name
		entry.Meta["name"] = msg.Name
	}
}

func (r *Registry) List() []Session {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]Session, 0, len(r.sessions))
	for _, session := range r.sessions {
		copy := *session
		list = append(list, copy)
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].LastSeen.Equal(list[j].LastSeen) {
			return list[i].InstanceID < list[j].InstanceID
		}
		return list[i].LastSeen.After(list[j].LastSeen)
	})

	return list
}

func ApplyLabels(sessions []Session, labels map[string]string) []Session {
	if len(labels) == 0 {
		return sessions
	}
	for idx, session := range sessions {
		if label, ok := labels[session.InstanceID]; ok {
			sessions[idx].Label = label
		}
	}
	return sessions
}
