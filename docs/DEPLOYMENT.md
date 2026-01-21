# 部署指南

## 系统要求

- Go 1.21或更高版本
- Linux/macOS/Windows
- 最少512MB内存
- 1GB可用磁盘空间

## 编译部署

### 从源码编译

```bash
# 克隆仓库
git clone https://github.com/hiyuey3/mqtt-lite.git
cd mqtt-lite

# 下载依赖
go mod download

# 编译
go build -o mqtt-server cmd/server/main.go

# 运行
./mqtt-server
```

### 跨平台编译

```bash
# Linux AMD64
GOOS=linux GOARCH=amd64 go build -o mqtt-server-linux-amd64 cmd/server/main.go

# Linux ARM64
GOOS=linux GOARCH=arm64 go build -o mqtt-server-linux-arm64 cmd/server/main.go

# Windows
GOOS=windows GOARCH=amd64 go build -o mqtt-server.exe cmd/server/main.go

# macOS
GOOS=darwin GOARCH=amd64 go build -o mqtt-server-darwin-amd64 cmd/server/main.go
```

## Docker部署

### Dockerfile

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o mqtt-server cmd/server/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/mqtt-server .
COPY config/ ./config/
EXPOSE 1883 8080

CMD ["./mqtt-server"]
```

### 构建镜像

```bash
docker build -t mqtt-lite:latest .
```

### 运行容器

```bash
docker run -d \
  -p 1883:1883 \
  -p 8080:8080 \
  -v $(pwd)/config:/app/config \
  mqtt-lite:latest
```

### Docker Compose

```yaml
version: '3.8'

services:
  mqtt-server:
    build: .
    ports:
      - "1883:1883"
      - "8080:8080"
    volumes:
      - ./config:/app/config
      - ./data:/app/data
    restart: unless-stopped
```

## Systemd服务

### 创建服务文件

```bash
sudo nano /etc/systemd/system/mqtt-lite.service
```

```ini
[Unit]
Description=MQTT Lite Server
After=network.target

[Service]
Type=simple
User=mqtt
WorkingDirectory=/opt/mqtt-lite
ExecStart=/opt/mqtt-lite/mqtt-server -config /opt/mqtt-lite/config/config.yaml
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

### 启动服务

```bash
# 创建用户
sudo useradd -r -s /bin/false mqtt

# 创建目录
sudo mkdir -p /opt/mqtt-lite
sudo chown -R mqtt:mqtt /opt/mqtt-lite

# 复制文件
sudo cp mqtt-server /opt/mqtt-lite/
sudo cp -r config /opt/mqtt-lite/
sudo chown -R mqtt:mqtt /opt/mqtt-lite

# 重载systemd
sudo systemctl daemon-reload

# 启动服务
sudo systemctl start mqtt-lite

# 开机自启
sudo systemctl enable mqtt-lite

# 查看状态
sudo systemctl status mqtt-lite
```

## Nginx反向代理

### MQTT over WebSocket

```nginx
server {
    listen 443 ssl;
    server_name mqtt.example.com;

    ssl_certificate /etc/ssl/certs/cert.pem;
    ssl_certificate_key /etc/ssl/private/key.pem;

    location /mqtt {
        proxy_pass http://localhost:8080/mqtt;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_read_timeout 86400;
    }
}
```

## 负载均衡

### HAProxy配置

```
frontend mqtt-frontend
    bind *:1883
    mode tcp
    default_backend mqtt-backend

backend mqtt-backend
    mode tcp
    balance roundrobin
    server mqtt1 192.168.1.10:1883 check
    server mqtt2 192.168.1.11:1883 check
    server mqtt3 192.168.1.12:1883 check
```

### Nginx负载均衡

```nginx
stream {
    upstream mqtt_backend {
        server 192.168.1.10:1883;
        server 192.168.1.11:1883;
        server 192.168.1.12:1883;
    }

    server {
        listen 1883;
        proxy_pass mqtt_backend;
        proxy_timeout 3s;
        proxy_connect_timeout 3s;
    }
}
```

## 监控配置

### Prometheus指标

创建`metrics.go`文件：

```go
package main

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
    "net/http"
)

var (
    connections = prometheus.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "mqtt_connections",
            Help: "Number of MQTT connections",
        },
        []string{"status"},
    )
    
    messagesSent = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "mqtt_messages_sent_total",
            Help: "Total number of messages sent",
        },
        []string{"topic"},
    )
    
    messagesReceived = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "mqtt_messages_received_total",
            Help: "Total number of messages received",
        },
        []string{"topic"},
    )
)

func init() {
    prometheus.MustRegister(connections)
    prometheus.MustRegister(messagesSent)
    prometheus.MustRegister(messagesReceived)
    
    http.Handle("/metrics", promhttp.Handler())
    go http.ListenAndServe(":9090", nil)
}
```

### Grafana仪表板

导入以下JSON到Grafana：

```json
{
  "dashboard": {
    "title": "MQTT Lite Server",
    "panels": [
      {
        "title": "Active Connections",
        "targets": [{
          "expr": "mqtt_connections{status=\"active\"}"
        }]
      },
      {
        "title": "Messages Sent",
        "targets": [{
          "expr": "rate(mqtt_messages_sent_total[5m])"
        }]
      },
      {
        "title": "Messages Received",
        "targets": [{
          "expr": "rate(mqtt_messages_received_total[5m])"
        }]
      }
    ]
  }
}
```

## 日志管理

### 日志配置

创建`logging.conf`:

```
{
  "level": "info",
  "output": "file",
  "file": {
    "path": "/var/log/mqtt-lite/mqtt.log",
    "max_size": 100,
    "max_age": 30,
    "max_backups": 3,
    "compress": true
  }
}
```

### Logrotate配置

```
/var/log/mqtt-lite/*.log {
    daily
    rotate 30
    compress
    delaycompress
    missingok
    notifempty
    create 0640 mqtt mqtt
    sharedscripts
    postrotate
        systemctl reload mqtt-lite
    endscript
}
```

## 性能调优

### 系统参数

编辑`/etc/sysctl.conf`:

```
# 增加文件描述符限制
fs.file-max = 1000000

# 优化网络参数
net.core.somaxconn = 65535
net.ipv4.tcp_max_syn_backlog = 65535
net.core.netdev_max_backlog = 5000
net.ipv4.tcp_tw_reuse = 1
net.ipv4.tcp_fin_timeout = 30
```

应用配置：

```bash
sudo sysctl -p
```

### 进程限制

编辑`/etc/security/limits.conf`:

```
mqtt soft nofile 65535
mqtt hard nofile 65535
mqtt soft nproc 65535
mqtt hard nproc 65535
```

## 安全加固

### 防火墙配置

```bash
# UFW
sudo ufw allow 1883/tcp
sudo ufw allow 8080/tcp
sudo ufw enable

# iptables
sudo iptables -A INPUT -p tcp --dport 1883 -j ACCEPT
sudo iptables -A INPUT -p tcp --dport 8080 -j ACCEPT
sudo iptables -A INPUT -j DROP
```

### SELinux配置

```bash
# 创建SELinux策略
sudo semanage port -a -t mqtt_port_t -p tcp 1883
sudo semanage port -a -t mqtt_port_t -p tcp 8080
```

## 备份策略

### 配置备份

```bash
#!/bin/bash
# backup.sh

DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="/backup/mqtt-lite"
CONFIG_DIR="/opt/mqtt-lite/config"

mkdir -p $BACKUP_DIR
tar -czf $BACKUP_DIR/config_$DATE.tar.gz $CONFIG_DIR

# 删除7天前的备份
find $BACKUP_DIR -name "config_*.tar.gz" -mtime +7 -delete
```

### 定时任务

```bash
# 添加到crontab
0 2 * * * /opt/mqtt-lite/scripts/backup.sh
```

## 故障恢复

### 数据恢复

```bash
# 从备份恢复配置
tar -xzf /backup/mqtt-lite/config_20240120_020000.tar.gz -C /opt/mqtt-lite

# 重启服务
sudo systemctl restart mqtt-lite
```

### 紧急恢复模式

```bash
# 禁用认证和ACL快速启动
./mqtt-server -config config/emergency.yaml
```

## 故障排查

### 常见问题

1. **连接被拒绝**
   - 检查端口是否被占用
   - 检查防火墙规则
   - 查看服务日志

2. **认证失败**
   - 验证用户名密码
   - 检查认证配置

3. **性能问题**
   - 增加连接数限制
   - 优化存储配置
   - 检查系统资源

### 日志分析

```bash
# 查看实时日志
sudo journalctl -u mqtt-lite -f

# 查看错误日志
sudo journalctl -u mqtt-lite -p err

# 搜索特定事件
sudo journalctl -u mqtt-lite | grep "Client connected"
```

## 升级指南

### 滚动升级

```bash
# 1. 备份当前版本
cp /opt/mqtt-lite/mqtt-server /opt/mqtt-lite/mqtt-server.bak

# 2. 停止服务
sudo systemctl stop mqtt-lite

# 3. 替换二进制文件
cp mqtt-server /opt/mqtt-lite/

# 4. 启动服务
sudo systemctl start mqtt-lite

# 5. 验证
sudo systemctl status mqtt-lite
```

### 回滚

```bash
sudo systemctl stop mqtt-lite
cp /opt/mqtt-lite/mqtt-server.bak /opt/mqtt-lite/mqtt-server
sudo systemctl start mqtt-lite
```
