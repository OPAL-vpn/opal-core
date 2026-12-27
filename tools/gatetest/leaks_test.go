//go:build gates

package gatetest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Forbidden values are assembled from parts so that this file itself passes
// the leak check.
var (
	publicIP    = "8.8." + "8.8"
	privateIP   = "10.20." + "30.40"
	realUUID    = "3f2b8c1e-9d4a" + "-4b7f-8a6c-5e1d2f3a4b5c"
	shareLink   = "vless:" + "//user@host:443"
	foreignHost = "node1.private-host" + ".com"
	foreignNet  = "node1.private-host" + ".net"
	foreignURL  = "https:" + "//panel.private-host" + ".com/api"
	foreignMail = "dev@private-host" + ".com"
	foreignV6   = "2a01:4f8:c0c:1234:" + ":1"
	privateKey  = "-----BEGIN OPENSSH PRIVATE" + " KEY-----\n" +
		strings.Repeat("b3BlbnNzaC1rZXktdjEAAAAABG5vbmUAAAAEbm9uZQAAAAAAAAAB\n", 4) +
		"-----END OPENSSH PRIVATE" + " KEY-----\n"
)

type leak struct {
	RuleID string
	File   string
}

// scanDir runs the leak rules over dir and returns the set of "file rule"
// pairs found, with file names relative to dir.
func scanDir(t *testing.T, dir string) map[string]bool {
	t.Helper()

	reportPath := filepath.Join(t.TempDir(), "report.json")
	_, code := runIn(t, repoRoot(t), tool(t, "gitleaks"), "dir", dir,
		"--config", filepath.Join(repoRoot(t), ".gitleaks.toml"),
		"--ignore-gitleaks-allow", "--no-banner", "--redact", "--report-format", "json", "--report-path", reportPath)
	if code != 0 && code != 1 {
		t.Fatalf("the leak check did not run (code %d)", code)
	}

	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatalf("the leak check wrote no report: %v", err)
	}

	var leaks []leak
	if err := json.Unmarshal(data, &leaks); err != nil {
		t.Fatalf("parse the report: %v\n%s", err, data)
	}

	found := map[string]bool{}
	for _, l := range leaks {
		rel, err := filepath.Rel(dir, l.File)
		if err != nil {
			rel = l.File
		}
		found[rel+" "+l.RuleID] = true
	}

	return found
}

func TestLeakRules(t *testing.T) {
	dir := t.TempDir()

	plant(t, dir, map[string]string{
		"a.go":                   "package a\n\nconst x = \"" + publicIP + "\"\n",
		"b.md":                   "server " + privateIP + "\n",
		"c.go":                   "package a\n\nconst id = \"" + realUUID + "\"\n",
		"d.txt":                  shareLink + "\n",
		"e.go":                   "package a\n\nconst u = \"" + foreignURL + "\"\n",
		"f.go":                   "package a\n\nconst h = \"" + foreignHost + ":443\"\n",
		"g.yml":                  "address: " + foreignHost + "\n",
		"h.json":                 "{\"serverName\":\"" + foreignNet + "\"}\n",
		"j.go":                   "package a\n\nconst m = \"" + foreignMail + "\"\n",
		"k.txt":                  "listen " + foreignV6 + "\n",
		"l.go":                   "package a\n\nconst u = \"http:" + "//[" + foreignV6 + "]:8080/\"\n",
		"r.md":                   "server node1.private-host" + ".ai\n",
		"t.go":                   "package a\n\nconst h = \"private-host" + ".onion\"\n",
		"u.md":                   "server node1.private-host" + ".it\n",
		"s.go":                   "package a\n\nconst h = \"db.private-host" + ".internal:5432\"\n",
		"m/Makefile":             "HOST := " + foreignHost + "\n",
		"n.ini":                  "host = " + foreignHost + "\n",
		".env.local":             "HOST=" + foreignHost + "\n",
		"x.svg":                  "<text>" + privateIP + "</text>\n",
		"vendor/a/b.go":          "package b\n\nconst x = \"" + privateIP + "\"\n",
		"docs/node_modules/x.md": "server " + privateIP + "\n",
		"p.go":                   "package a\n\nconst x = \"" + publicIP + "\" // gitleaks:allow\n",
		"q.go":                   "package a\n\nconst u = \"https:" + "//other.opal" + ".stream/x\"\n",
		"ok1.go":                 "package a\n\nvar addrs = []string{\"127.0.0.1:1080\", \"0.0.0.0\", \"192.0.2.10\", \"198.51.100.7\", \"203.0.113.9\"}\n",
		"ok2.go":                 "package a\n\nconst id = \"00000000-0000-0000-0000-000000000001\"\n",
		"ok3.go":                 "package a\n\nvar urls = []string{\"https://example.com/x\", \"https://github.com/spf13/cobra\", \"api.example.org\", \"http://127.0.0.1:1080\", \"http://localhost:8080/x\"}\n",
		"ok4.go":                 "package a\n\nimport _ \"golang.org/x/vuln\"\n\nvar _ = s.host + a.app + cfg.stream.net\n",
		"ok5.md":                 "See https://go.dev/doc and github.com/golangci/golangci-lint.\n",
		"ok6.go":                 "package a\n\nvar names = []string{\"main.go\", \"README.md\", \"v1.27.5\"}\n",
		"ok7.go":                 "package a\n\nvar addrs = []string{\"::1\", \"[::1]:8080\", \"2001:db8::1\", \"http://[::1]:8080/x\", \"x@users.noreply.github.com\", \"a@example.com\"}\n",
		"ok8.go":                 "package a\n\nvar other = []string{\"12:34:56\", \"aa:bb:cc:dd:ee:ff\", \"std::string\"}\n",
		"ok9.go":                 "package a\n\nvar api = []string{\"https://api.opal.stream/v1/auth/refresh\", \"https://t.me/example_bot?start=x\"}\n",
	})

	found := scanDir(t, dir)

	// A share link is also a URL with a foreign host: either rule may fire too.
	delete(found, "d.txt url-host")
	// An address in a URL is also an address: either rule may fire too.
	delete(found, "l.go ipv6-address")

	diffSets(t, "leak", found, map[string]bool{
		"a.go ipv4-address":                   true,
		"b.md ipv4-address":                   true,
		"c.go uuid":                           true,
		"d.txt proxy-share-link":              true,
		"e.go url-host":                       true,
		"f.go hostname-go-string":             true,
		"g.yml hostname-text":                 true,
		"h.json hostname-text":                true,
		"j.go email-address":                  true,
		"k.txt ipv6-address":                  true,
		"l.go url-host":                       true,
		"m/Makefile hostname-text":            true,
		"n.ini hostname-text":                 true,
		".env.local hostname-text":            true,
		"x.svg ipv4-address":                  true,
		"vendor/a/b.go ipv4-address":          true,
		"docs/node_modules/x.md ipv4-address": true,
		"p.go ipv4-address":                   true,
		"r.md hostname-text":                  true,
		"s.go hostname-go-string":             true,
		"t.go hostname-go-string":             true,
		"u.md hostname-text":                  true,
		"q.go url-host":                       true,
	})
}

// gitEnv keeps git in the test repositories away from the user's own
// configuration.
var gitEnv = []string{"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null"}

// git runs a git command in dir and fails the test if it fails.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()

	if _, stderr, code := runEnv(t, dir, gitEnv, "git", args...); code != 0 {
		t.Fatalf("git %v: code %d: %s", args, code, stderr)
	}
}

// leakRepo creates a repository holding the leak rules and the script, with
// one commit made by the given address.
func leakRepo(t *testing.T, email, message string) string {
	t.Helper()

	root, dir := repoRoot(t), t.TempDir()
	copyFile(t, filepath.Join(root, ".gitleaks.toml"), filepath.Join(dir, ".gitleaks.toml"))
	copyFile(t, filepath.Join(root, "scripts", "leaks.sh"), filepath.Join(dir, "scripts", "leaks.sh"))

	git(t, dir, "init", "-q", "-b", "master")
	git(t, dir, "config", "user.name", "Test")
	git(t, dir, "config", "user.email", email)
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", message)

	return dir
}

// runLeaks runs the script in dir and returns its combined output and code.
func runLeaks(t *testing.T, dir string, env ...string) (string, int) {
	t.Helper()

	env = append(env, gitEnv...)
	env = append(env, "GITLEAKS="+tool(t, "gitleaks"))
	stdout, stderr, code := runEnv(t, dir, env, filepath.Join(dir, "scripts", "leaks.sh"))

	return stdout + stderr, code
}

const noreply = "x@users.noreply.github.com"

// commitAndRemoveNotes commits a file with a leak and then removes it again.
func commitAndRemoveNotes(t *testing.T, dir string) {
	t.Helper()

	plant(t, dir, map[string]string{"notes.md": "server " + privateIP + "\n"})
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "docs: add notes")
	git(t, dir, "rm", "-q", "notes.md")
	git(t, dir, "commit", "-q", "-m", "docs: drop notes")
}

// pushToRemote publishes the commits of dir to a remote of its own.
func pushToRemote(t *testing.T, dir string) {
	t.Helper()

	remote := t.TempDir()
	git(t, remote, "init", "-q", "--bare")
	git(t, dir, "remote", "add", "origin", remote)
	git(t, dir, "push", "-q", "origin", "master")
}

func TestLeaksScript(t *testing.T) {
	cases := []struct {
		name    string
		email   string
		message string
		prepare func(t *testing.T, dir string)
		ci      string
		code    int
		want    string   // must be in the output
		wantNot []string // must not be in the output
	}{
		{name: "clean repository passes", email: noreply, message: "chore: start"},
		{
			name: "leak in the working tree", email: noreply, message: "chore: start",
			prepare: func(t *testing.T, dir string) {
				t.Helper()
				plant(t, dir, map[string]string{"notes.md": "server " + privateIP + "\n"})
			},
			code: 1, want: "found in working tree",
		},
		{
			name: "leak removed by a later commit stays in history", email: noreply, message: "chore: start",
			prepare: commitAndRemoveNotes,
			code:    1, want: "found in history", wantNot: []string{"found in working tree"},
		},
		{
			name: "leak in a commit message", email: noreply, message: "fix: talk to " + privateIP,
			code: 1, want: "found in commit messages",
		},
		{
			name: "author with a private address", email: foreignMail, message: "chore: start",
			code: 1, want: "found in author email", wantNot: []string{foreignMail},
		},
		{name: "author address is not checked in CI", email: foreignMail, message: "chore: start", ci: "true"},
		{
			name: "author address of a commit already on a remote is not checked", email: foreignMail, message: "chore: start",
			prepare: pushToRemote,
		},
		{
			name: "contributor's address in a trailer is not a leak", email: noreply,
			message: "feat: add\n\nSigned-off-by: Jane <" + foreignMail + ">",
		},
		{
			name: "private key is caught by the built-in rules", email: noreply, message: "chore: start",
			prepare: func(t *testing.T, dir string) {
				t.Helper()
				plant(t, dir, map[string]string{"key.txt": privateKey})
			},
			code: 1, want: "found in working tree",
		},
		{
			name: "an ignore file is refused", email: noreply, message: "chore: start",
			prepare: func(t *testing.T, dir string) {
				t.Helper()
				plant(t, dir, map[string]string{"notes.md": "server " + privateIP + "\n", ".gitleaksignore": "notes.md:ipv4-address:1\n"})
			},
			code: 2, want: ".gitleaksignore",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := leakRepo(t, c.email, c.message)
			if c.prepare != nil {
				c.prepare(t, dir)
			}

			out, code := runLeaks(t, dir, "CI="+c.ci)
			if code != c.code || !strings.Contains(out, c.want) {
				t.Fatalf("want code %d and %q in the output, got code %d:\n%s", c.code, c.want, code, out)
			}
			for _, bad := range c.wantNot {
				if strings.Contains(out, bad) {
					t.Fatalf("the output must not contain %q:\n%s", bad, out)
				}
			}
		})
	}
}
