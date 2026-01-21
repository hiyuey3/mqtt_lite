package ws

import (
	"encoding/hex"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"mqtt-lite/config"
	"mqtt-lite/internal/mqtt"

	"github.com/gorilla/websocket"
)

// WebSocketServer WebSocket服务器，处理MQTT over WebSocket连接
type WebSocketServer struct {
	config   *config.Config              // 配置信息
	server   *mqtt.Server                // MQTT服务器实例
	upgrader websocket.Upgrader          // WebSocket升级器
	mu       sync.RWMutex                // 客户端映射的读写锁
	clients  map[string]*WebSocketClient // 所有WebSocket客户端，key为客户端ID
}

// WebSocketClient WebSocket客户端连接
type WebSocketClient struct {
	ID            string              // 客户端唯一标识
	Conn          *websocket.Conn     // WebSocket连接对象
	Server        *mqtt.Server        // MQTT服务器引用
	Connected     bool                // 连接状态
	Subscriptions map[string]mqtt.QoS // 订阅的主题列表，key为主题，value为QoS
	mu            sync.RWMutex        // 订阅信息的读写锁
	writeMu       sync.Mutex          // 写入互斥锁，防止并发写入导致panic
}

// NewWebSocketServer 创建新的WebSocket服务器
// cfg: 配置信息
// server: MQTT服务器实例，用于消息转发
func NewWebSocketServer(cfg *config.Config, server *mqtt.Server) *WebSocketServer {
	ws := &WebSocketServer{
		config: cfg,
		server: server,
		upgrader: websocket.Upgrader{
			// 允许所有来源的WebSocket连接
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
			// 支持的MQTT子协议
			Subprotocols: []string{"mqtt", "mqttv3.1", "mqttv3.1.1"},
		},
		clients: make(map[string]*WebSocketClient),
	}

	// 注册到服务器的broadcaster，实现消息广播
	if server != nil && server.GetBroadcaster() != nil {
		server.GetBroadcaster().AddBroadcaster(ws)
	}

	return ws
}

// Start 启动WebSocket服务器
// 返回error: 启动失败时的错误
func (ws *WebSocketServer) Start() error {
	// 注册WebSocket处理路径
	http.HandleFunc("/mqtt", ws.handleConnection)

	// 启动HTTP服务器
	addr := ws.config.Server.WSHost + ":" + strconv.Itoa(ws.config.Server.WSPort)

	go func() {
		log.Printf("WebSocket server started on %s", addr)
		if err := http.ListenAndServe(addr, nil); err != nil {
			log.Printf("WebSocket server error: %v", err)
		}
	}()

	return nil
}

// Stop 停止WebSocket服务器，关闭所有客户端连接
func (ws *WebSocketServer) Stop() error {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	// 关闭所有活跃的客户端连接
	for _, client := range ws.clients {
		if client.Connected {
			client.Conn.Close()
		}
	}

	return nil
}

// handleConnection 处理WebSocket连接请求
// w: HTTP响应写入器
// r: HTTP请求
func (ws *WebSocketServer) handleConnection(w http.ResponseWriter, r *http.Request) {
	// 升级HTTP连接为WebSocket连接
	conn, err := ws.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	// 创建新的WebSocket客户端
	client := &WebSocketClient{
		ID:            "ws_" + hex.EncodeToString([]byte(time.Now().String())),
		Conn:          conn,
		Server:        ws.server,
		Connected:     true,
		Subscriptions: make(map[string]mqtt.QoS),
	}

	// 保存到客户端列表
	ws.mu.Lock()
	ws.clients[client.ID] = client
	ws.mu.Unlock()

	// 确保连接关闭时清理资源
	defer func() {
		conn.Close()
		client.Connected = false
		ws.mu.Lock()
		delete(ws.clients, client.ID)
		ws.mu.Unlock()
	}()

	log.Printf("WebSocket client connected: %s", client.ID)

	// 开始处理客户端消息
	ws.handleMessages(client)
}

// handleMessages 处理来自WebSocket客户端的消息循环
// client: WebSocket客户端实例
func (ws *WebSocketServer) handleMessages(client *WebSocketClient) {
	for client.Connected {
		conn := client.Conn
		// 设置读取超时，防止连接卡死
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))

		// 读取消息
		_, data, err := conn.ReadMessage()
		if err != nil {
			// 忽略正常关闭错误
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// 处理消息
		ws.processMessage(client, data)
	}
}

// processMessage 根据消息类型分发处理
// client: WebSocket客户端实例
// data: MQTT消息二进制数据
func (ws *WebSocketServer) processMessage(client *WebSocketClient, data []byte) {
	if len(data) == 0 {
		return
	}

	// 获取MQTT消息类型（高4位）
	msgType := mqtt.MessageType(data[0] >> 4)

	switch msgType {
	case mqtt.CONNECT:
		ws.handleConnect(client, data)
	case mqtt.PUBLISH:
		ws.handlePublish(client, data)
	case mqtt.SUBSCRIBE:
		ws.handleSubscribe(client, data)
	case mqtt.UNSUBSCRIBE:
		ws.handleUnsubscribe(client, data)
	case mqtt.PINGREQ:
		ws.handlePingReq(client)
	case mqtt.DISCONNECT:
		// 客户端主动断开连接
		client.Conn.Close()
		client.Connected = false
	}
}

// handleConnect 处理MQTT CONNECT消息，返回CONNACK
// client: WebSocket客户端实例
// data: CONNECT消息数据
func (ws *WebSocketServer) handleConnect(client *WebSocketClient, data []byte) {
	// 构建CONNACK消息: [固定头部, 剩余长度, 连接确认标志, 返回码]
	// 返回码0x00表示连接成功
	connAck := []byte{0x20, 0x02, 0x00, 0x00}

	// 使用互斥锁保护写入操作
	client.writeMu.Lock()
	client.Conn.WriteMessage(websocket.BinaryMessage, connAck)
	client.writeMu.Unlock()

	log.Printf("WebSocket client connected: %s", client.ID)
}

// handlePublish 处理MQTT PUBLISH消息
// client: WebSocket客户端实例
// data: PUBLISH消息数据
func (ws *WebSocketServer) handlePublish(client *WebSocketClient, data []byte) {
	if len(data) < 4 {
		return
	}

	// 解析消息标志
	qos := mqtt.QoS((data[0] & 0x06) >> 1) // 从高4位获取QoS

	// 解析主题名称长度（大端序）
	topicLen := int(data[2])<<8 | int(data[3])
	if len(data) < 4+topicLen {
		return
	}

	// 解析主题名称
	topic := string(data[4 : 4+topicLen])

	var messageID uint16
	var payloadStart int

	// QoS > 0时包含消息ID
	if qos > mqtt.QoS0 {
		if len(data) < 6+topicLen {
			return
		}
		messageID = uint16(data[4+topicLen])<<8 | uint16(data[4+topicLen+1])
		payloadStart = 4 + topicLen + 2
	} else {
		payloadStart = 4 + topicLen
	}

	// 解析消息内容
	payload := data[payloadStart:]

	log.Printf("WebSocket publish: %s = %s", topic, string(payload))

	// 广播消息到所有订阅者
	ws.server.GetBroadcaster().BroadcastMessage(topic, payload)

	// QoS 1需要回复PUBACK
	if qos == mqtt.QoS1 {
		pubAck := []byte{0x40, 0x02, byte(messageID >> 8), byte(messageID)}
		client.writeMu.Lock()
		client.Conn.WriteMessage(websocket.BinaryMessage, pubAck)
		client.writeMu.Unlock()
	}
}

// handleSubscribe 处理MQTT SUBSCRIBE消息
// client: WebSocket客户端实例
// data: SUBSCRIBE消息数据
func (ws *WebSocketServer) handleSubscribe(client *WebSocketClient, data []byte) {
	if len(data) < 4 {
		return
	}

	// 解析消息ID
	messageID := uint16(data[2])<<8 | uint16(data[3])

	offset := 4
	var grantedQoS []byte // 授予的QoS列表

	// 循环解析所有订阅主题（支持一次订阅多个主题）
	for offset < len(data) {
		topicLen := int(data[offset])<<8 | int(data[offset+1])
		if offset+2+topicLen >= len(data) {
			break
		}

		// 解析主题名称
		topic := string(data[offset+2 : offset+2+topicLen])
		// 解析请求的QoS
		reqQoS := data[offset+2+topicLen]

		// 保存订阅
		client.mu.Lock()
		client.Subscriptions[topic] = mqtt.QoS(reqQoS)
		client.mu.Unlock()

		// 记录授予的QoS
		grantedQoS = append(grantedQoS, reqQoS)

		log.Printf("WebSocket client %s subscribed to %s (QoS %d)", client.ID, topic, reqQoS)

		offset += 2 + topicLen + 1
	}

	// 构建SUBACK消息: [固定头部, 剩余长度, 消息ID高字节, 消息ID低字节, 授予的QoS列表]
	subAck := []byte{0x90, byte(2 + len(grantedQoS)), byte(messageID >> 8), byte(messageID)}
	subAck = append(subAck, grantedQoS...)

	// 使用互斥锁保护写入操作
	client.writeMu.Lock()
	client.Conn.WriteMessage(websocket.BinaryMessage, subAck)
	client.writeMu.Unlock()
}

// handleUnsubscribe 处理MQTT UNSUBSCRIBE消息
// client: WebSocket客户端实例
// data: UNSUBSCRIBE消息数据
func (ws *WebSocketServer) handleUnsubscribe(client *WebSocketClient, data []byte) {
	if len(data) < 4 {
		return
	}

	// 解析消息ID
	messageID := uint16(data[2])<<8 | uint16(data[3])

	offset := 4
	// 循环解析所有取消订阅的主题
	for offset < len(data) {
		topicLen := int(data[offset])<<8 | int(data[offset+1])
		if offset+2+topicLen > len(data) {
			break
		}

		// 解析主题名称
		topic := string(data[offset+2 : offset+2+topicLen])

		// 从订阅列表中删除
		client.mu.Lock()
		delete(client.Subscriptions, topic)
		client.mu.Unlock()

		log.Printf("WebSocket client %s unsubscribed from %s", client.ID, topic)

		offset += 2 + topicLen
	}

	// 构建UNSUBACK消息
	unsubAck := []byte{0xB0, 0x02, byte(messageID >> 8), byte(messageID)}
	client.writeMu.Lock()
	client.Conn.WriteMessage(websocket.BinaryMessage, unsubAck)
	client.writeMu.Unlock()
}

// handlePingReq 处理MQTT PINGREQ心跳请求，返回PINGRESP
// client: WebSocket客户端实例
func (ws *WebSocketServer) handlePingReq(client *WebSocketClient) {
	// PINGRESP消息: [固定头部 0xD0, 剩余长度 0x00]
	pingResp := []byte{0xD0, 0x00}
	client.writeMu.Lock()
	client.Conn.WriteMessage(websocket.BinaryMessage, pingResp)
	client.writeMu.Unlock()
}

// BroadcastMessage 广播消息到所有订阅了该主题的WebSocket客户端
// topic: 消息主题
// payload: 消息内容
func (ws *WebSocketServer) BroadcastMessage(topic string, payload []byte) {
	ws.mu.RLock()
	defer ws.mu.RUnlock()

	// 遍历所有WebSocket客户端
	for _, client := range ws.clients {
		if !client.Connected {
			continue
		}

		// 检查客户端是否订阅了该主题
		client.mu.RLock()
		_, subscribed := client.Subscriptions[topic]
		client.mu.RUnlock()

		if !subscribed {
			continue
		}

		// 构建PUBLISH消息
		topicLen := len(topic)
		msg := make([]byte, 4+topicLen+len(payload))
		msg[0] = byte(mqtt.PUBLISH << 4)           // 固定头部: 消息类型
		msg[1] = byte(2 + topicLen + len(payload)) // 剩余长度
		msg[2] = byte(topicLen >> 8)               // 主题长度高字节
		msg[3] = byte(topicLen)                    // 主题长度低字节
		copy(msg[4:], topic)                       // 主题名称
		copy(msg[4+topicLen:], payload)            // 消息内容

		// 使用互斥锁保护写入操作，防止并发写入导致panic
		client.writeMu.Lock()
		client.Conn.WriteMessage(websocket.BinaryMessage, msg)
		client.writeMu.Unlock()
	}
}
