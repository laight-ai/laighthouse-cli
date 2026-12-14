// Package cli는 laighthouse 명령 트리를 정의한다.
//
// 명령 이름은 사용자가 도움말 없이 맞힐 수 있게 짓는다.
//   - 자주 쓰는 동작은 최상위 동사: login, logout, whoami, upload, invite
//   - 동작에 딸린 이력·관리는 그 동사 아래: upload history, invite list
//   - 나머지는 명사이고 명사만 쳐도 목록: brands, members, teams, roles, reports
//
// 다른 바이너리가 이 명령 트리에 명령을 덧붙이려면 Options.Commands를 쓴다. 내보낸 함수와 타입은
// 그런 확장 명령을 위한 것이다. v0 동안에는 하위 호환을 보장하지 않는다.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/laight-ai/laighthouse-cli/internal/auth"
	"github.com/laight-ai/laighthouse-cli/internal/config"
	"github.com/laight-ai/laighthouse-cli/output"
)

// binName은 도움말과 오류 메시지에 적는 명령 이름이다. Main이 Options.Name으로 바꾼다.
var binName = "laighthouse-cli"

// Options는 Main이 만들 바이너리를 정한다.
type Options struct {
	// Name은 명령 이름이다. 비우면 laighthouse-cli.
	Name    string
	Version string
	// Commands는 루트에 덧붙일 명령을 만든다. 각 함수는 공용 상태 Env를 받는다.
	Commands []func(*Env) *cobra.Command
	// Stdout과 Stderr를 비우면 os.Stdout, os.Stderr에 쓴다. Stdout을 주면 cobra 안내(deprecated 경고 등)도
	// 그쪽으로 간다.
	Stdout io.Writer
	Stderr io.Writer
	// Flags는 루트에 전역 플래그를 덧붙인다.
	Flags func(*pflag.FlagSet)
	// Header는 로그인 세션을 거치는 API 요청(생성 클라이언트, api 명령, HTTPClient)에 붙일 헤더를 돌려준다.
	// 로그인·토큰 갱신·로그아웃 요청에는 붙지 않는다. 플래그를 읽은 뒤 명령이 API
	// 클라이언트를 만들 때 한 번 부르므로 Flags로 붙인 플래그 값을 쓸 수 있고, 그 클라이언트의 요청에는 같은
	// 헤더가 실린다. 요청에 같은 이름의 헤더가 이미 있으면(api -H) 그 값을 쓴다.
	Header func() http.Header
	// Scope는 기본 브랜드처럼 로컬에 저장하는 설정을 나눌 이름을 돌려준다. 플래그를 읽은 뒤 부르므로 Flags로
	// 붙인 플래그 값을 쓸 수 있다. 비우거나 빈 문자열을 돌려주면 지금처럼 환경마다 하나를 쓴다.
	Scope func() string
	// Envs는 prod 말고 접속할 수 있는 환경이다(이름 → 주소). 주면 --env로 고를 수 있고, 비우면 prod에만
	// 접속한다. 환경변수 LAIGHTHOUSE_ENV는 Envs와 상관없이 읽으므로, 없는 환경이면 prod로 넘어가지 않고 오류다.
	Envs map[string]string
}

// Env는 모든 명령이 공유하는 상태다. 전역 플래그 값은 명령을 실행할 때 채워진다.
type Env struct {
	envName string
	envs    map[string]string
	baseURL string
	json    bool

	env    config.Env
	out    output.Printer
	header func() http.Header
	scope  func() string
}

// BaseURL은 요청을 보낼 서비스 주소다.
func (g *Env) BaseURL() string { return g.baseURL }

// JSON은 --json을 붙였는지 알려 준다.
func (g *Env) JSON() bool { return g.json }

// Out은 --json에 맞춰 결과를 쓰는 출력기다.
func (g *Env) Out() output.Printer { return g.out }

// HTTPClient는 저장된 토큰을 붙이고, 만료되면 갱신해서 요청을 보내는 클라이언트다.
func (g *Env) HTTPClient() (interface {
	Do(*http.Request) (*http.Response, error)
}, error) {
	return g.session()
}

// Main은 명령을 실행하고 종료 코드를 돌려준다.
func Main(opts Options, args []string) int {
	if opts.Name != "" {
		binName = opts.Name
	}
	root, _ := newApp(opts)
	// SetOut(os.Stdout)을 부르면 stderr로 가던 cobra 안내까지 stdout으로 가므로, 비어 있으면 부르지 않는다.
	if opts.Stdout != nil {
		root.SetOut(opts.Stdout)
	}
	if opts.Stderr != nil {
		root.SetErr(opts.Stderr)
	}
	root.SetArgs(args)
	if err := root.ExecuteContext(context.Background()); err != nil {
		if errors.Is(err, auth.ErrNotLoggedIn) {
			err = fmt.Errorf("%w. `%s login`을 먼저 실행하세요", err, binName)
		}
		fmt.Fprintln(root.ErrOrStderr(), "오류:", err)
		return 1
	}
	return 0
}

func newRoot(version string) *cobra.Command {
	root, _ := newApp(Options{Version: version})
	return root
}

// scopeName은 Options.Scope가 정한 이름이다. 없으면 빈 문자열.
func (g *Env) scopeName() string {
	if g.scope == nil {
		return ""
	}
	return g.scope()
}

// brandSlot은 기본 브랜드를 저장하는 칸을 안내 문구용으로 적는다. 예: "prod 환경", "prod 환경(t9)".
func (g *Env) brandSlot() string {
	if s := g.scopeName(); s != "" {
		return fmt.Sprintf("%s 환경(%s)", g.env, s)
	}
	return fmt.Sprintf("%s 환경", g.env)
}

// resolveEnv는 --env와 --base-url을 읽어 접속 환경과 주소를 정한다.
func (g *Env) resolveEnv() error {
	url, ok := g.envs[g.envName]
	if !ok {
		return fmt.Errorf("알 수 없는 환경 %q (%s)", g.envName, strings.Join(g.envNames(), "|"))
	}
	g.env = config.Env(g.envName)
	if g.baseURL == "" {
		g.baseURL = url
	}
	return nil
}

// envNames는 고를 수 있는 환경 이름을 정렬해 돌려준다.
func (g *Env) envNames() []string {
	names := make([]string, 0, len(g.envs))
	for n := range g.envs {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func newApp(opts Options) (*cobra.Command, *Env) {
	envs := map[string]string{string(config.EnvProd): config.ProdURL}
	for n, u := range opts.Envs {
		envs[n] = u
	}
	g := &Env{header: opts.Header, scope: opts.Scope, envName: string(config.EnvProd), envs: envs}
	if e := os.Getenv("LAIGHTHOUSE_ENV"); e != "" {
		g.envName = e
	}

	root := &cobra.Command{
		Use:     binName,
		Short:   "laighthouse 서비스를 터미널에서 다루는 CLI",
		Version: opts.Version,
		Long: `laighthouse 서비스를 브라우저 대신 터미널에서 다룹니다.

멤버·조직 조회, 초대, 보고서 목록, 엑셀 업로드처럼 화면이 없어도 되는 기능을
제공합니다. 차트처럼 화면이 필요한 기능은 웹(https://app.laight.ai)을 쓰세요.

시작하기:
  ` + binName + ` login
  ` + binName + ` brands use <브랜드 이름>
  ` + binName + ` reports

에이전트가 쓸 때는 --json을 붙이면 모든 명령이 API 응답을 그대로 JSON으로 냅니다.
각 명령의 --help에 그 기능이 무엇인지, 어떤 권한이 필요한지 적혀 있습니다.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			if err := g.resolveEnv(); err != nil {
				return err
			}
			g.out = output.Printer{W: cmd.OutOrStdout(), JSON: g.json}
			return nil
		},
	}

	pf := root.PersistentFlags()
	if len(opts.Envs) > 0 {
		pf.StringVar(&g.envName, "env", g.envName, "접속 환경 ("+strings.Join(g.envNames(), "|")+"). 환경변수 LAIGHTHOUSE_ENV로도 지정")
	}
	pf.StringVar(&g.baseURL, "base-url", "", "서비스 주소를 직접 지정 (로컬 개발용)")
	_ = pf.MarkHidden("base-url")
	pf.BoolVar(&g.json, "json", false, "결과를 표 대신 JSON으로 출력")
	if opts.Flags != nil {
		opts.Flags(pf)
	}

	root.AddCommand(
		newLoginCmd(g),
		newLogoutCmd(g),
		newWhoamiCmd(g),
		newBrandsCmd(g),
		newMembersCmd(g),
		newInviteCmd(g),
		newTeamsCmd(g),
		newRolesCmd(g),
		newReportsCmd(g),
		newUploadCmd(g),
		newAPICmd(g),
	)
	for _, c := range opts.Commands {
		root.AddCommand(c(g))
	}
	return root, g
}
