#!/bin/bash

# MQTT Lite服务器测试脚本

echo "=== MQTT Lite 服务器测试脚本 ==="
echo ""

# 检查服务器是否运行
if pgrep -f "mqtt-server" > /dev/null; then
    echo "✓ MQTT服务器进程运行中"
else
    echo "✗ MQTT服务器未运行"
    exit 1
fi

# 检查端口监听
if lsof -i :1883 | grep LISTEN > /dev/null 2>&1; then
    echo "✓ MQTT协议端口 1883 监听中"
else
    echo "✗ MQTT协议端口 1883 未监听"
fi

if lsof -i :8080 | grep LISTEN > /dev/null 2>&1; then
    echo "✓ WebSocket端口 8080 监听中"
else
    echo "✗ WebSocket端口 8080 未监听"
fi

echo ""
echo "=== 连接测试 ==="

# 检查mosquitto客户端是否安装
if command -v mosquitto_pub &> /dev/null; then
    echo "✓ mosquitto客户端已安装"
    
    # 测试发布
    echo ""
    echo "测试发布消息..."
    mosquitto_pub -h localhost -p 1883 -t "test/hello" -m "Hello MQTT Lite!" -r &
    sleep 1
    
    # 测试订阅
    echo "测试订阅消息..."
    timeout 3 mosquitto_sub -h localhost -p 1883 -t "test/hello" -C 1 -v &
    sleep 1
    
    mosquitto_pub -h localhost -p 1883 -t "test/hello" -m "Test message"
    sleep 2
    
    echo "✓ 基本功能测试完成"
else
    echo "⚠ mosquitto客户端未安装，跳过连接测试"
    echo "  安装方法："
    echo "  macOS: brew install mosquitto"
    echo "  Ubuntu/Debian: sudo apt install mosquitto-clients"
fi

echo ""
echo "=== 服务器日志 (最后10行) ==="
tail -10 mqtt.log 2>/dev/null || echo "日志文件不存在"

echo ""
echo "=== 使用指南 ==="
echo ""
echo "1. Web客户端："
echo "   在浏览器中打开: examples/web/index.html"
echo ""
echo "2. 命令行测试："
echo "   订阅: mosquitto_sub -h localhost -t 'test/#' -v"
echo "   发布: mosquitto_pub -h localhost -t 'test/hello' -m 'Hello'"
echo ""
echo "3. 停止服务器："
echo "   kill $(pgrep -f mqtt-server)"
echo ""
echo "=== 测试完成 ==="
