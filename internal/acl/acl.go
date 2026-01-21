package acl

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
)

type Authorizer interface {
	Authorize(clientID, topic, action string) bool
}

type FileAuthorizer struct {
	policies []Policy
	mu       sync.RWMutex
}

type Policy struct {
	ClientID string   `json:"client_id"`
	Topic    string   `json:"topic"`
	Action   string   `json:"action"`
	Access   bool     `json:"access"`
}

func NewFileAuthorizer(filePath string) (*FileAuthorizer, error) {
	auth := &FileAuthorizer{
		policies: make([]Policy, 0),
	}
	
	if err := auth.loadPolicies(filePath); err != nil {
		return nil, err
	}
	
	return auth, nil
}

func (a *FileAuthorizer) loadPolicies(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	
	return json.Unmarshal(data, &a.policies)
}

func (a *FileAuthorizer) Authorize(clientID, topic, action string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	
	for _, policy := range a.policies {
		if a.matchClient(policy.ClientID, clientID) && 
		   a.matchTopic(policy.Topic, topic) && 
		   a.matchAction(policy.Action, action) {
			return policy.Access
		}
	}
	
	return false
}

func (a *FileAuthorizer) matchClient(pattern, clientID string) bool {
	if pattern == "*" {
		return true
	}
	if pattern == clientID {
		return true
	}
	if strings.HasPrefix(pattern, "+") {
		return true
	}
	return false
}

func (a *FileAuthorizer) matchTopic(pattern, topic string) bool {
	if pattern == "#" {
		return true
	}
	if pattern == topic {
		return true
	}
	
	patternParts := strings.Split(pattern, "/")
	topicParts := strings.Split(topic, "/")
	
	for i := 0; i < len(patternParts); i++ {
		if i >= len(topicParts) {
			return false
		}
		
		if patternParts[i] == "+" {
			continue
		}
		
		if patternParts[i] == "#" {
			return true
		}
		
		if patternParts[i] != topicParts[i] {
			return false
		}
	}
	
	return len(patternParts) == len(topicParts)
}

func (a *FileAuthorizer) matchAction(pattern, action string) bool {
	if pattern == "*" {
		return true
	}
	return pattern == action
}

type MemoryAuthorizer struct {
	policies []Policy
	mu       sync.RWMutex
}

func NewMemoryAuthorizer() *MemoryAuthorizer {
	return &MemoryAuthorizer{
		policies: make([]Policy, 0),
	}
}

func (a *MemoryAuthorizer) AddPolicy(clientID, topic, action string, access bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	
	a.policies = append(a.policies, Policy{
		ClientID: clientID,
		Topic:    topic,
		Action:   action,
		Access:   access,
	})
}

func (a *MemoryAuthorizer) Authorize(clientID, topic, action string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	
	for _, policy := range a.policies {
		if a.matchClient(policy.ClientID, clientID) && 
		   a.matchTopic(policy.Topic, topic) && 
		   a.matchAction(policy.Action, action) {
			return policy.Access
		}
	}
	
	return false
}

func (a *MemoryAuthorizer) matchClient(pattern, clientID string) bool {
	if pattern == "*" {
		return true
	}
	return pattern == clientID
}

func (a *MemoryAuthorizer) matchTopic(pattern, topic string) bool {
	if pattern == "#" {
		return true
	}
	if pattern == topic {
		return true
	}
	
	patternParts := strings.Split(pattern, "/")
	topicParts := strings.Split(topic, "/")
	
	for i := 0; i < len(patternParts); i++ {
		if i >= len(topicParts) {
			return false
		}
		
		if patternParts[i] == "+" {
			continue
		}
		
		if patternParts[i] == "#" {
			return true
		}
		
		if patternParts[i] != topicParts[i] {
			return false
		}
	}
	
	return len(patternParts) == len(topicParts)
}

func (a *MemoryAuthorizer) matchAction(pattern, action string) bool {
	if pattern == "*" {
		return true
	}
	return pattern == action
}

type NoAuthorizer struct{}

func NewNoAuthorizer() *NoAuthorizer {
	return &NoAuthorizer{}
}

func (a *NoAuthorizer) Authorize(clientID, topic, action string) bool {
	return true
}
