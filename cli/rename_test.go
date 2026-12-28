package cli

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func renameBodies(t *testing.T, f *fakeBackend, id string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, r := range f.seen("PATCH", "/api/authz/resources/"+id) {
		var body map[string]any
		if err := json.Unmarshal(r.body, &body); err != nil {
			t.Fatal(err)
		}
		out = append(out, body)
	}
	return out
}

// 결과에는 서버가 저장한 이름(앞뒤 공백을 뗀 것)을 쓴다. --approver가 없으면 approval을 보내지 않는다.
func TestBrandsRename(t *testing.T) {
	f := setup(t)
	out, err := run(t, f, "brands", "rename", "브랜드A", " 새 이름 ")
	if err != nil || out != "이름을 바꿨습니다: 브랜드A → 새 이름 (ID b1)\n" {
		t.Fatalf("서버가 돌려준 이름을 보여야 하는데 %q %v", out, err)
	}
	if got, want := renameBodies(t, f, "b1"), []map[string]any{{"name": " 새 이름 "}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("본문이 %v여야 하는데 %v", want, got)
	}
	// 보관된 노드도 ID로는 바꿀 수 있다.
	if _, err := run(t, f, "brands", "rename", "b9", "새 이름"); err != nil || len(renameBodies(t, f, "b9")) != 1 {
		t.Fatalf("보관된 노드를 ID로 바꿀 수 있어야 하는데 %v", err)
	}
}

// 엉뚱한 노드를 바꾸지 않게, 하나로 정해지지 않거나 바꿀 수 없는 노드면 요청을 보내지 않는다.
func TestBrandsRenameRejectsBeforeRequest(t *testing.T) {
	f := setup(t)
	for _, tc := range []struct{ node, name, want string }{
		{"브랜드", "새 이름", "이름 전체"},      // 브랜드A의 일부
		{"옛 브랜드", "새 이름", "이름 전체"},    // 보관된 노드의 이름
		{"기타", "새 이름", "ID로 지정하세요"},   // 같은 이름의 노드 e1, e2
		{"g1", "새 이름", "조직 이름"},       // 트리 맨 위 노드
		{"b1", "  ", "새 이름이 비어 있습니다"}, // 공백뿐인 이름
	} {
		_, err := run(t, f, "brands", "rename", tc.node, tc.name)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("rename %q %q: %q가 든 오류를 기대했는데 %v", tc.node, tc.name, tc.want, err)
		}
	}
	if n := len(f.seen("PATCH", "/")); n != 0 {
		t.Fatalf("요청을 보내지 않아야 하는데 %d번 보냄", n)
	}
}

func TestBrandsRenameDryRun(t *testing.T) {
	f := setup(t)
	out, err := run(t, f, "--json", "brands", "rename", "브랜드A", "새 이름", "--approver", "lee@x.com", "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	want := map[string]any{"method": "PATCH", "path": "/api/authz/resources/b1",
		"body": map[string]any{"name": "새 이름", "approval": map[string]any{"approver_uids": []any{"u2"}}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("보낼 요청이 %v여야 하는데 %v", want, got)
	}
	if n := len(f.seen("PATCH", "/")); n != 0 {
		t.Fatalf("--dry-run은 요청을 보내지 않아야 하는데 %d번 보냄", n)
	}
}

// 결재 대기(202)면 아직 바뀌지 않았다고 알리고, 저장된 기본 브랜드의 이름도 그대로 둔다.
func TestBrandsRenamePendingApproval(t *testing.T) {
	f := setup(t)
	f.renamePending = true
	if _, err := run(t, f, "brands", "use", "브랜드A"); err != nil {
		t.Fatal(err)
	}
	out, err := run(t, f, "brands", "rename", "브랜드A", "새 이름")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"결재 대기", "아직 그대로", "ap1", "결재자에게 새 이름을"} {
		if !strings.Contains(out, want) {
			t.Errorf("출력에 %q가 없습니다:\n%s", want, out)
		}
	}
	if out, err := run(t, f, "brands", "use"); err != nil || out != "브랜드A [b1]\n" {
		t.Fatalf("기본 브랜드의 이름은 그대로여야 하는데 %q %v", out, err)
	}
	if out, err := run(t, f, "--json", "brands", "rename", "브랜드A", "새 이름"); err != nil || !strings.Contains(out, `"approval_request_id": "ap1"`) {
		t.Fatalf("--json은 결재 요청을 내야 하는데 %q %v", out, err)
	}
}

func TestBrandsRenameApproverRequired(t *testing.T) {
	f := setup(t)
	f.needApprover = true
	_, err := run(t, f, "brands", "rename", "브랜드A", "새 이름")
	if err == nil || !strings.Contains(err.Error(), "lee@x.com") || !strings.Contains(err.Error(), "--approver") {
		t.Fatalf("후보와 --approver 안내를 기대했는데 %v", err)
	}
	if _, err := run(t, f, "brands", "rename", "브랜드A", "새 이름", "--approver", "lee@x.com"); err != nil {
		t.Fatal(err)
	}
}

// 기본 브랜드의 이름을 바꾸면 저장된 이름도 바뀐다. 다른 노드나 다른 scope의 기본 브랜드는 그대로다.
func TestBrandsRenameUpdatesDefaultBrandName(t *testing.T) {
	f := setup(t)
	if _, err := run(t, f, "brands", "use", "브랜드A"); err != nil {
		t.Fatal(err)
	}
	if _, err := runScoped(t, f, "t9", "brands", "use", "브랜드A"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, f, "brands", "rename", "e1", "다른 이름"); err != nil {
		t.Fatal(err)
	}
	if out, err := run(t, f, "brands", "use"); err != nil || out != "브랜드A [b1]\n" {
		t.Fatalf("다른 노드를 바꿨으면 그대로여야 하는데 %q %v", out, err)
	}
	if _, err := runScoped(t, f, "t9", "brands", "rename", "b1", "새 이름"); err != nil {
		t.Fatal(err)
	}
	if out, err := runScoped(t, f, "t9", "brands", "use"); err != nil || out != "새 이름 [b1]\n" {
		t.Fatalf("저장된 이름도 바뀌어야 하는데 %q %v", out, err)
	}
	if out, err := run(t, f, "brands", "use"); err != nil || out != "브랜드A [b1]\n" {
		t.Fatalf("다른 scope의 기본 브랜드는 그대로여야 하는데 %q %v", out, err)
	}
}
