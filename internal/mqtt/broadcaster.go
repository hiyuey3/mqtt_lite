package mqtt

import "sync"

// MessageBroadcaster 接口用于消息广播
type MessageBroadcaster interface {
	BroadcastMessage(topic string, payload []byte)
}

// Broadcaster 用于管理所有消息广播器
type Broadcaster struct {
	broadcasters []MessageBroadcaster
	mu           sync.RWMutex
}

func NewBroadcaster() *Broadcaster {
	return &Broadcaster{
		broadcasters: make([]MessageBroadcaster, 0),
	}
}

func (b *Broadcaster) AddBroadcaster(bc MessageBroadcaster) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.broadcasters = append(b.broadcasters, bc)
}

func (b *Broadcaster) BroadcastMessage(topic string, payload []byte) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	
	for _, bc := range b.broadcasters {
		go bc.BroadcastMessage(topic, payload)
	}
}
