package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/laight-ai/laighthouse-cli/internal/api"
	"github.com/laight-ai/laighthouse-cli/internal/config"
)

func newBrandsCmd(g *Env) *cobra.Command {
	return NounCmd(func() *cobra.Command { return newBrandsListCmd(g) },
		"brands", []string{"brand"},
		"브랜드 목록, 기본 브랜드 지정, 조직 트리, 이름 바꾸기",
		`내 계정이 접근할 수 있는 브랜드(광고주)를 봅니다. 웹의 브랜드 선택과 같은 목록입니다.
GET /api/resources

보고서·업로드 명령은 브랜드가 필요합니다. '`+binName+` brands use <이름>'으로 기본 브랜드를
정해 두면 매번 --brand를 붙이지 않아도 됩니다. 목록의 * 표시가 기본 브랜드입니다.`,
		newBrandsUseCmd(g), newBrandsTreeCmd(g), newBrandsAccessCmd(g), newBrandsRenameCmd(g))
}

func newBrandsListCmd(g *Env) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "브랜드 목록",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := g.apiClient()
			if err != nil {
				return err
			}
			resp, err := c.ListBrandWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if err := CheckStatus(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			current, _ := cfg.DefaultBrandIn(g.scopeName(), g.env)
			rows := make([][]string, 0, len(*resp.JSON200))
			for _, b := range *resp.JSON200 {
				feats := make([]string, 0, len(b.EnabledFeatures))
				for _, f := range b.EnabledFeatures {
					// Feature는 Entitlement·MenuFlag의 anyOf라 원시 JSON 문자열을 풀어 키를 얻는다.
					raw, err := f.MarshalJSON()
					if err != nil {
						return err
					}
					var key string
					if err := json.Unmarshal(raw, &key); err != nil {
						return fmt.Errorf("브랜드 %s의 기능 값 %s를 읽지 못했습니다: %w", b.Uid, raw, err)
					}
					feats = append(feats, key)
				}
				mark := ""
				if b.Uid == current.ID {
					mark = "*"
				}
				rows = append(rows, []string{mark, b.Uid, b.Name, string(b.BrandType), string(b.Country), strings.Join(feats, ",")})
			}
			return g.out.Table(resp.JSON200, []string{"", "ID", "이름", "유형", "국가", "기능"}, rows)
		},
	}
}

func newBrandsUseCmd(g *Env) *cobra.Command {
	return &cobra.Command{
		Use:   "use [이름|ID]",
		Short: "기본 브랜드 지정 (인자 없이 치면 현재 값 표시)",
		Long: `보고서·업로드 명령이 --brand 없이 쓸 기본 브랜드를 정합니다. 환경마다 따로 저장됩니다.
조직을 바꿔 실행하는 확장 명령에서는 그 조직(scope)마다 따로 저장됩니다.
이름은 일부만 적어도 하나로 정해지면 됩니다. 인자 없이 치면 지금 기본 브랜드를 보여 줍니다.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if len(args) == 0 {
				b, ok := cfg.DefaultBrandIn(g.scopeName(), g.env)
				if g.json {
					if !ok {
						return g.out.JSONValue(nil)
					}
					return g.out.JSONValue(b)
				}
				if !ok {
					fmt.Fprintf(w, "%s에 기본 브랜드가 없습니다. '"+binName+" brands use <이름>'으로 정하세요.\n", g.brandSlot())
					return nil
				}
				fmt.Fprintf(w, "%s [%s]\n", b.Name, b.ID)
				return nil
			}

			c, err := g.apiClient()
			if err != nil {
				return err
			}
			b, err := findBrand(cmd.Context(), c, args[0])
			if err != nil {
				return err
			}
			chosen := config.Brand{ID: b.Uid, Name: b.Name}
			cfg.SetDefaultBrandIn(g.scopeName(), g.env, chosen)
			if err := cfg.Save(); err != nil {
				return err
			}
			if g.json {
				return g.out.JSONValue(chosen)
			}
			fmt.Fprintf(w, "%s의 기본 브랜드를 %s [%s](으)로 정했습니다.\n", g.brandSlot(), b.Name, b.Uid)
			return nil
		},
	}
}

func newBrandsTreeCmd(g *Env) *cobra.Command {
	var showArchived bool
	cmd := &cobra.Command{
		Use:   "tree",
		Short: "조직의 브랜드 트리 (GET /api/authz/resources)",
		Long: `조직의 리소스 트리를 들여쓰기로 보여 줍니다. 웹의 "광고주" 화면과 같습니다.
브랜드는 데이터(마트)를 직접 가진 노드로, 'brands' 목록에 나오는 노드입니다. 트리의 깊이와는 상관이 없어서
잎 노드가 아닐 수도 있고 잎 노드라고 다 브랜드인 것도 아닙니다. 레벨 이름(예: 그룹 > 사업부 > 브랜드)은 조직마다 다릅니다.`,
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := g.apiClient()
			if err != nil {
				return err
			}
			resp, err := c.ListResourcesWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if err := CheckStatus(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			if g.json {
				return g.out.JSONValue(resp.JSON200)
			}
			out := resp.JSON200
			w := cmd.OutOrStdout()
			if len(out.Levels) > 0 {
				names := make([]string, 0, len(out.Levels))
				for _, l := range out.Levels {
					names = append(names, l.Name)
				}
				fmt.Fprintf(w, "레벨: %s\n", strings.Join(names, " > "))
			}
			children := map[string][]api.ResourceOutput{}
			for _, r := range out.Items {
				if !showArchived && r.Status == api.ResourceStatusArchived {
					continue
				}
				children[Deref(r.ParentId)] = append(children[Deref(r.ParentId)], r)
			}
			var walk func(parent string, indent string)
			walk = func(parent string, indent string) {
				for _, r := range children[parent] {
					mark := ""
					if r.Status == api.ResourceStatusArchived {
						mark = " (보관됨)"
					}
					fmt.Fprintf(w, "%s%s  [%s]%s\n", indent, r.Name, r.Id, mark)
					walk(r.Id, indent+"  ")
				}
			}
			walk("", "")
			return nil
		},
	}
	cmd.Flags().BoolVar(&showArchived, "archived", false, "보관된 노드도 표시")
	return cmd
}

func newBrandsAccessCmd(g *Env) *cobra.Command {
	var cf CursorFlags
	cmd := &cobra.Command{
		Use:   "access [이름|ID]",
		Short: "브랜드에 접근할 수 있는 사람과 팀",
		Long: `브랜드(또는 'brands tree'의 그룹 노드)에 닿는 역할 부여를 봅니다. 조직 전체에 준 역할,
그 노드에 준 역할, 위 노드에 준 역할이 모두 나옵니다. 정지된 멤버와 기한이 지난 역할 부여는 빠집니다.
인자가 없으면 --brand와 같은 순서(LAIGHTHOUSE_BRAND, 'brands use'로 정한 기본 브랜드)로 정합니다.
이름으로 고를 때 보관된 노드는 빠지고, 같은 이름이 여럿이면 ID로 지정해야 합니다.
대상·역할·범위는 이름으로 보여 주며, 내 권한 범위의 멤버 목록에 없는 대상은 UID로 나옵니다.
GET /api/authz/resources/{resource_id}/access
필요 권한: member.read`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := g.apiClient()
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			// 트리는 이름으로 노드를 고를 때와 표의 범위 칸에만 쓴다.
			var tree []api.ResourceOutput
			fetchTree := func() error {
				resp, err := c.ListResourcesWithResponse(ctx)
				if err != nil {
					return err
				}
				if err := CheckStatus(resp.HTTPResponse, resp.Body); err != nil {
					return err
				}
				tree = resp.JSON200.Items
				return nil
			}
			var nodeID string
			if len(args) == 1 {
				if err := fetchTree(); err != nil {
					return err
				}
				if nodeID, err = pickNode(tree, args[0]); err != nil {
					return err
				}
			} else if nodeID, err = g.brand(ctx, c, ""); err != nil {
				return err
			}

			items, next, err := Collect(cf, func(after *string, limit int) ([]api.BindingOutput, *string, error) {
				resp, err := c.ListNodeAccessWithResponse(ctx, nodeID, &api.ListNodeAccessParams{After: after, Limit: &limit})
				if err != nil {
					return nil, nil, err
				}
				if err := CheckStatus(resp.HTTPResponse, resp.Body); err != nil {
					return nil, nil, err
				}
				return resp.JSON200.Items, resp.JSON200.NextAfter, nil
			})
			if err != nil {
				return err
			}
			value := map[string]any{"items": items, "next_after": next}
			if g.json {
				return g.out.JSONValue(value)
			}

			names := map[string]string{}
			if len(items) > 0 {
				if tree == nil {
					if err := fetchTree(); err != nil {
						return err
					}
				}
				if names, err = accessNames(ctx, c, tree); err != nil {
					return err
				}
			}
			label := func(id string) string {
				if n, ok := names[id]; ok {
					return n
				}
				return id
			}
			rows := make([][]string, 0, len(items))
			for _, b := range items {
				kind := "사람"
				if b.SubjectType == api.Team {
					kind = "팀"
				}
				scope := "조직 전체"
				if b.ScopeType == api.BindingScopeTypeResource {
					scope = label(Deref(b.ScopeResourceId))
				}
				exp := ""
				if b.ExpiresAt != nil {
					exp = b.ExpiresAt.Format(time.DateOnly)
				}
				rows = append(rows, []string{label(b.SubjectId), kind, label(b.RoleId), scope, exp, b.GrantedAt.Format(time.DateOnly)})
			}
			return g.out.Table(value, []string{"대상", "구분", "역할", "범위", "만료일", "부여일"}, rows)
		},
	}
	cf.Bind(cmd)
	return cmd
}

func newBrandsRenameCmd(g *Env) *cobra.Command {
	var (
		approvers []string
		dryRun    bool
	)
	cmd := &cobra.Command{
		Use:   "rename <노드> <새 이름>",
		Short: "브랜드나 그룹의 이름 바꾸기",
		Long: `조직 트리('brands tree')에서 브랜드나 그 위 그룹 등 노드 하나의 이름을 바꿉니다.
PATCH /api/authz/resources/{resource_id}

노드는 이름 전체나 ID로 지정합니다. 같은 이름이 여럿이거나 보관된 노드면 ID를 쓰세요.
트리 맨 위 노드의 이름은 조직 이름이라 이 명령으로 바꿀 수 없습니다.
같은 이름의 노드가 이미 있어도 막지 않습니다. 새 이름의 앞뒤 공백은 서버가 뗍니다.
--brand나 LAIGHTHOUSE_BRAND에 옛 이름을 적어 둔 스크립트는 그 브랜드를 못 찾거나, 옛 이름이 들어간 다른
브랜드를 고를 수 있으니 함께 고치세요. ID를 적어 두면 이름이 바뀌어도 그대로 동작합니다.
'brands use'로 정한 기본 브랜드는 ID로 저장되어 그대로 동작합니다.

결재 정책이 걸려 있으면 결재 대기가 되고, 승인돼야 이름이 바뀝니다(--json이면 approval_request_id가 나옵니다).
승인자를 직접 골라야 하는 정책이면 --approver로 정합니다. 빠뜨리면 고를 수 있는 후보를 보여 줍니다.
확인 없이 바로 바꾸므로, 보낼 요청을 먼저 보려면 --dry-run을 붙이세요.
필요 권한: 그 노드의 level1.update, level2.update, level3.update 중 노드 깊이에 맞는 것`,
		Example: `  ` + binName + ` brands rename 브랜드A "브랜드 에이" --dry-run
  ` + binName + ` brands rename 브랜드A "브랜드 에이" --approver boss@example.com`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[1]
			if strings.TrimSpace(name) == "" {
				return errors.New("새 이름이 비어 있습니다")
			}
			ctx := cmd.Context()
			c, err := g.apiClient()
			if err != nil {
				return err
			}
			tree, err := c.ListResourcesWithResponse(ctx)
			if err != nil {
				return err
			}
			if err := CheckStatus(tree.HTTPResponse, tree.Body); err != nil {
				return err
			}
			if tree.JSON200 == nil {
				return fmt.Errorf("리소스 트리 응답을 읽지 못했습니다 (HTTP %d)", tree.StatusCode())
			}
			node, err := pickExactNode(tree.JSON200.Items, args[0])
			if err != nil {
				return err
			}
			if node.Depth == 0 {
				return fmt.Errorf("%s(%s)는 트리 맨 위 노드라 이름이 곧 조직 이름입니다. 이 명령으로는 바꿀 수 없습니다", node.Name, node.Id)
			}
			body := api.PatchResourceInput{Name: name}
			if len(approvers) > 0 {
				uids, err := resolveApprovers(ctx, c, approvers)
				if err != nil {
					return err
				}
				body.Approval = &api.ApprovalFilingInput{ApproverUids: uids}
			}
			if dryRun {
				return g.printDryRun(cmd, writeRequest{
					summary: fmt.Sprintf("이름을 바꿉니다: %s(%s) → %q", node.Name, node.Id, name),
					method:  "PATCH", path: "/api/authz/resources/" + node.Id, body: body,
				})
			}
			resp, err := c.PatchResourceWithResponse(ctx, node.Id, body)
			if err != nil {
				return err
			}
			if d := approverDesignation(resp.HTTPResponse, resp.Body); d != nil {
				return approverCandidatesError(d)
			}
			if err := CheckStatus(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if p := resp.JSON202; p != nil {
				if g.json {
					return g.out.JSONValue(p)
				}
				fmt.Fprintf(w, "결재 대기 중입니다. %s(%s)의 이름은 아직 그대로이고, 승인되면 %q(으)로 바뀝니다 (결재 요청 %s)\n"+
					"결재 화면에 새 이름이 보이지 않을 수 있으니 결재자에게 새 이름을 따로 알려 주세요.\n",
					node.Name, node.Id, name, p.ApprovalRequestId)
				return nil
			}
			if resp.JSON200 == nil {
				return fmt.Errorf("이름 변경 응답을 읽지 못했습니다 (HTTP %d)", resp.StatusCode())
			}
			// 이름은 이미 바뀌었으므로 로컬 설정을 고치지 못해도 실패로 끝내지 않는다.
			if err := g.renameDefaultBrand(node.Id, resp.JSON200.Name); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "이름은 바뀌었지만 저장된 기본 브랜드의 이름을 고치지 못했습니다: %v\n", err)
			}
			if g.json {
				return g.out.JSONValue(resp.JSON200)
			}
			fmt.Fprintf(w, "이름을 바꿨습니다: %s → %s (ID %s)\n", node.Name, resp.JSON200.Name, node.Id)
			return nil
		},
	}
	cmd.Flags().StringArrayVar(&approvers, "approver", nil, "결재 승인자 이메일 또는 UID (여러 번 지정 가능. 정책이 승인자 지정을 요구할 때)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "보낼 요청만 보여 주고 실행하지 않음")
	return cmd
}

// renameDefaultBrand는 id가 지금 기본 브랜드면 저장된 이름을 name으로 고친다. 'brands use'와 whoami가
// 서버에 묻지 않고 저장된 이름을 보여 주기 때문이다.
func (g *Env) renameDefaultBrand(id, name string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	b, ok := cfg.DefaultBrandIn(g.scopeName(), g.env)
	if !ok || b.ID != id || b.Name == name {
		return nil
	}
	cfg.SetDefaultBrandIn(g.scopeName(), g.env, config.Brand{ID: id, Name: name})
	return cfg.Save()
}

// pickNode는 ID나 이름으로 트리 노드를 고른다. ID는 보관된 노드도 받지만, 이름으로는
// 'brands tree'에 보이는 활성 노드만 고른다.
func pickNode(tree []api.ResourceOutput, q string) (string, error) {
	active := make([]api.ResourceOutput, 0, len(tree))
	for _, r := range tree {
		if r.Id == q {
			return r.Id, nil
		}
		if r.Status != api.ResourceStatusArchived {
			active = append(active, r)
		}
	}
	n, err := Pick("노드", q, active,
		func(r api.ResourceOutput) string { return r.Id },
		func(r api.ResourceOutput) string { return r.Name })
	return n.Id, err
}

// accessNames는 멤버 UID, 팀·역할·노드 ID를 사람이 읽는 이름으로 바꾸는 표를 만든다.
// 세 목록 모두 접근 목록과 같은 member.read로 열리므로 실패는 그대로 돌려준다.
// 노드 범위로 member.read를 가진 사람은 멤버 목록이 그 범위로 줄어, 목록에 없는 대상은 UID로 남는다.
func accessNames(ctx context.Context, c *api.ClientWithResponses, tree []api.ResourceOutput) (map[string]string, error) {
	all := CursorFlags{All: true, Limit: 200}
	names := map[string]string{}
	for _, r := range tree {
		names[r.Id] = r.Name
	}
	members, _, err := listMembers(ctx, c, all)
	if err != nil {
		return nil, err
	}
	for _, m := range members {
		if e := Deref(m.Email); e != "" {
			names[m.UserUid] = e
		}
	}
	teams, _, err := listTeams(ctx, c, all)
	if err != nil {
		return nil, err
	}
	for _, t := range teams {
		names[t.Id] = t.Name
	}
	roles, _, err := listRoles(ctx, c, all)
	if err != nil {
		return nil, err
	}
	for _, r := range roles {
		names[r.Id] = r.Name
	}
	return names, nil
}
