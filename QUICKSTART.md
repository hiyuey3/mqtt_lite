# MQTT Lite - 快速使用指南

## 服务器状态

✅ **MQTT服务器已启动并运行中**

- **MQTT协议**: `localhost:1883`
- **WebSocket**: `localhost:8080`
- **认证**: 未启用
- **ACL**: 未启用
- **进程ID**: 65542

---

## 🚀 快速开始

### 方法1: 使用Web客户端（推荐）

1. **打开Web界面**
   ```bash
   # 在浏览器中打开
   open examples/web/index.html
   # 或者直接双击文件
   ```

2. **连接服务器**
   - 点击右上角"连接"按钮
   - 等待状态变为"已连接"（绿色指示器）

3. **订阅主题**
   - 在"订阅主题"区域输入：`test/#`
   - 点击"订阅"按钮
   - 主题会出现在下方列表中

4. **发布消息**
   - 在"发布消息"区域输入主题：`test/hello`
   - 输入消息内容：`Hello MQTT!`
   - 点击"发布消息"按钮
   - 在"消息记录"中看到消息

5. **查看统计**
   - 实时显示发送/接收消息数
   - 订阅主题数量
   - 连接时长

---

### 方法2: 使用命令行客户端

#### 安装mosquitto客户端

**macOS:**
```bash
brew install mosquitto
```

**Ubuntu/Debian:**
```bash
sudo apt install mosquitto-clients
```

#### 订阅消息

```bash
# 终端1: 订阅主题
mosquitto_sub -h localhost -t "test/#" -v
```

#### 发布消息

```bash
# 终端2: 发布消息
mosquitto_pub -h localhost -t "test/hello" -m "Hello MQTT Lite!"

# 发布JSON消息
mosquitto_pub -h localhost -t "test/data" -m '{"value": 123, "timestamp": "'$(date +%s)'"}'

# 发布保留消息
mosquitto_pub -h localhost -t "test/retained" -m "This is retained" -r
```

---

### 方法3: 使用Python客户端

#### 安装依赖
```bash
pip install paho-mqtt
```

#### 运行订阅者
```bash
python3 examples/python/subscriber.py
```

#### 运行发布者
```bash
python3 examples/python/publisher.py
```

---

### 方法4: 使用Go客户端

#### 运行订阅者
```bash
go run examples/subscriber/subscriber.go
```

#### 运行发布者
```bash
go run examples/publisher/publisher.go
```

---

## 📊 Web客户端功能

### 连接配置
- **主机地址**: `localhost`
- **端口**: `8080` (WebSocket)
- **客户端ID**: 自动生成或自定义
- **WebSocket路径**: `/mqtt`
- **用户名/密码**: 可选（当前未启用）

### 消息发布
- 支持纯文本和JSON格式
- QoS 0/1/2选择
- 保留消息选项
- 实时消息格式化显示

### 主题订阅
- 支持MQTT通配符（`+`, `#`）
- QoS级别选择
- 可视化订阅列表
- 一键取消订阅

### 实时统计
- 发送消息计数
- 接收消息计数
- 活跃订阅数
- 连接时长

---

## 🔧 配置文件

### 主配置 (config/config.yaml)

```yaml
server:
  host: "0.0.0.0"      # 监听地址
  port: 1883            # MQTT端口
  ws_host: "0.0.0.0"    # WebSocket监听地址
  ws_port: 8080         # WebSocket端口
  max_connections: 1000  # 最大连接数
  keep_alive: 60         # 心跳间隔(秒)

auth:
  enabled: false         # 是否启用认证

acl:
  enabled: false         # 是否启用权限控制

store:
  type: "memory"        # 存储类型
```

### 修改配置后重启

```bash
# 停止服务器
kill 65542

# 重新启动
nohup ./bin/mqtt-server -config config/config.yaml > mqtt.log 2>&1 &
```

---

## 📝 示例场景

### 场景1: 智能家居模拟

```bash
# 订阅所有传感器数据
mosquitto_sub -h localhost -t "home/sensors/#" -v

# 发布温度数据
mosquitto_pub -h localhost -t "home/sensors/temperature" -m '{"room": "living", "value": 24.5}'

# 发布湿度数据
mosquitto_pub -h localhost -t "home/sensors/humidity" -m '{"room": "bedroom", "value": 65}'
```

### 场景2: 车队管理

```bash
# 订阅所有车辆位置
mosquitto_sub -h localhost -t "fleet/vehicles/+/location" -v

# 发布车辆位置
mosquitto_pub -h localhost -t "fleet/vehicles/V001/location" -m '{"lat": 40.7128, "lng": -74.0060, "speed": 45}'
```

### 场景3: 实时通知系统

```bash
# 订阅所有通知
mosquitto_sub -h localhost -t "notifications/#" -v

# 发布不同级别通知
mosquitto_pub -h localhost -t "notifications/info" -m '{"msg": "系统更新完成"}'
mosquitto_pub -h localhost -t "notifications/warning" -m '{"msg": "CPU使用率过高"}'
mosquitto_pub -h localhost -t "notifications/error" -m '{"msg": "连接丢失"}'
```

---

## 🛠️ 故障排查

### 连接失败

**问题**: 无法连接到服务器

**解决方案**:
```bash
# 检查服务器是否运行
ps aux | grep mqtt-server

# 检查端口是否监听
lsof -i :1883
lsof -i :8080

# 查看服务器日志
tail -50 mqtt.log
```

### 消息未接收

**问题**: 发布消息后订阅端未收到

**解决方案**:
1. 确认主题匹配（区分大小写）
2. 检查QoS级别
3. 使用通配符测试：`test/#`

### WebSocket连接失败

**问题**: Web客户端无法连接

**解决方案**:
1. 确认端口是8080（不是8080）
2. 检查防火墙设置
3. 查看浏览器控制台错误

---

## 📚 更多文档

- [用户手册](docs/README.md) - 详细功能说明
- [API文档](docs/API.md) - 协议参考
- [部署指南](docs/DEPLOYMENT.md) - 生产部署
- [快速入门](docs/QUICKSTART.md) - 5分钟入门

---

## ⚙️ 管理命令

```bash
# 停止服务器
kill 65542

# 查看进程
ps aux | grep mqtt-server

# 查看日志
tail -f mqtt.log

# 测试服务器
./test-server.sh

# 重新编译
go build -o bin/mqtt-server cmd/server/main.go
```

---

## 🎉 开始使用

现在您已经准备好使用MQTT Lite了！

**推荐方式**: 在浏览器中打开 `examples/web/index.html`

享受轻量、快速、专业的MQTT体验！
