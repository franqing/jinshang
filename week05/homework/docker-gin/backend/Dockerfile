FROM golang:1.21-alpine AS builder

# 默认使用国内可达的模块代理，避免构建阶段访问 proxy.golang.org 失败（可用 build-arg 覆盖）
ARG GOPROXY=https://goproxy.cn,direct
ARG GOSUMDB=sum.golang.google.cn
ENV GOPROXY=${GOPROXY} GOSUMDB=${GOSUMDB}

WORKDIR /src
RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /out/server ./server

ENV PORT=8080
EXPOSE 8080

CMD ["./server"]
