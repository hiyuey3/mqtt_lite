# 快速入门

## 5分钟快速开始

### 第一步: 启动服务器

```bash
# 编译项目
make build

# 运行服务器
./bin/mqtt-server
```

服务器将在以下端口启动：
- MQTT协议: `1883`
- WebSocket: `8080`

### 第二步: 订阅主题

打开新终端窗口：

```bash
# 使用mosquitto客户端订阅
mosquitto_sub -h localhost -t "test/#" -v
```

如果未安装mosquitto客户端：

**Ubuntu/Debian:**
```bash
sudo apt install mosquitto-clients
```

**macOS:**
```bash
brew install mosquitto
```

### 第三步: 发布消息

打开另一个终端窗口：

```bash
# 发布消息
mosquitto_pub -h localhost -t "test/hello" -m "Hello MQTT Lite!"
```

### 第四步: 查看结果

在订阅终端中会看到：
```
test/hello Hello MQTT Lite!
```

## 使用认证

### 启用认证

编辑 `config/config.yaml`:

```yaml
auth:
  enabled: true
  type: "file"
  users_file: "config/users.json"
```

### 测试认证

```bash
# 使用用户名密码连接
mosquitto_sub -h localhost -u admin -P admin123 -t "test/#" -v
```

## 使用Web客户端

### 启动服务器

```bash
./bin/mqtt-server
```

### 打开浏览器

在浏览器中打开 `examples/web/index.html`

### 连接并测试

1. 点击"连接"按钮
2. 订阅主题: `test/#`
3. 发布消息: 输入主题和消息内容
4. 点击"发布"按钮
5. 在消息记录中查看接收到的消息

## Python示例

### 安装依赖

```bash
pip install paho-mqtt
```

### 运行订阅者

```bash
python3 examples/python/subscriber.py
```

### 运行发布者

```bash
python3 examples/python/publisher.py
```

## Go示例

### 运行订阅者

```bash
go run examples/subscriber/subscriber.go
```

### 运行发布者

```bash
go run examples/publisher/publisher.go
```

## 配置说明

### 基本配置

`config/config.yaml`:

```yaml
server:
  host: "0.0.0.0"        # 监听地址
  port: 1883              # MQTT端口
  ws_port: 8080           # WebSocket端口
  max_connections: 1000   # 最大连接数
  keep_alive: 60          # 心跳间隔(秒)

auth:
  enabled: false          # 是否启用认证
  type: "file"           # 认证类型
  users_file: "config/users.json"

acl:
  enabled: false          # 是否启用ACL
  policy_file: "config/policies.json"

store:
  type: "memory"         # 存储类型: memory 或 file
```

### 用户配置

`config/users.json`:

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

### ACL策略

`config/policies.json`:

```json
[
  {
    "client_id": "admin",
    "topic": "#",
    "action": "read",
    "access": true
  },
  {
    "client_id": "admin",
    "topic": "#",
    "action": "write",
    "access": true
  }
]
```

## 常见问题

### Q: 如何更改端口？

A: 编辑 `config/config.yaml` 中的 `port` 和 `ws_port`

### Q: 如何启用TLS？

A: 生成证书并配置：
```bash
openssl req -x509 -newkey rsa:4096 -keyout config/key.pem -out config/cert.pem -days 365 -nodes
```

编辑配置：
```yaml
server:
  tls:
    enabled: true
    cert_file: "config/cert.pem"
    key_file: "config/key.pem"
```

### Q: 如何查看日志？

A: 服务器会在终端输出日志，包括连接、断开、订阅、发布等信息

### Q: 如何限制客户端权限？

A: 启用ACL并配置策略文件：
```yaml
acl:
  enabled: true
  policy_file: "config/policies.json"
```

### Q: 支持哪些QoS级别？

A: 支持MQTT 3.1.1的所有QoS级别：
- QoS 0: 最多一次
- QoS 1: 至少一次
- QoS 2: 只有一次

### Q: 如何使用WebSocket？

A: 连接到 `ws://localhost:8080/mqtt`，使用MQTT over WebSocket协议

### Q: 如何持久化消息？

A: 配置文件存储：
```yaml
store:
  type: "file"
  path: "./data"
```

## 下一步

- 阅读[用户手册](docs/README.md)了解更多功能
- 查看[API文档](docs/API.md)了解API接口
- 阅读[部署指南](docs/DEPLOYMENT.md)部署到生产环境

## 获取帮助

- 提交问题: [GitHub Issues](https://github.com/hiyuey3/mqtt-lite/issues)
- 查看文档: [docs/](docs/)
- 示例代码: [examples/](examples/)
