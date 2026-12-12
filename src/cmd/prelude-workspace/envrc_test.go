package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEnvrcLaunchPrintsNixDevelopHintInsteadOfBlocking(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "prelude-workspace")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if output, err := exec.CommandContext(ctx, "go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build prelude-workspace binary: %v (context: %v)\n%s", err, ctx.Err(), output)
	}

	runCtx, runCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer runCancel()
	cmd := exec.CommandContext(runCtx, binary)
	cmd.Env = append(os.Environ(), "DIRENV_IN_ENVRC=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("envrc launch must exit 0 so the rest of .envrc loads: %v\n%s", err, stderr.String())
	}
	if !strings.Contains(stderr.String(), "nix develop") {
		t.Fatalf("envrc notice should point to nix develop, got:\n%s", stderr.String())
	}
}
