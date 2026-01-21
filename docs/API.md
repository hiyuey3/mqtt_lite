# API文档

## 连接协议

### CONNECT - 连接服务器

**固定头部**

```
Byte 1: 0x10
Byte 2: 剩余长度
```

**可变头部**

- 协议名称长度(2字节)
- 协议名称(6字节): "MQTT"
- 协议版本(1字节): 4
- 连接标志(1字节)
- 保活时间(2字节)

**有效载荷**

- 客户端ID(2字节长度 + UTF-8字符串)
- 用户名(可选)
- 密码(可选)

**连接标志**

| Bit 7 | Bit 6 | Bit 5 | Bit 4 | Bit 3 | Bit 2 | Bit 1 | Bit 0 |
|-------|-------|-------|-------|-------|-------|-------|-------|
| 用户名 | 密码 | 遗嘱QoS | 遗嘱保留 | 遗嘱标志 | 清除会话 | 0 | 0 |

**响应: CONNACK**

```
Byte 1: 0x20
Byte 2: 0x02
Byte 3: 会话呈现标志
Byte 4: 返回码
```

**返回码**

| 值 | 说明 |
|----|------|
| 0  | 连接已接受 |
| 1  | 协议版本不可接受 |
| 2  | 客户端ID被拒绝 |
| 3  | 服务不可用 |
| 4  | 用户名或密码错误 |
| 5  | 未授权 |

### PUBLISH - 发布消息

**固定头部**

```
Byte 1: 消息类型 | 重发标志 | QoS级别 | 保留标志
Byte 2: 剩余长度
```

**可变头部**

- 主题名称长度(2字节)
- 主题名称(UTF-8字符串)
- 消息ID(仅QoS 1/2, 2字节)

**有效载荷**

- 消息内容

**QoS 1响应: PUBACK**

```
Byte 1: 0x40
Byte 2: 0x02
Byte 3-4: 消息ID
```

### SUBSCRIBE - 订阅主题

**固定头部**

```
Byte 1: 0x82
Byte 2: 剩余长度
```

**可变头部**

- 消息ID(2字节)

**有效载荷**

- 主题过滤器长度(2字节)
- 主题过滤器(UTF-8字符串)
- 请求QoS(1字节)

**响应: SUBACK**

```
Byte 1: 0x90
Byte 2: 剩余长度
Byte 3-4: 消息ID
Byte 5-N: 授权QoS列表
```

**授权QoS**

| 值 | 说明 |
|----|------|
| 0  | 成功(QoS 0) |
| 1  | 成功(QoS 1) |
| 2  | 成功(QoS 2) |
| 0x80 | 失败 |

### UNSUBSCRIBE - 取消订阅

**固定头部**

```
Byte 1: 0xA2
Byte 2: 剩余长度
```

**可变头部**

- 消息ID(2字节)

**有效载荷**

- 主题过滤器列表

**响应: UNSUBACK**

```
Byte 1: 0xB0
Byte 2: 0x02
Byte 3-4: 消息ID
```

### PINGREQ - 心跳请求

**固定头部**

```
Byte 1: 0xC0
Byte 2: 0x00
```

**响应: PINGRESP**

```
Byte 1: 0xD0
Byte 2: 0x00
```

### DISCONNECT - 断开连接

**固定头部**

```
Byte 1: 0xE0
Byte 2: 0x00
```

## WebSocket API

### 连接端点

```
ws://host:port/mqtt
```

### 子协议

- `mqtt`
- `mqttv3.1`
- `mqttv3.1.1`

### 消息格式

WebSocket传输的二进制消息与MQTT协议消息格式相同。

## 配置API

### 加载配置

```go
cfg, err := config.Load("config/config.yaml")
if err != nil {
    log.Fatal(err)
}
```

### 获取配置

```go
cfg := config.Get()
```

### 验证配置

```go
if err := cfg.Validate(); err != nil {
    log.Fatal(err)
}
```

## 认证API

### 文件认证器

```go
auth, err := auth.NewFileAuthenticator("config/users.json")
if err != nil {
    log.Fatal(err)
}

if auth.Authenticate(username, password) {
    // 认证成功
}
```

### 内存认证器

```go
auth := auth.NewMemoryAuthenticator()
auth.AddUser("admin", "password")

if auth.Authenticate(username, password) {
    // 认证成功
}
```

## ACL API

### 文件授权器

```go
acl, err := acl.NewFileAuthorizer("config/policies.json")
if err != nil {
    log.Fatal(err)
}

if acl.Authorize(clientID, topic, "read") {
    // 授权成功
}
```

### 内存授权器

```go
acl := acl.NewMemoryAuthorizer()
acl.AddPolicy("user1", "user1/#", "read", true)

if acl.Authorize(clientID, topic, "read") {
    // 授权成功
}
```

## 存储API

### 内存存储

```go
store := storage.NewMemoryStorage()

err := store.StoreMessage(topic, payload, qos)
if err != nil {
    log.Fatal(err)
}

messages, err := store.GetMessages(topic, 10)
```

### 文件存储

```go
store, err := storage.NewFileStorage("./data")
if err != nil {
    log.Fatal(err)
}

err := store.StoreMessage(topic, payload, qos)
if err != nil {
    log.Fatal(err)
}

messages, err := store.GetMessages(topic, 10)
```

## 统计API

```go
stats := server.GetStats()

connections := stats.Connections.Load()
activeConnections := stats.ActiveConnections.Load()
messagesSent := stats.MessagesSent.Load()
messagesReceived := stats.MessagesReceived.Load()
```

## 主题通配符

### 单级通配符 +

匹配单个主题级别：

- `sensor/+` 匹配 `sensor/temp`, `sensor/hum`
- 不匹配 `sensor`, `sensor/temp/value`

### 多级通配符 #

匹配任意数量主题级别：

- `sensor/#` 匹配 `sensor`, `sensor/temp`, `sensor/temp/value`
- 只能作为主题过滤器的最后字符

## QoS级别

### QoS 0 - 最多一次

消息最多传递一次，可能丢失

### QoS 1 - 至少一次

消息至少传递一次，可能重复

流程：
1. PUBLISH → 2. PUBACK

### QoS 2 - 只有一次

消息只传递一次，保证不丢失不重复

流程：
1. PUBLISH → 2. PUBREC → 3. PUBREL → 4. PUBCOMP
