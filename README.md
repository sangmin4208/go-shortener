# 🚀 Go URL Shortener

**고성능 URL 단축 및 통계 서비스**입니다.
Go 언어의 **동시성(Concurrency)** 모델과 **표준 프로젝트 구조(Standard Project Layout)**를 적용하여 개발되었습니다.

TypeScript/Node.js 배경을 가진 개발자가 Go의 생태계와 아키텍처를 학습하며 구축한 프로젝트입니다.

---

## 🛠 Tech Stack

| Category      | Technology                                                                        | Description                          |
| ------------- | --------------------------------------------------------------------------------- | ------------------------------------ |
| **Language**  | ![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white)       | 백엔드 메인 언어                     |
| **Framework** | ![Gin](https://img.shields.io/badge/Gin-v1.9-00ADD8?logo=go&logoColor=white)      | 고성능 웹 프레임워크                 |
| **Database**  | ![SQLite](https://img.shields.io/badge/SQLite-003B57?logo=sqlite&logoColor=white) | 경량 파일 데이터베이스               |
| **ORM**       | **GORM**                                                                          | 데이터 모델링 및 쿼리 처리           |
| **DevOps**    | ![Docker](https://img.shields.io/badge/Docker-2496ED?logo=docker&logoColor=white) | Multi-stage Build 기반 컨테이너 배포 |

---

## ✨ Key Features

1.  **URL 단축 (Shortening):** 긴 URL을 8자리 고유 ID(Base62)로 변환합니다.
2.  **리다이렉트 (Redirect):** 단축된 ID로 접속 시 원본 URL로 302 리다이렉트합니다.
3.  **실시간 통계 (Analytics):**
    - **Goroutine**을 활용한 **Non-blocking** 조회수 카운팅.
    - 사용자 응답 지연 없이 백그라운드에서 조회수(Hits)를 집계합니다.
4.  **표준 아키텍처 (Clean Architecture):**
    - `cmd`, `internal`, `pkg` 구조를 준수하여 유지보수성을 높였습니다.
5.  **최적화된 배포:**
    - Docker **Multi-stage Build**를 적용하여 이미지 크기를 최소화했습니다 (~20MB).

---

## 📂 Project Structure

Go 커뮤니티의 표준 레이아웃인 [golang-standards/project-layout](https://github.com/golang-standards/project-layout)을 따릅니다.

```bash
go-shortener/
├── cmd/
│   └── server/
│       └── main.go        # 애플리케이션 엔트리 포인트
├── internal/              # 비공개 애플리케이션 로직
│   ├── handlers/          # HTTP API 핸들러 (Controller)
│   ├── models/            # 데이터베이스 모델 (Model)
│   └── storage/           # DB 연결 및 설정 (Repository)
├── pkg/                   # 외부에서 사용 가능한 유틸리티
│   └── keygen/            # 랜덤 ID 생성 로직
├── Dockerfile             # 멀티 스테이지 빌드 설정
├── go.mod                 # 의존성 관리
└── urls.db                # SQLite 데이터 파일 (자동 생성)
```

---

## 🚀 Getting Started

### 1. Run Locally (Go)

```bash
# 의존성 설치
go mod tidy

# 서버 실행
go run cmd/server/main.go

```

### 2. Run with Docker (Recommended)

```bash
# 이미지 빌드
docker build -t go-shortener .

# 컨테이너 실행 (DB 파일 마운트)
docker run -p 8080:8080 -v "$(pwd)/urls.db:/app/urls.db" go-shortener

```

---

## 📡 API Usage

### 1. URL 단축 (POST)

```bash
curl -X POST http://localhost:8080/shorten \
     -H "Content-Type: application/json" \
     -d '{"url": "[https://www.google.com](https://www.google.com)"}'

```

**Response:**

```json
{
  "short_url": "http://localhost:8080/AbCd1234"
}
```

### 2. 통계 조회 (GET)

```bash
curl http://localhost:8080/stats/AbCd1234

```

**Response:**

```json
{
  "short_id": "AbCd1234",
  "hits": 42,
  "created_at": "2026-01-12T10:00:00Z"
}
```

### 3. 리다이렉트 (GET)

브라우저에서 `http://localhost:8080/AbCd1234`로 접속하거나:

```bash
# -v 옵션으로 리다이렉트 헤더 확인
curl -v http://localhost:8080/AbCd1234

```

---

## 📝 License

This project is licensed under the MIT License.
