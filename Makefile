.PHONY: build run clean test install-deps

# 默认目标
all: build

# 编译项目
build:
	go build -o bin/mqtt-server cmd/server/main.go

# 运行服务器
run:
	go run cmd/server/main.go

# 指定配置文件运行
run-config:
	go run cmd/server/main.go -config config/config.yaml

# 下载依赖
install-deps:
	go mod download
	go mod tidy

# 运行测试
test:
	go test -v ./...

# 代码格式化
fmt:
	go fmt ./...

# 代码检查
lint:
	golangci-lint run

# 清理构建文件
clean:
	rm -rf bin/

# 跨平台编译
build-all:
	GOOS=linux GOARCH=amd64 go build -o bin/mqtt-server-linux-amd64 cmd/server/main.go
	GOOS=linux GOARCH=arm64 go build -o bin/mqtt-server-linux-arm64 cmd/server/main.go
	GOOS=darwin GOARCH=amd64 go build -o bin/mqtt-server-darwin-amd64 cmd/server/main.go
	GOOS=darwin GOARCH=arm64 go build -o bin/mqtt-server-darwin-arm64 cmd/server/main.go
	GOOS=windows GOARCH=amd64 go build -o bin/mqtt-server-windows-amd64.exe cmd/server/main.go

# 构建Docker镜像
docker-build:
	docker build -t mqtt-lite:latest .

# 运行Docker容器
docker-run:
	docker run -d -p 1883:1883 -p 8080:8080 mqtt-lite:latest

# 停止Docker容器
docker-stop:
	docker stop $$(docker ps -q --filter ancestor=mqtt-lite:latest)

# 生成TLS证书
generate-certs:
	openssl req -x509 -newkey rsa:4096 -keyout config/key.pem -out config/cert.pem -days 365 -nodes

# 运行示例
run-example-publisher:
	go run examples/publisher/publisher.go

run-example-subscriber:
	go run examples/subscriber/subscriber.go

# 查看版本
version:
	./bin/mqtt-server -version
