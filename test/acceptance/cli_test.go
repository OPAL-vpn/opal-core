package acceptance_test

import (
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	got := run(t, "version")

	want := result{stdout: "opal 1.2.3 (commit abc1234, go1.27.5)\n", code: 0}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestNoArgsPrintsHelp(t *testing.T) {
	got := run(t)

	if got.code != 0 || !strings.Contains(got.stdout, "Usage:") {
		t.Fatalf("want code 0 and usage on stdout, got %+v", got)
	}
}

func TestHelp(t *testing.T) {
	for _, arg := range []string{"help", "--help"} {
		t.Run(arg, func(t *testing.T) {
			got := run(t, arg)

			if got.code != 0 || !strings.Contains(got.stdout, "Usage:") {
				t.Fatalf("want code 0 and usage on stdout, got %+v", got)
			}
		})
	}
}

func TestUnknownCommand(t *testing.T) {
	got := run(t, "nope")

	want := result{stderr: "error: unknown command \"nope\" for \"opal\"\n", code: 2}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestUnknownFlag(t *testing.T) {
	got := run(t, "version", "--nope")

	if got.code != 2 || !strings.HasPrefix(got.stderr, "error: ") {
		t.Fatalf("want code 2 and an error on stderr, got %+v", got)
	}
}

func TestCompletions(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		t.Run(shell, func(t *testing.T) {
			got := run(t, "completions", shell)

			if got.code != 0 || !strings.Contains(got.stdout, "opal") {
				t.Fatalf("want code 0 and a script naming the program, got code %d, stderr %q", got.code, got.stderr)
			}
		})
	}
}

func TestCompletionsUnsupportedShell(t *testing.T) {
	got := run(t, "completions", "tcsh")

	want := result{stderr: "error: unsupported shell \"tcsh\" (want bash, zsh or fish)\n", code: 2}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestNoDefaultCompletionCommand(t *testing.T) {
	got := run(t, "completion", "bash")

	if got.code != 2 {
		t.Fatalf("want code 2, got %+v", got)
	}
}
