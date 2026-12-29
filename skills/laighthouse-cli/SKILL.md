---
name: laighthouse-cli
description: laighthouse 서비스(app.laight.ai)를 터미널의 laighthouse-cli로 다룬다. 로그인 확인, 브랜드 목록·기본 브랜드, 조직 트리, 브랜드·그룹 이름 바꾸기, 멤버·권한 조회, 초대 보내기·취소, 역할 만들기·바꾸기, 팀, 보고서 목록, 엑셀/CSV 업로드와 처리 상태, 전용 명령이 없는 API 호출에 쓴다. "laighthouse-cli", "라이트하우스 CLI", "멤버 초대해줘", "역할 만들어줘", "브랜드 이름 바꿔줘", "이 사람 권한 확인", "엑셀 업로드해줘", "업로드 상태", "보고서 목록" 같은 요청이면 이 스킬을 쓴다. 성과 데이터 조회나 보고서 생성에는 쓰지 않는다.
---

# laighthouse-cli

브라우저 없이 laighthouse를 다루는 CLI입니다. 웹 화면과 같은 API를 부르므로 권한도 웹과 같습니다.
명령마다 `--help`에 기능, 대응하는 API, 필요한 권한이 적혀 있습니다. 아래 표에 없는 플래그는 추측하지 말고 `--help`를 봅니다.

## 매번 지킬 것

1. **결과는 `--json`으로 받습니다.** 표 출력은 사람이 읽는 용도라 잘리거나 바뀔 수 있습니다. `--json`은 API 응답을 그대로 냅니다.
2. **prod에만 접속합니다.** laighthouse-cli는 `https://app.laight.ai`에만 접속하고 `--env` 옵션이 없습니다. `알 수 없는 환경` 오류가 나면 셸에 남은 `LAIGHTHOUSE_ENV`를 지우고(`unset LAIGHTHOUSE_ENV`) 다시 실행합니다.
3. **쓰기 전에 사용자 확인을 받습니다.** 쓰기 명령은 묻지 않고 바로 실행됩니다. 특히 `invite`는 그 자리에서 메일이 나갑니다. 실행할 명령을 그대로 보여 주고 승인받은 뒤 실행합니다. `--dry-run`이 있는 명령은 그것부터 돌립니다.
4. **실패는 종료 코드로 판단합니다.** 성공 0, 실패 1. 오류는 stderr에 `오류: ...` 한 줄로 나옵니다. 잘못된 명령 이름이면 비슷한 명령을 제안합니다.

## 시작 점검

```sh
laighthouse-cli whoami --json          # 로그인 상태, 소속 조직, 기본 브랜드
```

- `tenant.customer_type`은 조직의 유형입니다: `advertiser`(광고주), `agency`(대행사). `null`이면 운영 테넌트이거나 아직 분류하지 않은 고객입니다. 둘은 `tenant.tenant_kind`로 구분합니다.
- `세션이 만료됐습니다` / `login을 먼저 실행하세요` → 로그인은 브라우저 승인이 필요해 에이전트가 끝낼 수 없습니다. 사용자에게 `! laighthouse-cli login`을 직접 치라고 안내하고 기다립니다.
- 사용자가 비밀번호 로그인을 원하고 비밀번호를 환경변수로 줬다면: `echo "$LAIGHTHOUSE_PASSWORD" | laighthouse-cli login --username <이메일> --password-stdin`. 비밀번호를 명령줄 인자나 파일에 적지 않습니다.
- `토큰 갱신 실패: ... no such host` → 네트워크(VPN 등) 문제입니다. 다시 로그인해도 안 풀립니다.
- 토큰은 `~/.config/laighthouse/credentials.json`에 환경별로 저장되고 자동 갱신됩니다. 이 파일을 읽거나 출력하지 않습니다.

## 대상 지정

- 브랜드·멤버는 ID 대신 이름이나 이메일 **일부**로 지정할 수 있습니다. 여러 개에 맞으면 실패하므로 그때는 ID를 씁니다.
- 역할과 `brands rename`의 노드는 이름 **전체**나 ID로 지정합니다.
- 브랜드가 필요한 명령(`reports`, `upload`, `brands access`)은 `--brand` → `LAIGHTHOUSE_BRAND` → `brands use`로 정한 기본값 순서로 브랜드를 고릅니다. 사용자가 브랜드를 말했으면 기본값에 기대지 말고 `--brand`를 붙입니다. `brands use`는 사용자의 로컬 설정을 바꾸므로 부탁받았을 때만 씁니다.
- 목록은 기본 50개만 옵니다. 전부 필요하면 `--all`을 붙입니다.

## 명령 지도

| 하고 싶은 일 | 명령 | 필요 권한 |
|---|---|---|
| 내 계정·권한 | `whoami --permissions` | — |
| 브랜드 목록 | `brands` | — |
| 조직 트리(그룹·브랜드) | `brands tree [--archived]` | — |
| 브랜드에 접근하는 사람·팀 | `brands access [브랜드]` | member.read |
| 멤버 목록 | `members --all` | member.read |
| 멤버 한 명의 권한 | `members show <이메일 일부\|UID>` | member.read, permission.inspect |
| 역할 목록·상세 | `roles`, `roles show <역할>` | — |
| 팀 목록 | `teams` | — |
| 보고서 목록 | `reports --brand <B> [--type daily,mtd,monthly,dashboard,calendar] [--from/--to YYYY-MM-DD] [-q 이름]` | report.read |
| 보고서 메타데이터 | `reports show <ID>` | report.read |
| 업로드 대상 연결 | `upload connections --brand <B>` | datasource.manage |
| 업로드 이력·상태 | `upload history [--status failed]`, `upload status <ID>` | datasource.manage |
| 권한 키 전체 목록 | `api GET /api/authz/permissions` | — |

보고서 본문(차트)은 CLI로 볼 수 없습니다. `reports show <ID> --web`은 사용자의 브라우저를 여는 명령이라 에이전트가 쓸 일은 거의 없고, 대신 웹 주소를 알려 줍니다.

## 쓰기 명령 (실행 전 확인)

| 하고 싶은 일 | 명령 | 주의 |
|---|---|---|
| 초대 | `invite <이메일>... --role <역할> [--scope <노드>] [--expires YYYY-MM-DD] [--ttl 14d]` | 바로 메일 발송. 외부 역할은 `--expires` 필수. 이미 초대한 주소는 실패하고, 조건을 바꾸려면 `--replace` |
| 초대 관리 | `invite list`, `invite resend <ID>`, `invite revoke <ID>` | `resend`는 메일 재발송 |
| 역할 만들기 | `roles create <이름> -p <키,키> --dry-run` → 확인 후 `--dry-run` 빼고 실행 | 내가 조직 전체에서 가진 키만 줄 수 있음 |
| 역할 바꾸기 | `roles update <역할> [--name 새이름] [-p 키,...] --dry-run` | `-p`는 **추가가 아니라 통째 교체**. 기존 키를 `roles show`로 읽고 합쳐서 넘김 |
| 역할 지우기 | `roles delete <역할> --dry-run` | 그 역할을 가진 멤버·팀이 있으면 실패 |
| 브랜드·그룹 이름 바꾸기 | `brands rename <노드> <새 이름> --dry-run` → 확인 후 `--dry-run` 빼고 실행 | 노드 깊이에 맞는 `level1~3.update` 필요. 조직 이름(트리 맨 위)은 못 바꿈. `--brand`·`LAIGHTHOUSE_BRAND`에 옛 이름을 적어 둔 스크립트는 그 브랜드를 못 찾거나 옛 이름이 들어간 다른 브랜드를 고를 수 있어, 새 이름이나 ID로 고쳐야 함 |
| 파일 업로드 | `upload <파일> --brand <B> [--connection <매체>] [--date YYYY-MM-DD] --wait` | .xlsx/.csv, 50MB 이하 |

- 초대 범위 플래그가 버전에 따라 다릅니다. v0.5.0부터 `--scope <노드 이름|ID>`이고, 그 전에는 `--brand`였습니다. `invite --help`로 확인하고 씁니다.
- 결재 정책에 걸리면 바로 실행되지 않고 결재 대기가 됩니다. 승인자를 골라야 하는 정책이면 오류 메시지에 후보가 나오니, 사용자에게 고르게 한 뒤 `--approver <이메일>`을 붙여 다시 실행합니다.
- `brands rename --json` 결과에 `approval_request_id`가 있으면 결재 대기라 이름은 아직 바뀌지 않았습니다. 결재 화면에 새 이름이 보이지 않을 수 있으니, 결재자에게 새 이름을 따로 알리라고 사용자에게 안내합니다.
- `brands rename` 응답의 `storage`는 늘 `null`입니다. 저장 공간이 없다는 뜻이 아닙니다.

## 업로드 흐름

1. `upload connections --brand <B> --json` → 연결이 여럿이면 매체 이름 전체나 ID를 고릅니다. "기준일: 필요"인 연결은 `--date`가 필요합니다.
2. `upload <파일> --brand <B> --connection <매체> --wait --json`
3. 결과 상태를 읽습니다.
   - `success`: 끝
   - `failed`: 응답의 오류 내용을 사용자에게 전합니다
   - `mapping_needed`: 열 이름 매핑이 필요합니다. CLI로는 못 하고 웹의 데이터 업로드 화면에서 이어서 해야 한다고 안내합니다
   - `--wait` 없이 올렸다면 `upload status <ID>`로 확인합니다
4. 연결이 하나도 없으면 웹에서 매체를 먼저 연결해야 합니다.

## 전용 명령이 없을 때: `api`

```sh
laighthouse-cli api GET "/api/authz/audit?limit=20"
laighthouse-cli api POST /api/authz/teams --data '{"name":"그로스팀"}'
laighthouse-cli api PATCH /api/report/<id>/published --data @body.json   # @- 는 표준 입력
```

- 경로는 `/api/...`나 `/auth/...`로 시작합니다. 엔드포인트 목록은 `https://app.laight.ai/api/docs`에 있습니다.
- 응답은 늘 JSON 그대로 나오므로 `--json`이 필요 없습니다. 2xx가 아니면 종료 코드 1입니다.
- `GET`이 아니면 쓰기입니다. 위의 확인 규칙을 똑같이 따릅니다.

## 자주 쓰는 조합

```sh
# 어떤 사람이 브랜드 B에서 무엇을 할 수 있나
laighthouse-cli members show kim@ --json
laighthouse-cli brands access B --json

# 실패한 업로드만
laighthouse-cli upload history --brand B --status failed --json

# 역할에 키 하나 추가 (교체 방식이라 기존 키를 합친다)
laighthouse-cli roles show 마케터 --json      # 기존 키 확인
laighthouse-cli roles update 마케터 -p <기존키들>,ad_asset.manage --dry-run
```
