//go:build gates

package gatetest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fakeGH stands in for the GitHub CLI: it records every call and its request
// body, answers the ruleset lookup with GH_RULESET_ID and fails the call whose
// arguments contain GH_FAIL_ON.
const fakeGH = `#!/usr/bin/env bash
{
	printf 'CALL %s\n' "$*"
	case " $* " in *" --input - "*) cat; echo ;; esac
} >>"$GH_LOG"
case "$*" in *"/rulesets --jq"*) printf '%s' "${GH_RULESET_ID:-}" ;; esac
if [ -n "${GH_FAIL_ON:-}" ]; then
	case "$*" in *"$GH_FAIL_ON"*) echo "gh: refused" >&2; exit 1 ;; esac
fi
`

type ghCall struct {
	args string
	body string
}

type settingsRun struct {
	stdout, stderr string
	code           int
	calls          []ghCall
}

// runSettings runs the settings script against the fake GitHub CLI.
func runSettings(t *testing.T, env []string, args ...string) settingsRun {
	t.Helper()

	bin, log := t.TempDir(), filepath.Join(t.TempDir(), "gh.log")
	writeFile(t, filepath.Join(bin, "gh"), fakeGH, 0o755)

	env = append(env, "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "GH_LOG="+log)
	script := filepath.Join(repoRoot(t), "scripts", "repo-settings.sh")
	stdout, stderr, code := runEnv(t, t.TempDir(), env, script, args...)

	run := settingsRun{stdout: stdout, stderr: stderr, code: code}

	data, err := os.ReadFile(log)
	if err != nil {
		return run // the GitHub CLI was never called
	}
	for _, chunk := range strings.Split(string(data), "CALL ")[1:] {
		args, body, _ := strings.Cut(chunk, "\n")
		run.calls = append(run.calls, ghCall{args: args, body: strings.TrimSpace(body)})
	}

	return run
}

// requests returns "METHOD path" for every call, in order.
func (r settingsRun) requests() []string {
	var out []string
	for _, call := range r.calls {
		fields := strings.Fields(call.args) // api -X METHOD path ...
		if len(fields) >= 4 && fields[0] == "api" && fields[1] == "-X" {
			out = append(out, fields[2]+" "+fields[3])
		}
	}

	return out
}

// body returns the decoded JSON body of the first call matching request.
func (r settingsRun) body(t *testing.T, request string) map[string]any {
	t.Helper()

	for i, got := range r.requests() {
		if got != request {
			continue
		}

		var decoded map[string]any
		if err := json.Unmarshal([]byte(r.calls[i].body), &decoded); err != nil {
			t.Fatalf("%s: the body is not JSON: %v\n%s", request, err, r.calls[i].body)
		}

		return decoded
	}

	t.Fatalf("no call %q among %v", request, r.requests())

	return nil
}

func TestSettingsCallsAllSteps(t *testing.T) {
	run := runSettings(t, nil, "acme/widget")
	if run.code != 0 {
		t.Fatalf("want code 0, got %d: %s", run.code, run.stderr)
	}

	wantRequests := []string{
		"PATCH repos/acme/widget",
		"PATCH repos/acme/widget",
		"GET repos/acme/widget/rulesets",
		"POST repos/acme/widget/rulesets",
		"PUT repos/acme/widget/actions/permissions/workflow",
		"PUT repos/acme/widget/actions/permissions",
		"PUT repos/acme/widget/actions/permissions/selected-actions",
		"PUT repos/acme/widget/actions/permissions/fork-pr-contributor-approval",
		"PUT repos/acme/widget/private-vulnerability-reporting",
	}
	if got := run.requests(); !slices.Equal(got, wantRequests) {
		t.Errorf("requests:\n got %v\nwant %v", got, wantRequests)
	}

	wantSteps := "step: repository\nstep: secret-scanning\nstep: ruleset\nstep: actions-token\n" +
		"step: actions-allowed\nstep: fork-approval\nstep: vulnerability-reporting\n"
	if run.stdout != wantSteps {
		t.Errorf("steps:\n got %q\nwant %q", run.stdout, wantSteps)
	}
}

func TestSettingsRepositoryBody(t *testing.T) {
	body := runSettings(t, nil, "acme/widget").body(t, "PATCH repos/acme/widget")

	want := map[string]any{
		"default_branch": "master", "allow_squash_merge": true, "allow_rebase_merge": true,
		"allow_merge_commit": false, "allow_auto_merge": false, "delete_branch_on_merge": true,
		"has_wiki": false, "has_projects": false,
	}
	for key, value := range want {
		if body[key] != value {
			t.Errorf("%s: got %v, want %v", key, body[key], value)
		}
	}
}

func TestSettingsRulesetBody(t *testing.T) {
	body := runSettings(t, nil, "acme/widget").body(t, "POST repos/acme/widget/rulesets")

	// Compare as JSON text: the shape is nested and every field matters.
	got, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}

	for _, part := range []string{
		`"name":"master"`, `"enforcement":"active"`, `"include":["~DEFAULT_BRANCH"]`,
		`{"actor_id":5,"actor_type":"RepositoryRole","bypass_mode":"pull_request"}`,
		`{"type":"deletion"}`, `{"type":"non_fast_forward"}`, `{"type":"required_linear_history"}`,
		`"required_approving_review_count":1`, `"require_code_owner_review":true`,
		`"allowed_merge_methods":["squash","rebase"]`,
		`"required_status_checks":[{"context":"check","integration_id":15368}]`,
		`"strict_required_status_checks_policy":true`, `"require_last_push_approval":true`,
	} {
		if !strings.Contains(string(got), part) {
			t.Errorf("the ruleset lacks %s:\n%s", part, got)
		}
	}
}

func TestSettingsTemplateFlag(t *testing.T) {
	with := runSettings(t, nil, "acme/widget", "--template").body(t, "PATCH repos/acme/widget")
	if with["is_template"] != true {
		t.Errorf("with --template: want is_template true, got %v", with["is_template"])
	}

	without := runSettings(t, nil, "acme/widget").body(t, "PATCH repos/acme/widget")
	if _, sent := without["is_template"]; sent {
		t.Errorf("without --template: is_template must not be sent, got %v", without["is_template"])
	}
}

func TestSettingsUpdatesExistingRuleset(t *testing.T) {
	requests := runSettings(t, []string{"GH_RULESET_ID=7"}, "acme/widget").requests()

	if !slices.Contains(requests, "PUT repos/acme/widget/rulesets/7") {
		t.Errorf("want the existing ruleset updated, got %v", requests)
	}
	if slices.Contains(requests, "POST repos/acme/widget/rulesets") {
		t.Errorf("a second ruleset must not be created, got %v", requests)
	}
}

func TestSettingsStopsOnFailure(t *testing.T) {
	run := runSettings(t, []string{"GH_FAIL_ON=-X POST repos/acme/widget/rulesets"}, "acme/widget")

	if run.code != 1 || !strings.Contains(run.stderr, `error: step "ruleset" failed`) {
		t.Errorf("want code 1 and the failed step named, got %d: %s", run.code, run.stderr)
	}
	for _, request := range run.requests() {
		if strings.Contains(request, "/actions/") || strings.Contains(request, "vulnerability") {
			t.Errorf("no step may run after a failed one, got %s", request)
		}
	}
}

func TestSettingsRejectsBadArguments(t *testing.T) {
	cases := map[string][]string{
		"not a repository name": {"not-a-repo"},
		"unknown flag":          {"acme/widget", "--nope"},
		"no arguments":          {},
	}

	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			run := runSettings(t, nil, args...)
			if run.code != 2 || !strings.HasPrefix(run.stderr, "error: ") {
				t.Errorf("want code 2 and an error, got %d: %q", run.code, run.stderr)
			}
			if len(run.calls) != 0 {
				t.Errorf("GitHub must not be called, got %v", run.requests())
			}
		})
	}
}
