# 项目文件清单

## 项目结构

```
mqtt-lite/
├── cmd/server/main.go              # 主程序入口
├── internal/
│   ├── mqtt/server.go             # MQTT协议核心实现
│   ├── auth/auth.go               # 认证模块(文件/内存/无认证)
│   ├── acl/acl.go                 # ACL权限控制(文件/内存/无权限)
│   ├── storage/storage.go         # 消息存储(内存/文件)
│   ├── ws/ws.go                   # WebSocket支持
│   └── tls/tls.go                 # TLS支持
├── config/
│   ├── config.go                  # 配置加载和管理
│   ├── config.yaml                # 主配置文件
│   ├── users.json                 # 用户认证配置
│   └── policies.json              # ACL策略配置
├── docs/
│   ├── README.md                  # 用户手册
│   ├── API.md                     # API文档
│   ├── DEPLOYMENT.md              # 部署指南
│   └── QUICKSTART.md              # 快速入门
├── examples/
│   ├── publisher/publisher.go      # Go发布者示例
│   ├── subscriber/subscriber.go   # Go订阅者示例
│   ├── python/
│   │   ├── publisher.py           # Python发布者
│   │   └── subscriber.py          # Python订阅者
│   └── web/
│       └── index.html             # Web客户端
├── Makefile                       # 构建脚本
├── go.mod                         # Go模块定义
├── go.sum                         # 依赖锁定
├── README.md                      # 项目主文档
├── LICENSE                        # MIT许可证
├── .gitignore                     # Git忽略文件
└── .dockerignore                  # Docker忽略文件
```

## 核心功能文件

### 1. 服务器核心 (internal/mqtt/server.go)

- MQTT 3.1.1协议实现
- 连接管理
- 消息路由
- 订阅管理
- QoS支持(0,1,2)
- 心跳检测
- 统计信息

### 2. 认证模块 (internal/auth/auth.go)

- FileAuthenticator: 文件认证
- MemoryAuthenticator: 内存认证
- NoAuthenticator: 无认证

### 3. ACL模块 (internal/acl/acl.go)

- FileAuthorizer: 文件权限
- MemoryAuthorizer: 内存权限
- NoAuthorizer: 无权限限制
- 通配符支持: +, #

### 4. 存储模块 (internal/storage/storage.go)

- MemoryStorage: 内存存储
- FileStorage: 文件存储
- 消息持久化

### 5. WebSocket支持 (internal/ws/ws.go)

- WebSocket协议支持
- MQTT over WebSocket
- 连接管理
- 消息广播

### 6. TLS支持 (internal/tls/tls.go)

- TLS配置
- 证书加载
- 客户端验证

## 配置文件

### config/config.yaml

主配置文件，包含：
- 服务器配置(地址、端口、TLS)
- 认证配置
- ACL配置
- 存储配置

### config/users.json

用户认证配置，格式：
```json
[
  {
    "username": "admin",
    "password": "admin123"
  }
]
```

### config/policies.json

ACL策略配置，格式：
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

## 文档文件

### README.md

项目主文档，包含：
- 项目介绍
- 特性列表
- 快速开始
- 配置说明
- 性能指标
- 架构说明

### docs/README.md

用户手册，包含：
- 功能特性详解
- 配置说明
- API接口
- 使用示例
- 性能优化
- 故障排查

### docs/API.md

API文档，包含：
- 连接协议
- WebSocket API
- 配置API
- 认证API
- ACL API
- 存储API

### docs/DEPLOYMENT.md

部署指南，包含：
- 系统要求
- 编译部署
- Docker部署
- Systemd服务
- 负载均衡
- 监控配置
- 日志管理
- 安全加固

### docs/QUICKSTART.md

快速入门，包含：
- 5分钟快速开始
- 认证配置
- Web客户端使用
- Python示例
- Go示例
- 常见问题

## 示例代码

### Go示例

- examples/publisher/publisher.go: 发布者示例
- examples/subscriber/subscriber.go: 订阅者示例

### Python示例

- examples/python/publisher.py: Python发布者
- examples/python/subscriber.py: Python订阅者

### Web客户端

- examples/web/index.html: 完整的Web MQTT客户端

## 构建文件

### Makefile

提供以下命令：
- make build: 编译项目
- make run: 运行服务器
- make install-deps: 安装依赖
- make test: 运行测试
- make fmt: 代码格式化
- make clean: 清理构建文件
- make build-all: 跨平台编译
- make docker-build: 构建Docker镜像
- make generate-certs: 生成TLS证书

## 依赖包

主要依赖：
- github.com/spf13/viper: 配置管理
- github.com/gorilla/websocket: WebSocket支持
- gopkg.in/yaml.v3: YAML解析
- github.com/eclipse/paho.mqtt.golang: MQTT客户端(示例用)

## 特性总结

✅ 已实现功能:

1. **MQTT 3.1.1协议**
   - CONNECT/DISCONNECT
   - PUBLISH(PUBACK)
   - SUBSCRIBE(SUBACK)
   - UNSUBSCRIBE(UNSUBACK)
   - PINGREQ/PINGRESP

2. **QoS支持**
   - QoS 0: 最多一次
   - QoS 1: 至少一次
   - QoS 2: 只有一次

3. **认证系统**
   - 文件认证
   - 内存认证
   - 无认证模式

4. **ACL权限控制**
   - 文件权限
   - 内存权限
   - 通配符支持(+, #)

5. **连接方式**
   - TCP原生协议(1883)
   - WebSocket(8080)
   - TLS/SSL加密

6. **消息存储**
   - 内存存储
   - 文件存储

7. **监控统计**
   - 连接数统计
   - 消息统计
   - 活跃连接统计

8. **完整文档**
   - 用户手册
   - API文档
   - 部署指南
   - 快速入门

9. **示例代码**
   - Go客户端示例
   - Python客户端示例
   - Web客户端

10. **部署支持**
    - Systemd服务
    - Docker容器
    - 跨平台编译

## 下一步建议

可以扩展的功能：

- MQTT 5.0协议支持
- 集群模式
- Prometheus指标导出
- REST管理API
- 桥接模式
- 插件系统
- 更多的存储后端(Redis, MySQL等)
- 日志持久化
- 消息保留策略
- 主题重写
- 离线消息
- 共享订阅
- 延迟发布

## 使用说明

### 快速启动

```bash
# 编译
make build

# 运行
./bin/mqtt-server
```

### 使用配置文件

```bash
./bin/mqtt-server -config config/config.yaml
```

### 查看版本

```bash
./bin/mqtt-server -version
```

### 测试连接

```bash
# 订阅
mosquitto_sub -h localhost -t "test/#" -v

# 发布
mosquitto_pub -h localhost -t "test/hello" -m "Hello MQTT"
```

## 技术栈

- 语言: Go 1.21+
- 协议: MQTT 3.1.1, WebSocket
- 存储: 内存, 文件
- 配置: YAML
- 部署: Docker, Systemd

## 许可证

MIT License
