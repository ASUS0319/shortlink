# syntax=docker/dockerfile:1
#
# 短链接服务镜像
#
#   docker build -t shortlink:dev .
#   docker run --rm -p 8080:8080 shortlink:dev
#
# 注意:目前可编译的入口是仓库根目录的 main.go。
#      cmd/server/main.go 还是空文件(缺 func main)。
#      等入口迁到 cmd/server 后,把下面的构建目标改成 ./cmd/server 即可。

# ---------- 构建阶段 ----------
FROM golang:1.27-alpine AS builder

ENV GOPROXY=https://goproxy.cn,direct

WORKDIR /src

# 先只拷 go.mod,利用 Docker 层缓存(依赖没变时不用重新下载)
COPY go.mod ./
RUN go mod download

COPY . .

# 静态编译:关掉 CGO,目标 linux
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server .

# ---------- 运行阶段 ----------
FROM alpine:3.20

# 装 CA 证书(将来访问 https 资源要用),并建一个非 root 用户
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 appuser

WORKDIR /app

COPY --from=builder /out/server /app/server

USER appuser

EXPOSE 8080

ENTRYPOINT ["/app/server"]
