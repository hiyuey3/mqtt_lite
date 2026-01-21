# MQTT Lite Server

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-green.svg)
![MQTT Version](https://img.shields.io/badge/MQTT-3.1.1-blue.svg)

一个轻量级、高性能的MQTT 3.1.1协议服务器，使用Go语言实现。

## 特性

-  **MQTT 3.1.1协议完整支持**
  - QoS 0, 1, 2
  - 持久会话
  - 遗嘱消息
  - 保留消息

-  **认证与授权**
  - 文件/内存认证
  - ACL权限控制
  - 通配符匹配

-  **多种连接方式**
  - TCP原生协议
  - WebSocket支持
  - TLS/SSL加密

-  **消息持久化**
  - 内存存储
  - 文件存储

- ⚡ **高性能**
  - 连接池管理
  - 心跳检测
  - 低内存占用

## 快速开始

### 前置要求

- Go 1.21或更高版本

### 安装

```bash
# 克隆仓库
git clone https://github.com/hiyuey3/mqtt-lite.git
cd mqtt-lite

# 下载依赖
go mod download

# 编译
make build

# 运行
./bin/mqtt-server
```

### 使用Docker

```bash
# 构建镜像
make docker-build

# 运行容器
make docker-run
```

### 快速测试

```bash
# 终端1: 启动服务器
./bin/mqtt-server

# 终端2: 订阅主题
mosquitto_sub -h localhost -t "test/#" -v

# 终端3: 发布消息
mosquitto_pub -h localhost -t "test/message" -m "Hello MQTT"
```

## 配置

### 基本配置

编辑 `config/config.yaml`:

```yaml
server:
  host: "0.0.0.0"
  port: 1883
  ws_port: 8080
  max_connections: 1000
  keep_alive: 60

auth:
  enabled: true
  type: "file"
  users_file: "config/users.json"

acl:
  enabled: true
  policy_file: "config/policies.json"

store:
  type: "memory"
```

### 启用认证

编辑 `config/users.json`:

```json
[
  {
    "username": "admin",
    "password": "admin123"
  }
]
```

### 启用ACL

编辑 `config/policies.json`:

```json
[
  {
    "client_id": "admin",
    "topic": "#",
    "action": "read",
    "access": true
  }
]
```

## 文档

- [用户手册](docs/README.md) - 详细的使用指南
- [API文档](docs/API.md) - API参考
- [部署指南](docs/DEPLOYMENT.md) - 部署

## 示例

### Go示例

```bash
# 发布者
go run examples/publisher/publisher.go

# 订阅者
go run examples/subscriber/subscriber.go
```

### Python示例

```bash
# 发布者
python3 examples/python/publisher.py

# 订阅者
python3 examples/python/subscriber.py
```

### Web客户端

在浏览器中打开 `examples/web/index.html`

### 命令行客户端

```bash
# 安装mosquitto客户端
sudo apt install mosquitto-clients  # Ubuntu/Debian
brew install mosquitto             # macOS

# 订阅
mosquitto_sub -h localhost -t "test/#" -v

# 发布
mosquitto_pub -h localhost -t "test/message" -m "Hello"

# 带认证
mosquitto_sub -h localhost -u admin -P admin123 -t "test/#" -v
```

## 性能

在标准服务器配置下测试：

- **并发连接**: 10,000+
- **消息吞吐量**: 100,000+ msg/s
- **内存占用**: < 50MB (1000连接)
- **CPU使用**: < 10% (中等负载)


## 开发

### 项目结构

```bash
mqtt-lite/
├── cmd/server/main.go      # 主程序
├── internal/
│   ├── mqtt/
│   │   └── server.go       # MQTT服务器核心
│   ├── auth/
│   │   └── auth.go         # 认证实现
│   ├── acl/
│   │   └── acl.go          # ACL实现
│   ├── storage/
│   │   └── storage.go      # 存储实现
│   ├── ws/
│   │   └── ws.go           # WebSocket实现
│   └── tls/
│       └── tls.go          # TLS实现
├── config/
│   ├── config.yaml         # 主配置文件
│   ├── users.json          # 用户配置
│   └── policies.json       # ACL策略
└── examples/
    ├── publisher/          # Go发布者示例
    ├── subscriber/         # Go订阅者示例
    ├── python/             # Python示例
    └── web/                # Web客户端
```


## 联系方式

- 项目主页: https://github.com/hiyuey3/mqtt-lite
- 问题反馈: https://github.com/hiyuey3/mqtt-lite/issues


## 致谢

感谢所有贡献者和以下项目：

- [Eclipse Paho](https://www.eclipse.org/paho/)
- [Gorilla WebSocket](https://github.com/gorilla/websocket)
- [Viper](https://github.com/spf13/viper)

## 路线图

- [ ] MQTT 5.0协议支持
- [ ] 集群模式
- [ ] Prometheus指标导出
- [ ] 管理API
- [ ] 桥接模式
- [ ] 插件系统
- [ ] 更多存储后端
