package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type StoredMessage struct {
	ID        int64     `json:"id"`
	Topic     string    `json:"topic"`
	Payload   []byte    `json:"payload"`
	QoS       int       `json:"qos"`
	Timestamp time.Time `json:"timestamp"`
}

type Storage interface {
	StoreMessage(topic string, payload []byte, qos int) error
	GetMessages(topic string, limit int) ([]StoredMessage, error)
	Close() error
}

type MemoryStorage struct {
	messages map[string][]StoredMessage
	mu       sync.RWMutex
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		messages: make(map[string][]StoredMessage),
	}
}

func (s *MemoryStorage) StoreMessage(topic string, payload []byte, qos int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	msg := StoredMessage{
		ID:        time.Now().UnixNano(),
		Topic:     topic,
		Payload:   payload,
		QoS:       qos,
		Timestamp: time.Now(),
	}
	
	s.messages[topic] = append(s.messages[topic], msg)
	
	if len(s.messages[topic]) > 1000 {
		s.messages[topic] = s.messages[topic][len(s.messages[topic])-1000:]
	}
	
	return nil
}

func (s *MemoryStorage) GetMessages(topic string, limit int) ([]StoredMessage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	msgs, exists := s.messages[topic]
	if !exists {
		return []StoredMessage{}, nil
	}
	
	if limit <= 0 || limit >= len(msgs) {
		return msgs, nil
	}
	
	return msgs[len(msgs)-limit:], nil
}

func (s *MemoryStorage) Close() error {
	return nil
}

type FileStorage struct {
	basePath string
	mu       sync.Mutex
}

func NewFileStorage(basePath string) (*FileStorage, error) {
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, err
	}
	
	return &FileStorage{
		basePath: basePath,
	}, nil
}

func (s *FileStorage) StoreMessage(topic string, payload []byte, qos int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	safeTopic := strings.ReplaceAll(topic, "/", "_")
	safeTopic = strings.ReplaceAll(safeTopic, "+", "_")
	safeTopic = strings.ReplaceAll(safeTopic, "#", "_")
	
	filePath := filepath.Join(s.basePath, safeTopic+".json")
	
	var msgs []StoredMessage
	
	if data, err := os.ReadFile(filePath); err == nil {
		json.Unmarshal(data, &msgs)
	}
	
	msg := StoredMessage{
		ID:        time.Now().UnixNano(),
		Topic:     topic,
		Payload:   payload,
		QoS:       qos,
		Timestamp: time.Now(),
	}
	
	msgs = append(msgs, msg)
	
	if len(msgs) > 1000 {
		msgs = msgs[len(msgs)-1000:]
	}
	
	data, err := json.MarshalIndent(msgs, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(filePath, data, 0644)
}

func (s *FileStorage) GetMessages(topic string, limit int) ([]StoredMessage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	safeTopic := strings.ReplaceAll(topic, "/", "_")
	safeTopic = strings.ReplaceAll(safeTopic, "+", "_")
	safeTopic = strings.ReplaceAll(safeTopic, "#", "_")
	
	filePath := filepath.Join(s.basePath, safeTopic+".json")
	
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []StoredMessage{}, nil
		}
		return nil, err
	}
	
	var msgs []StoredMessage
	if err := json.Unmarshal(data, &msgs); err != nil {
		return nil, err
	}
	
	if limit <= 0 || limit >= len(msgs) {
		return msgs, nil
	}
	
	return msgs[len(msgs)-limit:], nil
}

func (s *FileStorage) Close() error {
	return nil
}
