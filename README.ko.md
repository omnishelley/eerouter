<h1 align="center">eeRouter</h1>

<p align="center">
  <strong>손쉬운 엔터프라이즈 AI 라우터</strong><br />
  OpenAI 호환 API와 Anthropic API를 지원하는 자체 호스팅 오픈 소스 AI 게이트웨이 겸 관리 콘솔.
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green.svg" alt="MIT License" /></a>
  <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white" alt="Go 1.22+" />
  <img src="https://img.shields.io/badge/Vue-3-42b883?logo=vue.js&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/MySQL-8-4479A1?logo=mysql&logoColor=white" alt="MySQL 8" />
  <img src="https://img.shields.io/badge/Redis-4+-DC382D?logo=redis&logoColor=white" alt="Redis 4+" />
</p>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="README.zh-CN.md">简体中文</a> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.ru.md">Русский</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.ar.md">العربية</a> ·
  <a href="README.ja.md">日本語</a> ·
  <strong>한국어</strong>
</p>

<p align="center">
  <a href="#eerouter란-무엇인가">eeRouter란 무엇인가</a> ·
  <a href="#주요-기능">주요 기능</a> ·
  <a href="#사용-사례">사용 사례</a> ·
  <a href="#빠른-시작">빠른 시작</a> ·
  <a href="#설정">설정</a> ·
  <a href="#api-참조">API 참조</a> ·
  <a href="#기여하기">기여하기</a>
</p>

---

## eeRouter란 무엇인가

**eeRouter**는 OpenRouter와 LiteLLM에서 영감을 받았지만 **Go 1.22 백엔드**와 **Vue 3 (TypeScript) 프론트엔드**로 처음부터 구축한 자체 호스팅 AI 라우팅 게이트웨이 겸 관리 콘솔입니다.

**가상 계정 + 가상 모델**을 **실제 계정 + 실제 모델**과 분리합니다:

- 클라이언트는 eeRouter가 발급한 **가상 API 키**(`ee-...`), 하나의 **BaseURL**, **가상 모델 ID**만 보유합니다.
- eeRouter는 라우팅 전략 또는 사용자 정의 규칙에 따라 각 요청을 실제 모델로 라우팅하고, 업스트림이 실패하면 자동으로 페일오버하며, 사용량, 요청 내용, 응답을 기록합니다.
- 실제 업스트림 API 키는 서버를 벗어나지 않으며 관리 API에서 반환되지 않습니다.

```
클라이언트  →  {BaseURL}/v1/chat/completions  |  {BaseURL}/v1/messages
              │
              ▼
        eeRouter 게이트웨이
        ├── 가상 계정 / 가상 모델 조회
        ├── 규칙 엔진 + 라우팅 전략 (우선순위 / 가중치 / 라운드 로빈 / 최소 지연 시간)
        ├── 페일오버 + 쿨다운
        ├── 프로토콜 변환 헤더, 사용량 추출, SSE 패스스루
        └── 사용량 기록 + 요청/응답 캡처 (standard: Redis → MySQL; lite: 로컬 SQLite, 캐시 기록 없음)
              │
              ▼
        실제 계정 (OpenAI BaseURL / Anthropic BaseURL)
```

**기술 스택**

| 계층 | 기술 |
| --- | --- |
| 백엔드 | Go 1.22, 표준 라이브러리 `net/http`(웹 프레임워크 없음); standard 모드(MySQL + Redis)와 lite 모드(SQLite, Redis 없음) 지원 |
| 프론트엔드 | Vue 3, TypeScript, Vite(자체 디자인 시스템, 무거운 UI 라이브러리 없음) |
| 스토리지 | standard: 비즈니스 데이터, 사용량, 영속 캐시용 MySQL 8; 세션, 라우팅 런타임 상태, 대기 중인 캐시 큐용 Redis 4+. lite: 비즈니스 데이터와 사용량용 로컬 SQLite 파일(세션과 라우팅 런타임 상태는 프로세스 메모리에 있음); 캐시 기록 없음 |
| 배포 | 단일 바이너리로 API와 SPA를 모두 제공하거나 Docker Compose 사용 |

---

## 왜 eeRouter인가

여러 공급자와 팀에 걸쳐 LLM 호출을 관리하는 일은 금방 복잡해집니다. API 형식은 서로 다르고, 키는 여러 서비스에 흩어져 있으며, 페일오버도 없고, 무엇이 전송되고 얼마가 사용되었는지에 대한 가시성도 없습니다.

eeRouter는 하나의 가벼운 자체 호스팅 서비스로 이 문제를 해결합니다:

- **하나의 게이트웨이, 두 가지 프로토콜** — 클라이언트로부터 OpenAI Chat Completions와 Anthropic Messages를 모두 받아 각 요청을 원래 형식 그대로 적절한 업스트림에 전달합니다.
- **접근 가상화** — 실제 업스트림 키를 공유하지 않고 팀 또는 애플리케이션별로 독립적인 가상 계정과 키를 발급합니다.
- **스마트 라우팅** — 우선순위, 가중치, 라운드 로빈, 지연 시간 또는 안전한 사용자 정의 규칙 표현식으로 라우팅합니다.
- **자동 페일오버** — 업스트림이 오류를 반환하거나 속도 제한에 걸리면 다음 후보로 이동하고 실패한 매핑을 쿨다운합니다.
- **전면적 관측성** — 요청별 사용량 기록, 대시보드, 4차원 사용량 통계; standard 모드에서는 감사와 디버깅을 위한 선택적 요청/응답 캡처도 지원합니다.
- **다국어 콘솔 및 API** — English(기본), 中文, Français, Русский, Español, العربية, 日本語, 한국어. UI 언어는 로그인 페이지와 콘솔 내부에서 전환할 수 있으며, 백엔드 API 메시지는 동일한 `Accept-Language` 설정을 따르며 기본값은 English이고 English로 폴백합니다.
- **가벼운 설치** — Go 표준 라이브러리 백엔드, 단일 정적 바이너리, 이미 운영 중일 가능성이 높은 MySQL + Redis; 또는 외부 서비스 없이 로컬 SQLite 파일 하나만 사용하는 lite 모드.

---

## 주요 기능

### 엔티티

| 엔티티 | 설명 | 주요 필드 |
| --- | --- | --- |
| 가상 계정 | 팀 또는 애플리케이션이 소유한 클라이언트용 진입점 | 이름, API 키(`ee-` + 영숫자 32자), 설명, 활성화 여부 |
| 가상 모델 | 가상 계정에 속하며, 클라이언트가 보내는 `model` 값 | 모델 ID, 컨텍스트 윈도우(기본 1,000,000), 최대 출력 토큰(기본 128,000), 라우팅 모드/전략/규칙 |
| 실제 계정 | 업스트림 공급자 자격 증명 | 이름, API 키, OpenAI BaseURL + 형식 토글, Anthropic BaseURL + 형식 토글 |
| 실제 모델 | 실제 계정 아래의 호출 가능한 업스트림 모델 | 업스트림 모델 ID, 컨텍스트 윈도우, 최대 출력 토큰 |
| 매핑 | 가상 모델 ↔ 실제 모델(다대다) | 우선순위(낮을수록 먼저 시도), 가중치, 활성화 여부 |

**인터페이스 형식 및 BaseURL**

| 클라이언트 프로토콜 | 가상 통합 BaseURL | 추가되는 경로 | 업스트림에 사용되는 실제 계정 필드 |
| --- | --- | --- | --- |
| OpenAI Chat Completions | `{public_base_url}/v1` | `/chat/completions` | `openai_base_url` + `/chat/completions` |
| Anthropic Messages | `{public_base_url}` | `/v1/messages` | `anthropic_base_url` + `/v1/messages` (BaseURL이 이미 `/v1`로 끝나면 `/messages`) |

### 게이트웨이 및 라우팅

- **프로토콜 호환성**
  - `POST /v1/chat/completions` → 실제 계정의 OpenAI BaseURL + `/chat/completions`로 전달
  - `POST /v1/messages` → 실제 계정의 Anthropic BaseURL + `/v1/messages`(BaseURL이 이미 `/v1`로 끝나면 `/messages`)로 전달
  - `GET /v1/models` → 호출하는 가상 계정에 대해 활성화된 가상 모델 목록
  - 브라우저 기반 클라이언트를 위한 CORS 활성화
- **인증**: `Authorization: Bearer ee-xxx` 또는 `x-api-key: ee-xxx`; 가상 키는 업스트림으로 전달되지 않습니다.
- **요청 재작성**: `model`을 실제 모델 ID로 바꾸고, 인증 헤더를 실제 계정 키로 교체하며, 다른 헤더(예: `anthropic-beta`)와 매개변수는 보존합니다.
- **스트리밍**: SSE는 청크 단위로 그대로 전달되고 즉시 플러시됩니다. OpenAI 스트리밍에서는 실제 토큰 사용량을 얻기 위해 `stream_options.include_usage=true`가 자동으로 추가됩니다.

### 라우팅 전략과 사용자 정의 규칙

모든 가상 모델에는 `routing_mode`가 있습니다:

- `preset` — 요청 프로토콜을 지원하는 모든 활성화된 매핑에 하나의 전략을 적용합니다.
- `rules` — 규칙을 위에서 아래로 평가하며 **처음 일치하는 규칙**이 채택됩니다. 규칙의 대상은 선택 순서대로 시도됩니다. `rule_fallback=true`이면 나머지 사용 가능한 매핑이 기본 전략을 사용하여 뒤에 추가됩니다. `false`이면 규칙 대상만 시도됩니다. 일치하는 규칙이 없으면 사용 가능한 모든 매핑이 기본 전략으로 사용됩니다.

기본 제공 전략:

| 전략 | 동작 |
| --- | --- |
| `priority` | 우선순위 오름차순으로 매핑을 시도합니다(동일 우선순위는 매핑 ID로 순서 결정). 예측 가능하며 가장 일반적으로 사용됩니다. |
| `weighted` | 가중치에 따른 비복원 무작위 순서; 가중치가 높을수록 먼저 시도될 확률이 높습니다. |
| `round_robin` | Redis에 저장된 커서를 사용하여 가상 모델별로 첫 번째 선택을 회전합니다. |
| `least_latency` | 최근 평균 지연 시간이 가장 낮은 매핑을 선호합니다. 측정되지 않은 매핑은 먼저 탐색됩니다. 지연 시간은 Redis의 EWMA(`gateway.latency_ewma_alpha`)로 추적되며 TTL은 1시간입니다. |

사용자 정의 규칙 표현식(안전하게 파싱되며 `eval` 없음):

- 변수: `tokens`(예상 입력 토큰), `max_output_tokens`, `stream`, `has_tools`, `has_images`, `message_count`, `protocol`(`openai` / `anthropic`), `user`, `model`
- 함수: `header("x-name")`, `contains(a, b)`, `startsWith(a, b)`, `lower(a)`, `len(a)`
- 연산자: `and` / `or` / `not`(또한 `&&` / `||` / `!`), `==` `!=` `>` `>=` `<` `<=`, 중위 `contains` / `startsWith`
- 예시: `tokens > 128000`, `tokens > 100000 and has_tools`, `protocol == "anthropic"`, `header("x-route") == "fast"`, `user contains "vip"`

규칙은 저장 시 백엔드에서 검증됩니다(구문, 변수/함수, 대상 소유권). 가상 모델 페이지에는 요청 컨텍스트(프로토콜, 토큰, 스트림, 도구, 이미지, 헤더 등)를 시뮬레이션하고, 실제 호출을 하거나 라운드 로빈 커서를 전진시키지 않으면서 일치한 규칙과 후보 순서를 표시하는 **라우트 미리보기**가 포함되어 있습니다.

### 페일오버와 쿨다운

- 후보는 순서대로 시도됩니다. 네트워크/연결 오류, 응답 읽기 오류, 또는 업스트림의 `401` `403` `404` `408` `409` `425` `429` 및 `5xx`에서 eeRouter는 다음 후보를 시도하고 실패한 매핑을 쿨다운합니다(`gateway.cooldown_seconds`, 기본 30초, 키 접두사가 적용된 Redis에 저장).
- 쿨다운 중인 매핑은 먼저 건너뜁니다. 모든 후보가 쿨다운 중이더라도 모든 후보를 순서대로 계속 시도합니다.
- `400` `413` `415` `422`와 같은 요청 오류는 업스트림에서 그대로 반환되며 페일오버를 유발하지 않습니다.
- 비스트리밍 요청은 응답이 작성되기 전까지 완전히 페일오버할 수 있습니다. 스트리밍 요청은 업스트림이 2xx를 반환하고 응답 헤더가 작성되면 전환을 중지합니다.
- 모든 후보가 실패하면 마지막 업스트림 오류 응답이 반환됩니다. 모두 네트워크 오류로 실패한 경우 프로토콜에 맞는 502가 반환됩니다.

### 요청/응답 캡처(감사 캐시 — standard 모드 전용)

이 "캐시"는 감사, 재생 검사, 문제 해결을 위한 **요청 및 응답 본문의 아카이브**이며 모델 호출에 응답하는 데 사용되지 않습니다.

> lite 모드에서는 캐시 기록을 제공하지 않습니다. 콘솔은 캐시 기록 항목을 숨기고 `/api/cache/*`는 404를 반환합니다.

```
일치 필터 → Redis 큐에 쓰기(SET EX + ZSET 인덱스) → 주기적/수동 배치 플러시로 MySQL 저장 → 보존 기간 경과 데이터 자동 정리
```

- Redis 키(`redis.key_prefix` 접두사 적용): `cache:item:{id}`, `cache:index`.
- 백그라운드 작업은 `flush_interval_seconds`(기본 30초)마다 `batch_size` 크기의 배치로 큐를 MySQL에 플러시합니다. 쓰기는 `INSERT IGNORE`를 사용하며 성공 후에만 확인되므로 충돌이 발생해도 기록이 유실되거나 중복되지 않습니다. 정상 종료 시에도 플러시를 시도합니다.
- **캐시 기록** 페이지는 대기 중인 Redis 기록과 영속된 MySQL 기록을 병합(대기 중인 기록 우선)하여 표시하고 수동 "지금 플러시"를 지원합니다.
- 캡처 설정(콘솔에서 편집 가능, MySQL `settings`에 저장):
  - 마스터 스위치, 요청 본문 캡처, 응답 본문 캡처, 성공한 요청만 캡처
  - 필터: 가상 계정, 가상 모델, 콘텐츠 키워드(요청/응답에서 대소문자를 구분하지 않는 부분 문자열 일치), 최소/최대 총 토큰
  - `ttl_seconds`(60초–30일, 기본 86400), `retention_days`(0 = 영구, 기본 30)
  - `flush_interval_seconds`, `batch_size`, `max_body_bytes`(기본 256KB; 초과 본문은 잘리며 잘린 것으로 표시됨), `queue_max_items`
- 캡처 실패는 경고로 기록되며 프록시나 사용량 집계에 영향을 주지 않습니다.

### 사용량 통계

- 가상 모델에 도달한 모든 유효 호출(성공 또는 최종 실패)은 `usage_records` 행을 기록합니다: 요청 ID, 가상 계정/모델, 실제 계정/모델, 프로토콜, 성공 여부, 상태 코드, 입력/출력/총 토큰, 지연 시간, 첫 토큰까지의 시간, 시도 횟수 및 오류 메시지.
- 토큰 집계:
  - OpenAI 비스트리밍: `usage.prompt_tokens / completion_tokens`; 스트리밍: `usage`를 포함하는 마지막 청크(`include_usage` 자동 활성화).
  - Anthropic 비스트리밍: `usage.input_tokens / output_tokens`, 입력 토큰에 `cache_creation_input_tokens`와 `cache_read_input_tokens` 포함; 스트리밍: `message_start`와 `message_delta`에서 집계.
  - 업스트림이 사용량을 생략하면 게이트웨이가 추정합니다(ASCII ≈ 4자/토큰, 비ASCII ≈ 1.33자/토큰, 이미지 ≈ 1000 입력 토큰).
- **개요** 페이지: 기간 대비 비교가 포함된 KPI, 일일 토큰 추세(키보드 탐색과 툴팁이 있는 차트/표), 프로토콜 분포, 상위 5개 가상 모델 / 실제 모델 / 실제 계정, 최근 요청, 아직 트래픽이 없을 때의 3단계 온보딩 가이드.
- **사용량 통계** 페이지: 4개 차원(가상 계정, 가상 모델, 실제 계정, 실제 모델), 임의의 날짜 범위와 키워드 검색, 합계 행 및 토큰 점유율 막대. 또한 전체 기록 또는 한 차원의 특정 엔티티에 대해 선택한 날짜보다 오래된 사용량 기록을 정리할 수 있습니다. 먼저 일치하는 행 수를 미리 본 다음 영구 삭제를 확인하며, 계정과 모델 구성은 영향을 받지 않습니다.
- 일일 집계는 `server.stats_utc_offset_hours`(기본 +8)를 사용합니다.

### 관리 콘솔

| 페이지 | 기능 |
| --- | --- |
| 로그인 | HttpOnly 세션 쿠키(standard 모드에서는 Redis, lite 모드에서는 프로세스 메모리에 저장)를 사용하는 관리자 로그인; 다국어 UI 전환기 |
| 개요 | KPI, 토큰 추세, 프로토콜 분포, 상위 5개, 최근 요청, 온보딩 단계 |
| 가상 계정 | 공용 BaseURL 표시/복사, 검색, 생성/편집, API 키 생성/회전, 표시/복사, 활성화/비활성화, 삭제 |
| 가상 모델 | 계정별 검색/필터, 생성/편집/활성화/비활성화/삭제, 라우팅 구성 열기 |
| 가상 모델 상세 | 라우팅 모드(고정 전략 / 사용자 정의 규칙), 4가지 전략, 프리셋이 있는 규칙 편집기, 순서가 있는 대상 선택기, 폴백 스위치, 인라인 매핑 우선순위/가중치/활성화 편집, 건너뛰기 사유가 있는 라우트 미리보기, 저장되지 않은 변경 보호 |
| 실제 계정 | 생성/편집/활성화/비활성화/삭제; OpenAI 및 Anthropic 형식, BaseURL, 최종 URL 미리보기 구성 |
| 실제 모델 | 계정별 검색/필터, 생성/편집/활성화/비활성화/삭제; 컨텍스트 및 최대 출력 프리셋 |
| 캐시 기록 | 캡처 상태 및 큐 요약, 필터(검색, 프로토콜, 결과, 소스, 날짜), 페이지네이션 목록, 포맷된 JSON / 원시 SSE가 있는 상세 드로어, 수동 플러시, 캡처 설정 드로어(standard 모드 전용) |
| 사용량 통계 | 4개 차원, 빠른/사용자 지정 날짜 범위, 키워드 검색, 요약 행 및 토큰 점유율 |
| 시스템 정보 | 통합 BaseURL, 런타임 상태(standard 모드의 MySQL/Redis, lite 모드의 SQLite), 설정 위치, 전달 규칙, OpenAI/Anthropic curl 예시 |

UI는 반응형이며(좁은 화면에서는 사이드바가 드로어로 접히고 표는 가로로 스크롤됨), 키보드 포커스 스타일과 `prefers-reduced-motion`을 지원하고, 모든 언어에서 왼쪽에서 오른쪽으로 진행되는 콘솔 레이아웃을 유지하면서 아랍어 텍스트는 올바른 오른쪽에서 왼쪽 bidi 순서로 렌더링합니다.

**지원 UI 언어**: English(기본), 简体中文, Français, Русский, Español, العربية, 日本語, 한국어. 로그인 페이지의 선택기 또는 콘솔의 사이드바/모바일 헤더에서 언어를 전환합니다. 선택한 언어는 브라우저에 저장됩니다. 콘솔은 선택한 언어를 `Accept-Language`로도 전송하므로 백엔드 검증 및 API 오류 메시지도 현지화됩니다(번역되지 않은 메시지는 English로 폴백).

### 보안 태세

- 실제 계정 API 키는 서버 측에 저장되며 관리 API에서 반환되거나 콘솔에 렌더링되지 않습니다.
- 관리자 세션 쿠키는 `HttpOnly`, `SameSite=Lax`이며 HTTPS / 신뢰된 프록시 헤더를 통해 제공될 때 `Secure`입니다.
- 사용자 정의 규칙 표현식은 목적에 맞게 구축된 파서로 파싱되며 동적 코드 평가는 없습니다.
- 가상 API 키는 암호학적 난수로 생성되며(`ee-` + 영숫자 32자), 언제든지 회전할 수 있습니다(이전 키는 즉시 무효화됩니다).

---

## 사용 사례

- **다중 공급자 라우팅** — 애플리케이션에 하나의 OpenAI 호환 및/또는 Anthropic 호환 엔드포인트를 노출하면서 모델별 또는 요청 규칙별로 서로 다른 업스트림으로 라우팅합니다.
- **팀 / 테넌트 격리** — 각 팀 또는 애플리케이션에 자체 가상 계정과 API 키를 제공하고, 실제 공급자 자격 증명을 건드리지 않고 키를 폐기하거나 회전합니다.
- **비용 및 안정성 제어** — 기본적으로 더 저렴하거나 빠른 모델을 선호하고, 실패 시 프리미엄 모델로 폴백하며, 긴 컨텍스트 또는 도구 호출 요청을 특화 모델로 라우팅합니다.
- **페일오버를 통한 고가용성** — 우선순위 또는 가중치 전략으로 여러 실제 계정/매핑을 구성하여 업스트림 속도 제한과 장애를 견딥니다.
- **감사 및 디버깅** — 요청/응답 본문을 선택적으로(예: 실패한 요청만, 특정 계정, 또는 키워드 일치) 캡처하고 콘솔에서 검사합니다.
- **사용량 가시성** — 자체 청구/로그 파이프라인을 구축하지 않고 팀, 모델, 업스트림별로 요청, 토큰, 성공률, 지연 시간을 추적합니다.
- **점진적 마이그레이션** — 클라이언트 코드를 변경하지 않고 규칙 또는 우선순위별로 한 공급자나 모델에서 다른 공급자나 모델로 이동합니다.

---

## 빠른 시작

### 옵션 0 — 다운로드 후 바로 실행(빠른 체험에 권장)

Go, Node.js, MySQL, Redis가 필요 없습니다. 사용 중인 플랫폼의 패키지를 내려받아 압축을 풀고 시작 스크립트를 실행하면 됩니다. 첫 실행 시 설정 마법사가 열리며(기본값은 로컬 SQLite를 쓰는 lite 모드), 완료되면 브라우저가 자동으로 열립니다.

**한 줄 설치(Linux / macOS):**

```bash
curl -fsSL https://raw.githubusercontent.com/omnishelley/eerouter/main/scripts/install.sh | sh
cd ~/.local/share/eerouter && ./start.sh
```

**수동 다운로드**: [GitHub Releases](https://github.com/omnishelley/eerouter/releases/latest)에서 `eerouter-<버전>-<OS>-<아키텍처>.tar.gz`(Linux/macOS) 또는 `.zip`(Windows)을 내려받습니다:

- **Linux / macOS**: 압축을 풀고 `./start.sh`를 실행합니다(실행 권한이 없으면 먼저 `chmod +x start.sh eerouter` 실행).
- **Windows**: 압축을 풀고 `start.bat`을 두 번 클릭합니다.
- **macOS에서 "개발자를 확인할 수 없음" 경고가 표시되면**: `xattr -d com.apple.quarantine ./eerouter`를 실행한 뒤 다시 시도하세요(위 설치 스크립트로 설치하면 발생하지 않습니다).

> lite 모드에서는 요청/응답 캐시 기록을 제공하지 않으며 단일 인스턴스만 지원합니다. 프로덕션 환경에서는 아래의 Docker Compose(standard 모드) 또는 사전 빌드된 이미지 `ghcr.io/omnishelley/eerouter:latest`를 사용하세요. 체크섬은 각 Release의 `checksums.txt`에 게시됩니다.

### 옵션 A — Docker Compose(권장)

요구 사항: Docker 및 Docker Compose v2.

```bash
git clone https://github.com/omnishelley/eerouter.git
cd eerouter
docker compose up -d --build
```

MySQL 8, Redis 7, eeRouter를 <http://localhost:8011>에서 시작합니다.

기본 관리자 자격 증명: `admin` / `eerouter123`(로컬이 아닌 모든 배포에서는 `docker-compose.yml`의 `EEROUTER_ADMIN_PASSWORD`를 변경하세요).

### 옵션 B — 소스에서 실행

요구 사항:

- Go 1.22+
- Node.js 20+(npm 포함)
- MySQL 8 및 Redis 4+(standard 모드 전용; lite 모드는 로컬 SQLite 파일만 필요하며 외부 서비스가 필요 없음)

1. 설정 파일을 준비합니다. 서버를 바로 시작할 수 있습니다. `config.yaml`이 없으면 터미널에서 대화형 **명령줄 설정 마법사**가 실행되어 실행 모드(standard/lite, 기본 standard), 수신 주소, 관리자 자격 증명, 그리고 그에 해당하는 저장소 설정(연결성 확인이 포함된 MySQL + Redis 또는 SQLite 파일 경로)을 묻고, `config.yaml`을 작성한 다음 계속 시작합니다. 또는 `config.example.yaml`을 `config.yaml`로 복사하여 편집하거나 `EEROUTER_*` 환경 변수로 덮어쓸 수 있습니다(`config.yaml`에는 자격 증명이 포함되며 git에서 무시됩니다). 수동 예시:

```yaml
server:
  listen: ":8011"
  public_base_url: "auto"     # 프로덕션에서는 고정 URL을 설정하세요. 예: https://router.example.com
  dist_dir: "./web/dist"
admin:
  username: "admin"
  password: "eerouter123"     # 반드시 변경하세요
mysql:
  host: "127.0.0.1"
  port: 3306
  user: "root"
  password: "123456"
  database: "eerouter"
redis:
  host: "127.0.0.1"
  port: 6379
  password: ""
  key_prefix: "eerouter:"
```

`eerouter` 데이터베이스와 모든 테이블은 첫 시작 시 자동으로 생성됩니다.

2. 의존성을 설치하고 빌드한 다음 실행합니다:

```bash
make deps      # go mod download + npm install
make build     # web/dist와 backend/bin/eerouter 빌드
make run       # :8011에서 서버 시작
```

또는 단계별로:

```bash
cd web && npm install && npm run build && cd ..
cd backend && go build -o bin/eerouter ./cmd/eerouter && cd ..
./backend/bin/eerouter -config config.yaml
# 또는 nohup으로 백그라운드 실행: nohup ./backend/bin/eerouter -config config.yaml > eerouter.log 2>&1 & echo $! > eerouter.pid
```

<http://localhost:8011>을 열고 `config.yaml`의 관리자 계정으로 로그인합니다.

프론트엔드 핫 리로드가 포함된 개발 모드:

```bash
# 터미널 1 — 백엔드(:8011)
make dev-backend
# 터미널 2 — Vite(:5173, /api와 /v1을 127.0.0.1:8011로 프록시)
make dev-web
```

---

### 옵션 C — 간소화된 lite 모드(SQLite, Redis 없음)

MySQL 또는 Redis 없이 가벼운 단일 인스턴스 배포를 위한 모드입니다:

- 첫 시작 시 자동으로 생성되는 로컬 SQLite 파일(WAL 모드)을 사용합니다.
- 요청/응답 캐시 캡처를 사용할 수 없습니다(콘솔에서 숨기며 `/api/cache/*`는 404를 반환).
- 관리자 세션과 라우팅 런타임 상태(라운드 로빈 커서, 지연 시간 EWMA, 쿨다운)는 프로세스 메모리에 있으며 재시작 시 초기화되고 인스턴스 간에 공유되지 않습니다.
- 그 외 라우팅, 페일오버, 사용량 통계, 관리 기능은 standard 모드와 동일합니다.

`config.yaml`에 설정합니다(또는 `EEROUTER_MODE=lite`, `EEROUTER_SQLITE_PATH=./eerouter.db`):

```yaml
mode: "lite"
sqlite:
  path: "./eerouter.db"
admin:
  username: "admin"
  password: "eerouter123"     # 반드시 변경하세요
```

대화형 설정 마법사도 모드를 묻고 `lite`를 선택하면 MySQL/Redis 프롬프트를 건너뜁니다.

## 3분 만에 첫 라우팅

로그인 후:

1. **실제 계정 → 새로 만들기** — 업스트림 API 키, OpenAI BaseURL(보통 `/v1`로 끝남) 및/또는 Anthropic BaseURL(서비스 루트 URL)을 입력하고 해당 프로토콜 형식을 활성화합니다.
2. **실제 모델 → 새로 만들기** — 실제 계정을 선택하고 업스트림 모델 ID(예: `gpt-4.1`, `claude-sonnet-4-5`)를 입력하며 컨텍스트 윈도우와 최대 출력 토큰(기본 1,000,000 / 128,000)을 설정합니다.
3. **가상 계정 → 새로 만들기** — eeRouter가 `ee-` API 키를 자동으로 생성합니다.
4. **가상 모델 → 새로 만들기** — 가상 계정을 선택하고 클라이언트가 사용할 모델 ID(예: `smart-chat`)를 입력합니다. 자동으로 라우팅 구성 페이지로 이동합니다.
5. 라우팅 페이지에서 **매핑 추가**(하나 이상의 실제 모델 선택), 우선순위/가중치 조정, 전략 선택 또는 사용자 정의 규칙 작성, **라우트 미리보기**로 후보 순서 검증을 수행합니다.
6. 클라이언트에서 호출:

```bash
# OpenAI 형식 — BaseURL = http://localhost:8011/v1
curl http://localhost:8011/v1/chat/completions \
  -H "Authorization: Bearer ee-your-virtual-key" \
  -H "Content-Type: application/json" \
  -d '{"model":"smart-chat","messages":[{"role":"user","content":"Hello!"}]}'

# Anthropic 형식 — BaseURL = http://localhost:8011
curl http://localhost:8011/v1/messages \
  -H "x-api-key: ee-your-virtual-key" \
  -H "anthropic-version: 2023-06-01" \
  -H "Content-Type: application/json" \
  -d '{"model":"smart-chat","max_tokens":1024,"messages":[{"role":"user","content":"Hello!"}]}'
```

SDK 사용 시:

```python
# OpenAI SDK
from openai import OpenAI

client = OpenAI(base_url="http://localhost:8011/v1", api_key="ee-your-virtual-key")
resp = client.chat.completions.create(
    model="smart-chat",
    messages=[{"role": "user", "content": "Hello!"}],
)
print(resp.choices[0].message.content)
```

```python
# Anthropic SDK
import anthropic

client = anthropic.Anthropic(base_url="http://localhost:8011", api_key="ee-your-virtual-key")
msg = client.messages.create(
    model="smart-chat",
    max_tokens=1024,
    messages=[{"role": "user", "content": "Hello!"}],
)
print(msg.content[0].text)
```

---

## 설정

모든 설정은 `config.yaml`에 있으며, 환경 변수(`EEROUTER_*`)가 파일 값을 덮어씁니다. 설정을 변경한 후 백엔드를 재시작하세요.

| 키 | 기본값 | 설명 |
| --- | --- | --- |
| `mode` | `standard` | 실행 모드: `standard`는 MySQL + Redis를 사용하고 캐시 기록을 지원합니다. `lite`는 로컬 SQLite 파일을 사용하며 Redis와 캐시 기록이 없습니다 |
| `sqlite.path` | `./eerouter.db` | lite 모드의 SQLite 파일 경로(상위 디렉터리는 자동으로 생성됨) |
| `server.listen` | `:8011` | 관리 콘솔 및 게이트웨이 수신 주소 |
| `server.public_base_url` | `auto` | 가상 계정에 표시/사용되는 공개 BaseURL; `auto`는 요청 호스트에서 파생됩니다. 프로덕션에서는 고정 URL을 설정하세요 |
| `server.dist_dir` | `./web/dist` | 프론트엔드 빌드 출력 디렉터리(작업 디렉터리 기준) |
| `server.stats_utc_offset_hours` | `8` | 일일 통계 집계에 사용되는 시간대 오프셋 |
| `server.trust_proxy_headers` | `false` | 리버스 프록시의 `X-Forwarded-Proto` / `X-Forwarded-Host` 신뢰 |
| `admin.username` / `admin.password` | `admin`(비밀번호는 설정에서 가져오며 Docker Compose는 `eerouter123`로 설정) | 단일 관리자 로그인(프로덕션에서는 변경하세요) |
| `admin.session_ttl_hours` | `24` | 관리자 세션 수명 |
| `mysql.host/port/user/password/database` | 포트 `3306`, 데이터베이스 `eerouter`(호스트/사용자/비밀번호는 설정에서) | MySQL 연결; 데이터베이스는 자동 생성됨(standard 모드 전용) |
| `mysql.max_open_conns/max_idle_conns/conn_max_lifetime_minutes` | `50` / `10` / `30` | 연결 풀 설정(standard 모드 전용) |
| `redis.host/port/password/db` | 포트 `6379`, DB `0`(호스트/비밀번호는 설정에서) | Redis 연결(standard 모드 전용) |
| `redis.key_prefix` | `eerouter:` | 모든 Redis 키의 접두사(standard 모드 전용) |
| `gateway.response_header_timeout_seconds` | `120` | 업스트림 응답 헤더(첫 스트리밍 바이트 포함) 대기 제한 시간 |
| `gateway.upstream_timeout_seconds` | `600` | 비스트리밍 요청의 전체 제한 시간 |
| `gateway.cooldown_seconds` | `30` | 페일오버가 가능한 오류 발생 후 매핑의 쿨다운 |
| `gateway.max_request_body_bytes` | `20971520` | 최대 클라이언트 요청 본문(20MB) |
| `gateway.max_upstream_error_bytes` | `1048576` | 업스트림 오류 본문에서 읽는 최대 바이트 수 |
| `gateway.latency_ewma_alpha` | `0.3` | `least_latency`의 EWMA 평활 계수 |
| `gateway.default_anthropic_version` | `2023-06-01` | 클라이언트가 생략한 경우 업스트림으로 전송되는 기본 `anthropic-version` |

환경 변수 덮어쓰기: `EEROUTER_MODE`, `EEROUTER_SQLITE_PATH`, `EEROUTER_LISTEN`, `EEROUTER_PUBLIC_BASE_URL`, `EEROUTER_ADMIN_USERNAME`, `EEROUTER_ADMIN_PASSWORD`, `EEROUTER_MYSQL_HOST/PORT/USER/PASSWORD/DATABASE`, `EEROUTER_REDIS_HOST/PORT/PASSWORD/DB/KEY_PREFIX`. 설정 파일 경로 자체는 `EEROUTER_CONFIG`(또는 `-config`)로 설정할 수 있습니다.

**MySQL 테이블(standard 모드)**: `virtual_accounts`, `virtual_models`, `virtual_model_targets`, `real_accounts`, `real_models`, `usage_records`, `cache_records`, `settings`.

**SQLite 테이블(lite 모드)**: `cache_records`를 제외한 동일한 세트; 첫 시작 시 자동으로 생성됩니다.

**Redis 키(standard 모드, 모두 접두사 적용)**: `session:{token}`, `rr:{virtual_model_id}`, `latency:{target_id}`, `cooldown:{target_id}`, `cache:item:{record_id}`, `cache:index`. lite 모드에서 세션과 라우팅 런타임 상태(라운드 로빈 커서, 지연 시간 EWMA, 쿨다운)는 프로세스 메모리에 있습니다.

**프로덕션 참고 사항**: 기본 관리자 비밀번호를 변경하고, HTTPS(리버스 프록시) 뒤에서 실행하며, 고정된 `server.public_base_url`을 구성(또는 `trust_proxy_headers` 활성화)하고, standard 모드에서는 전용 MySQL 사용자와 비밀번호로 보호된 Redis 인스턴스를 사용하세요. lite 모드에서는 SQLite 파일을 영속 스토리지에 저장하고 백업하며 단일 인스턴스로 실행하세요.

---

## API 참조

### 게이트웨이 엔드포인트

| 메서드 | 경로 | 참고 |
| --- | --- | --- |
| `POST` | `/v1/chat/completions` | OpenAI Chat Completions; `Authorization: Bearer ee-...`로 인증(`x-api-key`도 가능) |
| `POST` | `/v1/messages` | Anthropic Messages; `x-api-key: ee-...`로 인증(`Authorization: Bearer`도 가능) |
| `GET` | `/v1/models` | 호출하는 가상 계정에 대해 활성화된 가상 모델 목록 |

클라이언트에 표시되는 BaseURL: OpenAI `{public_base_url}/v1`, Anthropic `{public_base_url}`.

### 관리 API

`/api/auth/login`과 `/api/health`를 제외한 모든 엔드포인트는 관리자 세션 쿠키가 필요합니다. 오류는 `{"error":{"code":"...","message":"..."}}` 형식을 사용합니다.

| 메서드 및 경로 | 설명 |
| --- | --- |
| `POST /api/auth/login` / `POST /api/auth/logout` / `GET /api/auth/me` | 로그인, 로그아웃, 현재 사용자 |
| `GET /api/health` / `GET /api/system/info` | 공개 상태 확인 / 시스템 및 엔드포인트 정보; `mode`(`standard`/`lite`)와 해당 의존성 상태 포함 |
| `GET /api/virtual-accounts/generate-key` | 고유한 `ee-` 키 생성 |
| `GET/POST /api/virtual-accounts`, `GET/PUT/DELETE /api/virtual-accounts/{id}`, `POST .../rotate-key` | 가상 계정 |
| `GET/POST /api/real-accounts`, `GET/PUT/DELETE /api/real-accounts/{id}` | 실제 계정 |
| `GET/POST /api/real-models`, `GET/PUT/DELETE /api/real-models/{id}` | 실제 모델 |
| `GET/POST /api/virtual-models`, `GET/PUT/DELETE /api/virtual-models/{id}` | 가상 모델 및 라우팅 구성(`GET` 상세는 `{model, targets}` 반환) |
| `POST /api/virtual-models/{id}/targets` | 매핑 일괄 추가 |
| `PUT/DELETE /api/targets/{id}` | 매핑의 우선순위/가중치/활성화 여부 업데이트 또는 삭제 |
| `POST /api/virtual-models/{id}/route-preview` | 후보 순서, 일치한 규칙, 건너뛴 매핑 미리보기 |
| `GET/PUT /api/cache/settings` | 캡처 설정 읽기/저장(standard 모드 전용; lite 모드에서는 404) |
| `GET /api/cache/records`, `GET /api/cache/records/{id}`, `POST /api/cache/flush` | 목록(Redis + MySQL 병합), 상세, 수동 플러시(standard 모드 전용; lite 모드에서는 404) |
| `GET /api/stats/overview?days=7` | 개요 지표, 추세, 프로토콜 분포, 상위 5개, 최근 요청 |
| `GET /api/stats/usage?dimension=...&from=YYYY-MM-DD&to=YYYY-MM-DD&q=` | 4차원 사용량 통계 및 합계 |
| `GET /api/stats/usage/entities?dimension=...` | 이 차원에 사용량 기록이 있는 엔티티 목록(정리 대상 선택기) |
| `POST /api/stats/cleanup` | 날짜 이전의 사용량 기록 삭제: `{before, dimension?, entity_id?, dry_run?}`; `dry_run=true`는 일치 항목만 계산하며, `dimension`이 비어 있으면 모든 기록을 의미합니다 |

---

## 프로젝트 구조

```
.
├── config.yaml                  # 런타임 설정
├── Dockerfile / docker-compose.yml
├── Makefile
├── backend/
│   ├── cmd/eerouter/main.go     # 진입점: 의존성 초기화, 라우트, 정상 종료, SPA 호스팅
│   ├── internal/
│   │   ├── config/              # YAML 설정 + 환경 변수 덮어쓰기 + 검증
│   │   ├── database/            # MySQL / SQLite 연결, 데이터베이스 자동 생성, 내장 스키마
│   │   ├── domain/              # 엔티티 및 공통 검증
│   │   ├── store/               # 모든 데이터 접근(MySQL / SQLite 방언 차이 격리)
│   │   ├── routing/             # 표현식 파서, 라우팅 엔진 및 전략
│   │   ├── gateway/             # /v1 프록시: 컨텍스트 추출, 페일오버, SSE 패스스루, 사용량 파싱, Redis/메모리 라우팅 런타임
│   │   ├── capture/             # 캡처 설정, 필터, Redis 큐, 주기적 플러시(standard 모드 전용)
│   │   ├── api/                 # 관리자 REST API 및 세션 인증(Redis/메모리 세션 저장소)
│   │   ├── i18n/                # 현지화된 API 메시지(en/zh/fr/ru/es/ar/ja/ko)
│   │   ├── idgen/               # API 키 / 요청 ID / UUID 생성
│   │   └── integration/         # 실제 MySQL/Redis와 모의 업스트림을 사용한 엔드투엔드 테스트
│   └── go.mod
└── web/
    └── src/
        ├── api/                 # 타입 정의 및 요청 헬퍼
        ├── components/          # 모달, 토글, 복사, 페이지네이션, 추세 차트, 라우트 미리보기, 언어 전환기
        ├── composables/         # 인증 상태, 토스트, 확인 대화상자
        ├── data/                # 공급자 API 프리셋
        ├── i18n/                # 로케일 코어 및 en/zh/fr/ru/es/ar/ja/ko 사전
        ├── layouts/             # 반응형 사이드바가 있는 앱 셸
        ├── pages/               # 로그인, 개요, 계정/모델, 라우팅, 캐시, 사용량, 시스템 정보
        ├── router/  styles/  utils/
        └── vite.config.ts
```

---

## 국제화(i18n)

웹 콘솔과 백엔드 API는 8개 언어를 제공합니다:

| 언어 | 로케일 코드 |
| --- | --- |
| English(기본) | `en` |
| 简体中文 | `zh` |
| Français | `fr` |
| Русский | `ru` |
| Español | `es` |
| العربية | `ar` |
| 日本語 | `ja` |
| 한국어 | `ko` |

- 콘솔의 **로그인 페이지** 또는 **사이드바 / 모바일 헤더**에 있는 지구본 선택기에서 언어를 전환합니다.
- 선택한 언어는 `localStorage`(`eerouter.locale`)에 저장됩니다. 저장된 기본 설정이 없으면 UI는 English로 기본 설정됩니다.
- 아랍어는 English와 동일한 왼쪽에서 오른쪽 레이아웃을 유지합니다(사이드바는 왼쪽, 콘텐츠는 왼쪽 정렬, 레이블 앞에 아이콘). 아랍어 텍스트 자체는 올바른 오른쪽에서 왼쪽 bidi 순서로 렌더링됩니다.
- **백엔드 메시지**: API 응답은 `Accept-Language` 헤더(또는 `?lang=` 쿼리 매개변수)에 따라 현지화됩니다. 지원 값은 `en`, `zh`, `fr`, `ru`, `es`, `ar`, `ja`, `ko`입니다. English가 기본값이자 지원되지 않는 언어의 폴백입니다.
- UI 언어를 추가하려면 `en.ts`와 동일한 키로 `web/src/i18n/locales/<code>.ts`를 만들고, `web/src/i18n/index.ts`에 등록하며, `localeOptions`에 추가합니다. 백엔드 메시지의 경우 `internal/i18n/messages_<code>.go`를 추가하고 `internal/i18n/i18n.go`에 등록합니다.

---

## 테스트

```bash
# 백엔드 테스트(엔드투엔드 통합 테스트는 config.yaml의 MySQL/Redis 필요; lite 모드는 외부 서비스 불필요)
cd backend && go test ./...

# 외부 서비스 없이 실행하는 테스트(SQLite lite 저장소 테스트 포함)
cd backend && go test ./internal/config/ ./internal/routing/ ./internal/gateway/ ./internal/store/

# 프론트엔드 타입 검사 및 프로덕션 빌드
cd web && npm run typecheck && npm run build
```

`internal/integration`의 통합 테스트는 별도의 데이터베이스(`eerouter_it`)와 임시 Redis 키 접두사를 사용하므로 `eerouter` 데이터에는 절대 영향을 주지 않습니다. 로그인/인증, CRUD 및 검증, 매핑/키 유출 검사, 라우트 미리보기와 사용자 정의 규칙, OpenAI 페일오버 및 쿨다운 건너뛰기, SSE 패스스루와 사용량 파싱, Anthropic 비스트리밍/스트리밍, 400 패스스루와 실패 통계, 캐시 필터 설정/병합 목록/상세/플러시, 4차원 사용량 통계, 키 회전, 연쇄 삭제와 규칙 정리, 로그아웃을 다룹니다.

---

## 알려진 제한 사항 및 참고 사항

- **OpenAI Chat Completions**와 **Anthropic Messages**만 구현합니다. Embeddings, Responses, Images, Files 및 기타 엔드포인트는 아직 포함되지 않았습니다.
- 라우팅 규칙의 `tokens`는 문자 기반 **추정** 입력 토큰 수이며 정확한 토큰화가 아닙니다. 청구/통계 토큰은 업스트림 `usage`를 우선합니다.
- "캐시"는 시맨틱/프롬프트 응답 캐시가 아닌 요청/응답 아카이브입니다.
- 설정에서 단일 관리자 계정만 제공하며 아직 다중 사용자 RBAC는 없습니다. 프로덕션에서는 HTTPS를 사용하세요.
- standard 모드에서는 라우팅 커서, 지연 시간 EWMA, 쿨다운 상태가 Redis에 있으며 단일 Redis 인스턴스를 가정합니다. `least_latency`는 측정되지 않은 매핑을 먼저 탐색합니다. lite 모드에서는 프로세스 메모리에 있으며 재시작 시 초기화되고 인스턴스 간에 공유되지 않습니다.
- 캐시 기록 캡처는 standard 모드에서만 사용할 수 있으며 lite 모드에서는 사용할 수 없습니다. 캐시 키워드 필터링은 캡처된 콘텐츠에 적용되며, `max_body_bytes`를 초과하는 콘텐츠는 저장 및 일치 전에 잘립니다.
- 백그라운드 캐시 플러시는 Redis 큐를 통해 조정되는 인스턴스당 직렬 작업입니다. 정상 종료 시 현재 인스턴스의 대기 중 항목만 플러시합니다.
- lite 모드는 SQLite(WAL, 단일 작성자)를 사용하며 가벼운 단일 인스턴스 배포에 적합합니다. 관리자 세션은 메모리에 유지되며 재시작 후 다시 로그인해야 합니다.
- 프론트엔드는 Go 서버가 `server.dist_dir`에서 제공합니다. 리버스 프록시 뒤에 있는 경우 표시되는 BaseURL에 클라이언트가 접근할 수 있도록 `server.public_base_url`(또는 `trust_proxy_headers`)을 설정하세요.
- 백엔드 API 메시지는 8개 지원 언어를 다룹니다. 번역이 없는 메시지는 English로 폴백합니다.

---

## 기여하기

eeRouter 프로그램에 기여해 주실 것을 고려해 주셔서 감사합니다!

다음 사항을 확인해 주세요:

1. 저장소를 포크하고 기능 브랜치를 만듭니다.
2. 변경 사항을 집중적으로 유지하고 기존 Go / Vue 스타일을 따릅니다(새 프론트엔드 프레임워크 금지, 백엔드는 표준 라이브러리 `net/http`).
3. 시스템은 8개 언어(`en`, `zh`, `fr`, `ru`, `es`, `ar`, `ja`, `ko`)를 지원합니다. UI 텍스트의 경우 **모든** 로케일 파일에 키를 추가하세요. English가 기준(원본)입니다.
4. PR을 열기 전에 `go test ./...`, `npm run typecheck`, `npm run build`를 실행합니다.
5. 대규모 기능은 먼저 이슈를 열어 설계를 조율하세요.

---

## 라이선스

eeRouter 프로그램은 [MIT 라이선스](LICENSE)로 배포되는 오픈 소스 소프트웨어입니다.

