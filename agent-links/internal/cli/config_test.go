package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johnnymayodev/agents/agent-links/internal/cli"
	"github.com/johnnymayodev/agents/agent-links/internal/config"
	"github.com/johnnymayodev/agents/agent-links/internal/harness"
)

func runList(t *testing.T, home string, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := cli.RunWith(args, cli.Options{
		LookupEnv: lookupEnv(scenarioEnv(home)),
		Cwd:       home,
		Stdin:     strings.NewReader(""),
		Stdout:    &stdout,
		Stderr:    &stderr,
	})
	return code, stdout.String(), stderr.String()
}

func TestConfiguredStoreIsUsed(t *testing.T) {
	home := t.TempDir()
	store := filepath.Join(t.TempDir(), "store")
	if err := config.Save(config.Path(filepath.Join(home, ".config")), config.Config{Store: store}); err != nil {
		t.Fatal(err)
	}
	mustMkdirAll(t, filepath.Join(store, harness.SourceSkillsDirName, "git-release"))
	mustWriteFile(t, filepath.Join(store, harness.SourceSkillsDirName, "git-release", "SKILL.md"), "# git-release\n")
	mustMkdirAll(t, filepath.Join(home, ".claude", "skills"))
	mustSymlink(t, filepath.Join(store, harness.SourceSkillsDirName, "git-release"), filepath.Join(home, ".claude", "skills", "git-release"))

	code, stdout, stderr := runList(t, home, "skills", "--list")
	if code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "Shared skills: "+filepath.Join(store, harness.SourceSkillsDirName)) {
		t.Errorf("stdout does not name the configured store:\n%s", stdout)
	}
	if !strings.Contains(stdout, "git-release") || !strings.Contains(stdout, "managed") {
		t.Errorf("stdout does not show the managed link into the configured store:\n%s", stdout)
	}
}

func TestInvalidConfigFails(t *testing.T) {
	home := t.TempDir()
	path := config.Path(filepath.Join(home, ".config"))
	mustMkdirAll(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(`{"store": "relative"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	code, _, stderr := runList(t, home, "--list")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "store must be an absolute path: relative") {
		t.Errorf("stderr = %q", stderr)
	}
}
