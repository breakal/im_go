# 使用官方 Go 镜像作为构建阶段的基础镜像
FROM golang:latest AS builder

# 设置工作目录
WORKDIR /app

# 将 go.mod 和 go.sum 文件复制到工作目录
COPY go.mod ./
COPY go.sum ./

# 下载所有依赖，这里使用了 Go 模块缓存，加速构建
# 使用中国大陆的 Go 代理
ENV GOPROXY=https://goproxy.cn
RUN go mod download

# 将整个项目源文件复制到工作目录
COPY . .

# 构建 Go 应用，并禁用 CGO，减小镜像体积
RUN CGO_ENABLED=0 GOOS=linux go build -o im_server .

# 使用一个轻量级的基础镜像来运行最终的应用
FROM alpine:latest

# 设置工作目录
WORKDIR /root/

# 从构建阶段复制编译好的二进制文件
COPY --from=builder /app/im_server .

# 暴露 8080 端口
EXPOSE 8080

# 容器启动时运行你的应用
CMD ["./im_server"]
