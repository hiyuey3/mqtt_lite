package mqtt

import (
	"fmt"
	"log"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"mqtt-lite/config"
	"mqtt-lite/internal/acl"
	"mqtt-lite/internal/auth"
	"mqtt-lite/internal/storage"
)

const (
	ProtocolName    = "MQTT"
	ProtocolVersion = 4
)

type MessageType byte

const (
	CONNECT     MessageType = 1
	CONNACK     MessageType = 2
	PUBLISH     MessageType = 3
	PUBACK      MessageType = 4
	PUBREC      MessageType = 5
	PUBREL      MessageType = 6
	PUBCOMP     MessageType = 7
	SUBSCRIBE   MessageType = 8
	SUBACK      MessageType = 9
	UNSUBSCRIBE MessageType = 10
	UNSUBACK    MessageType = 11
	PINGREQ     MessageType = 12
	PINGRESP    MessageType = 13
	DISCONNECT  MessageType = 14
)

type QoS byte

const (
	QoS0 QoS = 0
	QoS1 QoS = 1
	QoS2 QoS = 2
)

type Server struct {
	config      *config.Config
	listener    net.Listener
	clients     map[string]*Client
	topics      map[string]*Topic
	sessions    map[string]*Session
	storage     storage.Storage
	auth        auth.Authenticator
	acl         acl.Authorizer
	broadcaster *Broadcaster
	mu          sync.RWMutex
	running     atomic.Bool
	stats       Stats
}

type Client struct {
	ID          string
	Conn        net.Conn
	Connected   bool
	KeepAlive   time.Duration
	LastPing    time.Time
	Subscriptions map[string]QoS
	mu          sync.RWMutex
}

type Topic struct {
	Name      string
	Retain    bool
	Retained  []byte
	QoS       QoS
	mu        sync.RWMutex
}

type Session struct {
	ClientID     string
	CleanSession bool
	Messages     []storage.StoredMessage
	mu           sync.RWMutex
}

type Stats struct {
	Connections       atomic.Int64
	ActiveConnections atomic.Int64
	MessagesSent      atomic.Int64
	MessagesReceived  atomic.Int64
	BytesReceived     atomic.Int64
	BytesSent         atomic.Int64
}

func NewServer(cfg *config.Config, store storage.Storage, auth auth.Authenticator, acl acl.Authorizer, broadcaster *Broadcaster) *Server {
	return &Server{
		config:      cfg,
		clients:     make(map[string]*Client),
		topics:      make(map[string]*Topic),
		sessions:    make(map[string]*Session),
		storage:     store,
		auth:        auth,
		acl:         acl,
		broadcaster: broadcaster,
	}
}

func (s *Server) Start() error {
	addr := fmt.Sprintf("%s:%d", s.config.Server.Host, s.config.Server.Port)
	
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to start listener: %w", err)
	}
	
	s.listener = listener
	s.running.Store(true)
	
	log.Printf("MQTT Server started on %s", addr)
	
	go s.acceptConnections()
	
	return nil
}

func (s *Server) Stop() error {
	s.running.Store(false)
	
	if s.listener != nil {
		if err := s.listener.Close(); err != nil {
			log.Printf("Error closing listener: %v", err)
		}
	}
	
	s.mu.Lock()
	for _, client := range s.clients {
		if client.Connected {
			client.Conn.Close()
		}
	}
	s.mu.Unlock()
	
	log.Println("MQTT Server stopped")
	return nil
}

func (s *Server) acceptConnections() {
	for s.running.Load() {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.running.Load() {
				log.Printf("Error accepting connection: %v", err)
			}
			continue
		}
		
		s.stats.Connections.Add(1)
		s.stats.ActiveConnections.Add(1)
		
		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer func() {
		conn.Close()
		s.stats.ActiveConnections.Add(-1)
	}()
	
	client := &Client{
		Conn:          conn,
		Connected:     false,
		Subscriptions: make(map[string]QoS),
		LastPing:      time.Now(),
	}
	
	buf := make([]byte, s.config.Server.MaxMessageSize)
	
	for s.running.Load() && client.Connected {
		conn.SetReadDeadline(time.Now().Add(time.Duration(s.config.Server.KeepAlive) * time.Second * 2))
		
		n, err := conn.Read(buf)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				s.disconnectClient(client)
				return
			}
			log.Printf("Error reading from client: %v", err)
			return
		}
		
		s.stats.BytesReceived.Add(int64(n))
		
		msgType := MessageType(buf[0] >> 4)
		
		switch msgType {
		case CONNECT:
			s.handleConnect(client, buf[:n])
		case PUBLISH:
			s.handlePublish(client, buf[:n])
		case SUBSCRIBE:
			s.handleSubscribe(client, buf[:n])
		case UNSUBSCRIBE:
			s.handleUnsubscribe(client, buf[:n])
		case PINGREQ:
			s.handlePingReq(client)
		case DISCONNECT:
			s.disconnectClient(client)
			return
		default:
			log.Printf("Unknown message type: %d", msgType)
		}
	}
}

func (s *Server) handleConnect(client *Client, data []byte) {
	if len(data) < 10 {
		s.sendConnAck(client, 2)
		return
	}
	
	protocolName := string(data[2 : 2+int(data[2])])
	protocolVersion := data[2+int(data[2])+1]
	
	if protocolName != ProtocolName || protocolVersion != ProtocolVersion {
		s.sendConnAck(client, 1)
		return
	}
	
	flags := data[2+int(data[2])+2]
	hasUsername := flags&0x80 != 0
	hasPassword := flags&0x40 != 0
	
	keepAlive := uint16(data[2+int(data[2])+3])<<8 | uint16(data[2+int(data[2])+4])
	client.KeepAlive = time.Duration(keepAlive) * time.Second
	
	payloadStart := 2+int(data[2])+5
	clientIDLen := int(data[payloadStart])<<8 | int(data[payloadStart+1])
	client.ID = string(data[payloadStart+2 : payloadStart+2+clientIDLen])
	
	if client.ID == "" {
		client.ID = fmt.Sprintf("client_%d", time.Now().UnixNano())
	}
	
	username := ""
	password := ""
	
	if hasUsername {
		offset := payloadStart + 2 + clientIDLen
		userLen := int(data[offset])<<8 | int(data[offset+1])
		username = string(data[offset+2 : offset+2+userLen])
		
		if hasPassword {
			passOffset := offset + 2 + userLen
			passLen := int(data[passOffset])<<8 | int(data[passOffset+1])
			password = string(data[passOffset+2 : passOffset+2+passLen])
		}
	}
	
	if s.config.Auth.Enabled {
		if !s.auth.Authenticate(username, password) {
			s.sendConnAck(client, 5)
			return
		}
	}
	
	s.mu.Lock()
	if existingClient, exists := s.clients[client.ID]; exists {
		existingClient.Conn.Close()
		delete(s.clients, client.ID)
	}
	s.clients[client.ID] = client
	s.mu.Unlock()
	
	client.Connected = true
	
	s.sendConnAck(client, 0)
	
	log.Printf("Client connected: %s", client.ID)
}

func (s *Server) sendConnAck(client *Client, returnCode byte) {
	connAck := []byte{0x20, 0x02, 0x00, returnCode}
	client.Conn.Write(connAck)
}

func (s *Server) handlePublish(client *Client, data []byte) {
	if len(data) < 2 {
		return
	}
	
	_ = (data[0] & 0x08) != 0
	qos := QoS((data[0] & 0x06) >> 1)
	retain := (data[0] & 0x01) != 0
	
	topicLen := int(data[2])<<8 | int(data[3])
	if len(data) < 4+topicLen {
		return
	}
	
	topic := string(data[4 : 4+topicLen])
	
	var messageID uint16
	var payloadStart int
	
	if qos > QoS0 {
		messageID = uint16(data[4+topicLen])<<8 | uint16(data[4+topicLen+1])
		payloadStart = 4 + topicLen + 2
	} else {
		payloadStart = 4 + topicLen
	}
	
	payload := data[payloadStart:]
	
	s.stats.MessagesReceived.Add(1)
	
	if s.config.ACL.Enabled && !s.acl.Authorize(client.ID, topic, "write") {
		return
	}
	
	s.mu.Lock()
	if _, exists := s.topics[topic]; !exists {
		s.topics[topic] = &Topic{Name: topic}
	}
	topicObj := s.topics[topic]
	s.mu.Unlock()
	
	if retain {
		topicObj.mu.Lock()
		topicObj.Retain = true
		topicObj.Retained = payload
		topicObj.QoS = qos
		topicObj.mu.Unlock()
	}
	
	if s.storage != nil {
		s.storage.StoreMessage(topic, payload, int(qos))
	}
	
	go s.publishMessage(topic, qos, payload)
	
	if qos == QoS1 {
		pubAck := []byte{0x40, 0x02, byte(messageID >> 8), byte(messageID)}
		client.Conn.Write(pubAck)
	}
}

func (s *Server) publishMessage(topic string, qos QoS, payload []byte) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	for _, client := range s.clients {
		if !client.Connected {
			continue
		}
		
		client.mu.RLock()
		subQoS, subscribed := client.Subscriptions[topic]
		client.mu.RUnlock()
		
		if subscribed {
			if s.config.ACL.Enabled && !s.acl.Authorize(client.ID, topic, "read") {
				continue
			}
			
			effectiveQoS := qos
			if subQoS < qos {
				effectiveQoS = subQoS
			}
			
			go s.sendMessage(client, topic, payload, effectiveQoS)
			s.stats.MessagesSent.Add(1)
		}
	}
	
	// 广播到WebSocket客户端
	if s.broadcaster != nil {
		s.broadcaster.BroadcastMessage(topic, payload)
	}
}

func (s *Server) sendMessage(client *Client, topic string, payload []byte, qos QoS) {
	topicLen := len(topic)
	payloadLen := len(payload)
	
	var msg []byte
	
	if qos == QoS0 {
		msg = make([]byte, 4+topicLen+payloadLen)
		msg[0] = byte(PUBLISH << 4)
		msg[1] = byte(2 + topicLen + payloadLen)
		msg[2] = byte(topicLen >> 8)
		msg[3] = byte(topicLen)
		copy(msg[4:], topic)
		copy(msg[4+topicLen:], payload)
	} else {
		messageID := uint16(time.Now().UnixNano() & 0xFFFF)
		msg = make([]byte, 6+topicLen+payloadLen)
		msg[0] = byte(PUBLISH<<4) | byte(qos<<1)
		msg[1] = byte(4 + topicLen + payloadLen)
		msg[2] = byte(topicLen >> 8)
		msg[3] = byte(topicLen)
		copy(msg[4:], topic)
		msg[4+topicLen] = byte(messageID >> 8)
		msg[4+topicLen+1] = byte(messageID)
		copy(msg[6+topicLen:], payload)
	}
	
	client.Conn.Write(msg)
	s.stats.BytesSent.Add(int64(len(msg)))
}

func (s *Server) handleSubscribe(client *Client, data []byte) {
	if len(data) < 3 {
		return
	}
	
	messageID := uint16(data[2])<<8 | uint16(data[3])
	
	offset := 4
	var grantedQoS []byte
	
	for offset < len(data) {
		topicLen := int(data[offset])<<8 | int(data[offset+1])
		if offset+2+topicLen >= len(data) {
			break
		}
		
		topic := string(data[offset+2 : offset+2+topicLen])
		reqQoS := data[offset+2+topicLen]
		
		if s.config.ACL.Enabled && !s.acl.Authorize(client.ID, topic, "read") {
			grantedQoS = append(grantedQoS, 0x80)
		} else {
			client.mu.Lock()
			client.Subscriptions[topic] = QoS(reqQoS)
			client.mu.Unlock()
			grantedQoS = append(grantedQoS, reqQoS)
			
			log.Printf("Client %s subscribed to %s (QoS %d)", client.ID, topic, reqQoS)
		}
		
		offset += 2 + topicLen + 1
	}
	
	subAck := []byte{0x90, byte(2 + len(grantedQoS)), byte(messageID >> 8), byte(messageID)}
	subAck = append(subAck, grantedQoS...)
	client.Conn.Write(subAck)
}

func (s *Server) handleUnsubscribe(client *Client, data []byte) {
	if len(data) < 4 {
		return
	}
	
	messageID := uint16(data[2])<<8 | uint16(data[3])
	
	offset := 4
	for offset < len(data) {
		topicLen := int(data[offset])<<8 | int(data[offset+1])
		if offset+2+topicLen > len(data) {
			break
		}
		
		topic := string(data[offset+2 : offset+2+topicLen])
		
		client.mu.Lock()
		delete(client.Subscriptions, topic)
		client.mu.Unlock()
		
		log.Printf("Client %s unsubscribed from %s", client.ID, topic)
		
		offset += 2 + topicLen
	}
	
	unsubAck := []byte{0xB0, 0x02, byte(messageID >> 8), byte(messageID)}
	client.Conn.Write(unsubAck)
}

func (s *Server) handlePingReq(client *Client) {
	pingResp := []byte{0xD0, 0x00}
	client.Conn.Write(pingResp)
	client.LastPing = time.Now()
}

func (s *Server) disconnectClient(client *Client) {
	if !client.Connected {
		return
	}
	
	client.Connected = false
	
	s.mu.Lock()
	delete(s.clients, client.ID)
	s.mu.Unlock()
	
	log.Printf("Client disconnected: %s", client.ID)
}

func (s *Server) GetStats() Stats {
	return s.stats
}

func (s *Server) GetBroadcaster() *Broadcaster {
	return s.broadcaster
}
