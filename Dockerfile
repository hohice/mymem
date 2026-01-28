# 使用官方 Go 镜像作为构建环境
FROM golang:1.24-alpine AS builder

# 安装 git (某些包可能需要)
RUN apk add --no-cache git

# 设置工作目录
WORKDIR /app

# 复制 go.mod 和 go.sum 文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod tidy

# 复制源代码
COPY . .

# 构建二进制文件
RUN CGO_ENABLED=0 GOOS=linux go build -o memself ./cmd/pms/main.go

# 使用轻量级基础镜像创建最终镜像
FROM alpine:latest

# 安装 ca-certificates，这对于 HTTPS 请求很重要
RUN apk --no-cache add ca-certificates

# 创建非 root 用户
RUN adduser -D -s /bin/sh memself

# 设置工作目录
WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/memself .

# 更改所有权给非 root 用户
RUN chown memself:memself /app/memself

# 切换到非 root 用户
USER memself

# 暴露应用可能使用的端口（如果有Web界面的话）
EXPOSE 8080

# 运行二进制文件
CMD ["./memself"]