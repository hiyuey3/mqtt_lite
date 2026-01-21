package auth

import (
	"encoding/json"
	"os"
	"sync"
)

type Authenticator interface {
	Authenticate(username, password string) bool
}

type FileAuthenticator struct {
	users map[string]string
	mu    sync.RWMutex
}

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func NewFileAuthenticator(filePath string) (*FileAuthenticator, error) {
	auth := &FileAuthenticator{
		users: make(map[string]string),
	}
	
	if err := auth.loadUsers(filePath); err != nil {
		return nil, err
	}
	
	return auth, nil
}

func (a *FileAuthenticator) loadUsers(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	
	var users []User
	if err := json.Unmarshal(data, &users); err != nil {
		return err
	}
	
	a.mu.Lock()
	defer a.mu.Unlock()
	
	for _, user := range users {
		a.users[user.Username] = user.Password
	}
	
	return nil
}

func (a *FileAuthenticator) Authenticate(username, password string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	
	storedPassword, exists := a.users[username]
	if !exists {
		return false
	}
	
	return storedPassword == password
}

type MemoryAuthenticator struct {
	users map[string]string
	mu    sync.RWMutex
}

func NewMemoryAuthenticator() *MemoryAuthenticator {
	return &MemoryAuthenticator{
		users: make(map[string]string),
	}
}

func (a *MemoryAuthenticator) AddUser(username, password string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	
	a.users[username] = password
}

func (a *MemoryAuthenticator) Authenticate(username, password string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	
	storedPassword, exists := a.users[username]
	if !exists {
		return false
	}
	
	return storedPassword == password
}

type NoAuthenticator struct{}

func NewNoAuthenticator() *NoAuthenticator {
	return &NoAuthenticator{}
}

func (a *NoAuthenticator) Authenticate(username, password string) bool {
	return true
}
