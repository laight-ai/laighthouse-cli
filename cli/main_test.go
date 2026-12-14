package cli_test

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/laight-ai/laighthouse-cli/cli"
)

// 패키지 밖(다른 바이너리)에서 Options로 명령을 덧붙였을 때를 확인한다.

// probeCmd는 URL을 받으면 HTTPClient의 Do를 불러 로그인 확인 경로를 탄다.
func probeCmd(env *cli.Env) *cobra.Command {
	return &cobra.Command{
		Use:   "probe [URL]",
		Short: "확장 명령 시험",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				c, err := env.HTTPClient()
				if err != nil {
					return err
				}
				req, _ := http.NewRequestWithContext(cmd.Context(), "GET", args[0], nil)
				resp, err := c.Do(req)
				if err != nil {
					return err
				}
				resp.Body.Close()
			}
			return env.Out().Table(map[string]any{"base_url": env.BaseURL()}, []string{"base_url", "json"},
				[][]string{{env.BaseURL(), fmt.Sprint(env.JSON())}})
		},
	}
}

func runMain(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	t.Setenv("LAIGHTHOUSE_ENV", "") // 셸의 값을 물려받지 않는다
	return runMainWith(t, nil, args...)
}

func runMainWith(t *testing.T, envs map[string]string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	t.Setenv("LAIGHTHOUSE_CONFIG_DIR", t.TempDir()) // 로그인하지 않은 상태
	var out, errOut bytes.Buffer
	code = cli.Main(cli.Options{
		Name:     "lh-test",
		Version:  "v9",
		Commands: []func(*cli.Env) *cobra.Command{probeCmd},
		Stdout:   &out,
		Stderr:   &errOut,
		Envs:     envs,
	}, args)
	return code, out.String(), errOut.String()
}

// 덧붙인 명령이 전역 플래그가 반영된 Env를 받고, 결과를 Options.Stdout에 쓴다.
func TestMainRunsExtensionWithEnv(t *testing.T) {
	code, out, errOut := runMain(t, "--base-url", "http://h.test", "probe")
	if code != 0 || errOut != "" {
		t.Fatalf("성공해야 하는데 code=%d stderr=%q", code, errOut)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 || strings.Join(strings.Fields(lines[1]), " ") != "http://h.test false" {
		t.Errorf("--base-url 값과 json=false가 표로 나와야 하는데:\n%s", out)
	}

	code, out, errOut = runMain(t, "--json", "--base-url", "http://h.test", "probe")
	if code != 0 || errOut != "" {
		t.Fatalf("--json도 성공해야 하는데 code=%d stderr=%q", code, errOut)
	}
	if strings.TrimSpace(out) != `{
  "base_url": "http://h.test"
}` {
		t.Errorf("--json이면 원본만 JSON으로 나와야 하는데:\n%s", out)
	}
}

// 도움말과 버전, 로그인 안내에는 Options.Name을 쓴다. 오류는 Options.Stderr로 가고 종료 코드는 1이다.
func TestMainUsesNameAndStderr(t *testing.T) {
	code, out, errOut := runMain(t, "--help")
	if code != 0 || errOut != "" {
		t.Fatalf("도움말이 성공해야 하는데 code=%d stderr=%q", code, errOut)
	}
	if !strings.Contains(out, "lh-test login") || !strings.Contains(out, "probe") || strings.Contains(out, "laighthouse-cli") {
		t.Errorf("도움말에 lh-test 이름과 probe 명령이 나와야 하는데:\n%s", out)
	}
	if code, out, errOut := runMain(t, "--version"); code != 0 || errOut != "" || strings.TrimSpace(out) != "lh-test version v9" {
		t.Errorf("버전 출력이 다릅니다: code=%d stdout=%q stderr=%q", code, out, errOut)
	}

	// 로그인하지 않았으므로 요청을 보내기 전에 실패한다. 주소는 쓰이지 않는다.
	code, out, errOut = runMain(t, "probe", "http://h.test/api/x")
	if code != 1 || out != "" {
		t.Fatalf("로그인 전에는 실패해야 하는데 code=%d stdout=%q", code, out)
	}
	if !strings.Contains(errOut, "로그인이 필요합니다") || !strings.Contains(errOut, "`lh-test login`") {
		t.Errorf("Stderr에 lh-test 로그인 안내가 나와야 하는데: %q", errOut)
	}
}

// Options.Envs가 없으면 --env가 없고 prod에만 접속한다. LAIGHTHOUSE_ENV가 다른 환경을 가리키면 prod로 넘어가지 않고
// 실패한다. --base-url은 도움말에 숨긴다.
func TestMainWithoutEnvsAlwaysProd(t *testing.T) {
	t.Setenv("LAIGHTHOUSE_ENV", "")
	code, out, errOut := runMainWith(t, nil, "--json", "probe")
	if code != 0 || !strings.Contains(out, `"https://app.laight.ai"`) {
		t.Fatalf("prod 주소여야 하는데 code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	if code, _, errOut := runMainWith(t, nil, "--env", "dev", "probe"); code != 1 || !strings.Contains(errOut, "unknown flag: --env") {
		t.Errorf("--env는 없는 플래그여야 하는데 code=%d stderr=%q", code, errOut)
	}
	_, out, _ = runMainWith(t, nil, "--help")
	if strings.Contains(out, "--env") || strings.Contains(out, "--base-url") {
		t.Errorf("도움말에 --env와 --base-url이 없어야 하는데:\n%s", out)
	}
	t.Setenv("LAIGHTHOUSE_ENV", "dev")
	if code, out, errOut := runMainWith(t, nil, "probe"); code != 1 || out != "" || !strings.Contains(errOut, `알 수 없는 환경 "dev" (prod)`) {
		t.Errorf("LAIGHTHOUSE_ENV=dev면 prod로 가지 않고 실패해야 하는데 code=%d stdout=%q stderr=%q", code, out, errOut)
	}
}

// Options.Envs를 주면 --env나 LAIGHTHOUSE_ENV로 그 환경에 접속하고, 기본은 prod다.
func TestMainWithEnvs(t *testing.T) {
	envs := map[string]string{"dev": "http://dev.test"}
	t.Setenv("LAIGHTHOUSE_ENV", "")
	if code, out, errOut := runMainWith(t, envs, "--json", "probe"); code != 0 || !strings.Contains(out, `"https://app.laight.ai"`) {
		t.Errorf("기본은 prod여야 하는데 code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	if code, out, errOut := runMainWith(t, envs, "--env", "dev", "--json", "probe"); code != 0 || !strings.Contains(out, `"http://dev.test"`) {
		t.Errorf("--env dev면 dev 주소여야 하는데 code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	if code, _, errOut := runMainWith(t, envs, "--env", "stage", "probe"); code != 1 || !strings.Contains(errOut, `알 수 없는 환경 "stage" (dev|prod)`) {
		t.Errorf("없는 환경은 오류여야 하는데 code=%d stderr=%q", code, errOut)
	}
	if _, out, _ := runMainWith(t, envs, "--help"); !strings.Contains(out, "접속 환경 (dev|prod)") {
		t.Errorf("도움말에 --env가 나와야 하는데:\n%s", out)
	}
	t.Setenv("LAIGHTHOUSE_ENV", "dev")
	if code, out, errOut := runMainWith(t, envs, "--json", "probe"); code != 0 || !strings.Contains(out, `"http://dev.test"`) {
		t.Errorf("LAIGHTHOUSE_ENV=dev면 dev 주소여야 하는데 code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	// Envs에 prod를 주면 그 주소로 바꾸고, 도움말에 prod를 두 번 적지 않는다.
	t.Setenv("LAIGHTHOUSE_ENV", "")
	envs["prod"] = "http://prod.test"
	if code, out, errOut := runMainWith(t, envs, "--json", "probe"); code != 0 || !strings.Contains(out, `"http://prod.test"`) {
		t.Errorf("Envs의 prod 주소여야 하는데 code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	if _, out, _ := runMainWith(t, envs, "--help"); !strings.Contains(out, "접속 환경 (dev|prod)") {
		t.Errorf("도움말에 prod가 한 번만 나와야 하는데:\n%s", out)
	}
}
