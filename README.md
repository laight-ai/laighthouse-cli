# laighthouse-cli

laighthouse 서비스를 브라우저 대신 터미널에서 다루는 CLI입니다. 멤버·조직 조회, 초대, 보고서 목록, 엑셀 업로드처럼 화면이 없어도 되는 기능을 제공합니다. 사람이 직접 치는 용도와 에이전트가 셸로 부르는 용도를 겸합니다.

## 설치

Go가 없어도 npm(Node.js 18 이상)으로 설치할 수 있습니다. npm이 OS에 맞는 바이너리만 골라 받습니다(macOS·Linux·Windows, x64·arm64).

```sh
npm install -g @laight-ai/laighthouse-cli
npm update -g @laight-ai/laighthouse-cli   # 새 버전으로 올리기
```

macOS·Linux에서는 Homebrew로도 설치할 수 있습니다.

```sh
brew install laight-ai/tap/laighthouse-cli
brew upgrade laighthouse-cli   # 새 버전으로 올리기
```

Go가 있으면 `go install`로도 설치할 수 있습니다.

```sh
go install github.com/laight-ai/laighthouse-cli/cmd/laighthouse-cli@latest
```

GitHub Releases에서 OS별 바이너리를 직접 받을 수도 있습니다.

## 시작

```sh
laighthouse-cli login                      # 브라우저 로그인 (prod)
laighthouse-cli login --password           # 이메일·비밀번호
laighthouse-cli whoami
laighthouse-cli whoami --permissions       # 내가 가진 권한 키 (범위별)
laighthouse-cli brands                     # 브랜드 목록
laighthouse-cli brands use 브랜드A          # 기본 브랜드 지정 → 이후 --brand 생략
laighthouse-cli brands access              # 기본 브랜드에 접근할 수 있는 사람과 팀
laighthouse-cli brands rename 브랜드A "브랜드 에이" --dry-run   # 브랜드·그룹 이름 바꾸기
laighthouse-cli members --all
laighthouse-cli members show kim@example.com
laighthouse-cli invite kim@example.com --role 마케터
laighthouse-cli roles create 마케터 -p report.read,report.export --dry-run
laighthouse-cli reports --type daily,mtd
laighthouse-cli reports show <ID> --web    # 차트는 웹에서
laighthouse-cli upload ./sales.xlsx --wait
laighthouse-cli upload history
```

명령 이름 규칙:
- 자주 쓰는 동작은 최상위 동사: `login`, `logout`, `whoami`, `upload`, `invite`
- 동작에 딸린 이력·관리는 그 동사 아래: `upload history`, `invite list`
- 나머지는 명사이고 명사만 쳐도 목록: `brands`, `members`, `teams`, `roles`, `reports`. 단수형(`member`)과 `list`도 받습니다.
- 브랜드·멤버는 ID 대신 이름이나 이메일(일부만 적어도 됨)로, 역할과 이름을 바꿀 노드(`brands rename`)는 이름 전체로 지정할 수 있습니다.

전용 명령이 없는 엔드포인트는 `laighthouse-cli api`로 부릅니다.

```sh
laighthouse-cli api GET /api/authz/me/permissions
laighthouse-cli api POST /api/authz/teams --data '{"name":"그로스팀"}'
```

## 에이전트에서 쓸 때

- `--json`을 붙이면 모든 명령이 API 응답을 그대로 JSON으로 냅니다.
- 각 명령의 `--help`에 기능, 대응하는 API, 필요한 권한이 적혀 있습니다.
- 로그인은 `echo "$PASSWORD" | laighthouse-cli login --username me@laight.ai --password-stdin`.
- 잘못된 하위 명령이나 인자는 비슷한 명령을 제안하고 종료 코드 1로 끝납니다.
- 쓰기 명령은 묻지 않고 바로 실행합니다. `brands rename`과 `roles create`·`update`·`delete`는 `--dry-run`으로 보낼 요청을 먼저 볼 수 있습니다.
- 환경변수: `LAIGHTHOUSE_BRAND`(기본 브랜드), `LAIGHTHOUSE_CONFIG_DIR`.

## 토큰

`login`은 기본으로 브라우저를 열어 웹과 같은 화면에서 로그인합니다(디바이스 코드 플로우). Google/Microsoft로만 가입한 계정도 이 방식으로 로그인할 수 있습니다. 브라우저가 없는 곳에서는 `--no-browser`로 주소와 코드만 받아 다른 기기에서 승인합니다. 인증 서비스에 CLI 클라이언트가 아직 등록되지 않은 환경에서는 `--password`를 쓰라고 안내합니다.

토큰은 `~/.config/laighthouse/credentials.json`(소유자만 읽기)에 환경별로 저장됩니다. 만료 전에 자동 갱신하고, 갱신도 실패하면 다시 로그인하라고 안내합니다. `logout`은 서버 쪽 로그인 세션도 끝냅니다.

## 개발

```sh
make build      # bin/laighthouse-cli
make test
make gen SPEC=<openapi.json 경로>   # 백엔드 스펙에서 클라이언트 재생성
```

`v*` 태그를 푸시하면 release 워크플로가 goreleaser로 GitHub Release를 만들고, 이어서 `scripts/npm-publish.mjs`가 같은 바이너리로 npm 패키지를 올립니다. 메인 패키지 `@laight-ai/laighthouse-cli`와 OS별 패키지 6개(`@laight-ai/laighthouse-cli-<os>-<cpu>`)가 올라가며, 저장소 secret `NPM_TOKEN`이 있어야 합니다. 같은 릴리스에서 goreleaser가 [laight-ai/homebrew-tap](https://github.com/laight-ai/homebrew-tap)의 `Casks/laighthouse-cli.rb`도 고치며, 그 저장소에 쓸 수 있는 토큰을 secret `HOMEBREW_TAP_TOKEN`에 넣어 둡니다.
