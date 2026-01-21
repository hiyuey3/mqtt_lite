# MQTT Lite 服务器

一个轻量级、高性能的MQTT 3.1.1协议服务器，使用Go语言实现。

## 功能特性

- **MQTT 3.1.1协议完整支持**
  - QoS 0, 1, 2支持
  - 持久会话
  - 遗嘱消息
  - 保留消息

- **认证与授权**
  - 文件/内存认证
  - ACL权限控制
  - 支持通配符匹配

- **多种连接方式**
  - TCP原生协议
  - WebSocket支持
  - TLS/SSL加密连接

- **消息持久化**
  - 内存存储
  - 文件存储

- **高可用性**
  - 连接池管理
  - 心跳检测
  - 自动重连

## 快速开始

### 安装依赖

```bash
go mod download
```

### 编译

```bash
go build -o mqtt-server cmd/server/main.go
```

### 运行服务器

```bash
./mqtt-server
```

服务器将在默认端口1883启动，WebSocket端口为8080。

### 指定配置文件

```bash
./mqtt-server -config config/config.yaml
```

### 查看版本

```bash
./mqtt-server -version
```

## 配置说明

### 服务器配置 (server)

```yaml
server:
  host: "0.0.0.0"              # 监听地址
  port: 1883                    # MQTT协议端口
  ws_host: "0.0.0.0"            # WebSocket监听地址
  ws_port: 8080                 # WebSocket端口
  tls:                          # TLS配置
    enabled: false              # 是否启用TLS
    cert_file: ""               # 证书文件路径
    key_file: ""                # 私钥文件路径
    ca_file: ""                 # CA证书文件路径
    verify_peer: false          # 是否验证客户端证书
  max_connections: 1000          # 最大连接数
  max_message_size: 268435456   # 最大消息大小(256MB)
  session_timeout: 3600         # 会话超时时间(秒)
  keep_alive: 60                # 心跳间隔(秒)
```

### 认证配置 (auth)

```yaml
auth:
  enabled: false               # 是否启用认证
  type: "file"                # 认证类型: file 或 memory
  users_file: "config/users.json"  # 用户文件路径
  jwt_secret: ""              # JWT密钥(暂未实现)
```

#### 用户文件格式 (users.json)

```json
[
  {
    "username": "admin",
    "password": "admin123"
  },
  {
    "username": "user1",
    "password": "password1"
  }
]
```

### ACL权限配置 (acl)

```yaml
acl:
  enabled: false                      # 是否启用ACL
  policy_file: "config/policies.json" # 策略文件路径
```

#### 策略文件格式 (policies.json)

```json
[
  {
    "client_id": "admin",
    "topic": "#",
    "action": "write",
    "access": true
  },
  {
    "client_id": "user1",
    "topic": "user1/#",
    "action": "read",
    "access": true
  }
]
```

#### ACL权限规则

- **client_id**: 客户端ID，支持通配符
  - `*`: 匹配所有客户端
  - `+`: 匹配任意客户端
  
- **topic**: 主题名称，支持MQTT通配符
  - `+`: 单级通配符
  - `#`: 多级通配符
  
- **action**: 操作类型
  - `read`: 订阅/读取
  - `write`: 发布/写入
  
- **access**: 权限
  - `true`: 允许
  - `false`: 拒绝

### 存储配置 (store)

```yaml
store:
  type: "memory"    # 存储类型: memory 或 file
  path: "./data"    # 文件存储路径
```

## API接口

### WebSocket连接

使用WebSocket连接到MQTT服务器：

```
ws://localhost:8080/mqtt
```

支持的子协议：
- `mqtt`
- `mqttv3.1`
- `mqttv3.1.1`

## 使用示例

### 命令行客户端 (mosquitto)

#### 订阅主题

```bash
mosquitto_sub -h localhost -t "test/topic" -v
```

#### 发布消息

```bash
mosquitto_pub -h localhost -t "test/topic" -m "Hello MQTT"
```

#### 带认证的连接

```bash
mosquitto_sub -h localhost -u admin -P admin123 -t "test/topic" -v
```

### Python客户端

```python
import paho.mqtt.client as mqtt

def on_connect(client, userdata, flags, rc):
    print(f"Connected with result code {rc}")
    client.subscribe("test/topic")

def on_message(client, userdata, msg):
    print(f"Topic: {msg.topic}, Message: {msg.payload.decode()}")

client = mqtt.Client()
client.on_connect = on_connect
client.on_message = on_message

client.connect("localhost", 1883, 60)
client.loop_forever()
```

### JavaScript客户端 (浏览器)

```javascript
const client = new Paho.MQTT.Client("localhost", 8080, "clientId");

client.onConnectionLost = (responseObject) => {
    console.log("Connection lost: " + responseObject.errorMessage);
};

client.onMessageArrived = (message) => {
    console.log("Message arrived: " + message.payloadString);
};

client.connect({
    onSuccess: () => {
        client.subscribe("test/topic");
        message = new Paho.MQTT.Message("Hello MQTT");
        message.destinationName = "test/topic";
        client.send(message);
    }
});
```

## TLS配置

### 生成自签名证书

```bash
openssl req -x509 -newkey rsa:4096 -keyout key.pem -out cert.pem -days 365 -nodes
```

### 配置TLS

```yaml
server:
  tls:
    enabled: true
    cert_file: "cert.pem"
    key_file: "key.pem"
```

### 使用TLS连接

```bash
mosquitto_sub -h localhost -p 8883 --cafile cert.pem -t "test/topic" -v
```

## 监控与统计

服务器会定期输出统计信息：

```
Connections: 10, Active: 8, Messages Sent: 1520, Messages Received: 1485
```

统计指标：
- **Connections**: 总连接数
- **Active Connections**: 当前活跃连接数
- **Messages Sent**: 发送消息数
- **Messages Received**: 接收消息数

## 架构说明

### 模块结构

```
mqtt-lite/
├── cmd/
│   └── server/          # 主程序入口
├── internal/
│   ├── mqtt/           # MQTT协议实现
│   ├── auth/           # 认证模块
│   ├── acl/            # 权限控制
│   ├── storage/        # 持久化存储
│   ├── ws/             # WebSocket支持
│   └── tls/            # TLS支持
├── config/             # 配置文件
├── docs/               # 文档
└── examples/           # 示例代码
```

### 核心组件

- **Server**: MQTT服务器主类，负责连接管理和消息路由
- **Client**: 客户端连接封装
- **Topic**: 主题管理，支持保留消息
- **Session**: 会话管理，支持持久会话

## 性能优化

### 连接数

调整最大连接数：

```yaml
server:
  max_connections: 10000
```

### 消息大小

调整最大消息大小：

```yaml
server:
  max_message_size: 536870912  # 512MB
```

### 会话超时

调整会话超时时间：

```yaml
server:
  session_timeout: 7200  # 2小时
```

## 故障排查

### 端口被占用

```
Error: failed to start listener: bind: address already in use
```

解决方案：更改端口号或停止占用端口的进程

### 认证失败

```
Client disconnected: client_id
```

检查用户名密码配置是否正确

### 权限拒绝

检查ACL策略配置，确保客户端有相应的读写权限

## 安全建议

1. **启用认证**: 生产环境必须启用认证
2. **使用TLS**: 传输数据使用TLS加密
3. **ACL限制**: 严格限制客户端权限
4. **定期更新**: 定期更新密码和证书
5. **日志监控**: 启用日志记录和监控

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request

## 联系方式

如有问题，请提交Issue
