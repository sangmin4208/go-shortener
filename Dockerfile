# ---------------------------------------------------------
# 1단계: 빌드 환경 (Builder Stage)
# ---------------------------------------------------------
FROM golang:1.24-alpine AS builder

# SQLite(CGO) 빌드를 위해 필수적인 GCC 설치
RUN apk add --no-cache gcc musl-dev

WORKDIR /app

# 의존성 파일 먼저 복사 (캐싱 활용)
COPY go.mod go.sum ./
RUN go mod download

# 소스 코드 복사
COPY . .

# 실행 파일 빌드 (경로 주의: cmd/server/main.go)
# CGO_ENABLED=1: SQLite를 쓰려면 C 언어 연동 기능을 켜야 함
RUN CGO_ENABLED=1 go build -o shortener ./cmd/server/main.go

# ---------------------------------------------------------
# 2단계: 실행 환경 (Runner Stage)
# ---------------------------------------------------------
FROM alpine:latest

WORKDIR /app

# 빌드 단계에서 만든 실행 파일만 가져옴 (Copy Artifact)
COPY --from=builder /app/shortener .

# 포트 노출
EXPOSE 8080

# 실행
CMD ["./shortener"]