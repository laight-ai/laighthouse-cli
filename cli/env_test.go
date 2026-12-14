package cli

import (
	"os"
	"testing"
)

// 셸의 LAIGHTHOUSE_ENV를 물려받으면 테스트가 prod 말고 다른 환경을 찾다 실패하므로 지우고 시작한다.
func TestMain(m *testing.M) {
	os.Unsetenv("LAIGHTHOUSE_ENV")
	os.Exit(m.Run())
}
