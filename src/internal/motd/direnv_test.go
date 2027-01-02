package motd

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func direnvDiff(t *testing.T, values map[string]string, padded bool) string {
	t.Helper()
	// RawURLEncoding drops padding, so restore it for the padded fixture
	// (direnv emits padded base64url); the decoder trims it back off.
	for padding := 0; ; padding++ {
		next := make(map[string]string, len(values)+1)
		for key, value := range values {
			next[key] = value
		}
		if padded {
			next["PAD"] = strings.Repeat("x", padding)
		}
		data, err := json.Marshal(map[string]any{"p": map[string]string{}, "n": next})
		if err != nil {
			t.Fatal(err)
		}
		var compressed bytes.Buffer
		writer := zlib.NewWriter(&compressed)
		if _, err := writer.Write(data); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		encoded := base64.RawURLEncoding.EncodeToString(compressed.Bytes())
		encoded += strings.Repeat("=", (4-len(encoded)%4)%4)
		if !padded {
			return strings.TrimRight(encoded, "=")
		}
		if strings.HasSuffix(encoded, "=") {
			return encoded
		}
	}
}

func TestDirenvReload(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "project")
	other := filepath.Join(root, "other")
	removed := filepath.Join(root, "removed")
	for _, dir := range []string{project, other, removed} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(project, link); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(removed); err != nil {
		t.Fatal(err)
	}

	marked := func(dir string) map[string]string {
		return map[string]string{"PRELUDE_MOTD_GREETED": "4242:" + dir}
	}
	cases := []struct {
		name string
		env  map[string]string
		dir  string
		want bool
	}{
		{"in envrc without diff", map[string]string{"DIRENV_IN_ENVRC": "1"}, project, false},
		{"same directory unpadded", map[string]string{"DIRENV_IN_ENVRC": "1", "DIRENV_DIFF": direnvDiff(t, marked(project), false)}, project, true},
		{"same directory padded", map[string]string{"DIRENV_IN_ENVRC": "1", "DIRENV_DIFF": direnvDiff(t, marked(project), true)}, project, true},
		{"same directory through symlink", map[string]string{"DIRENV_IN_ENVRC": "1", "DIRENV_DIFF": direnvDiff(t, marked(link), false)}, project, true},
		{"another directory", map[string]string{"DIRENV_IN_ENVRC": "1", "DIRENV_DIFF": direnvDiff(t, marked(other), false)}, project, false},
		{"missing marker", map[string]string{"DIRENV_IN_ENVRC": "1", "DIRENV_DIFF": direnvDiff(t, map[string]string{"DIRENV_FILE": filepath.Join(project, ".envrc")}, false)}, project, false},
		{"marker without colon", map[string]string{"DIRENV_IN_ENVRC": "1", "DIRENV_DIFF": direnvDiff(t, map[string]string{"PRELUDE_MOTD_GREETED": "4242"}, false)}, project, false},
		{"marker with empty dir", map[string]string{"DIRENV_IN_ENVRC": "1", "DIRENV_DIFF": direnvDiff(t, map[string]string{"PRELUDE_MOTD_GREETED": "4242:"}, false)}, project, false},
		{"marker with empty pid", map[string]string{"DIRENV_IN_ENVRC": "1", "DIRENV_DIFF": direnvDiff(t, map[string]string{"PRELUDE_MOTD_GREETED": ":" + project}, false)}, project, false},
		{"garbage diff", map[string]string{"DIRENV_IN_ENVRC": "1", "DIRENV_DIFF": "not-a-direnv-diff"}, project, false},
		{"same directory without envrc marker", map[string]string{"DIRENV_DIFF": direnvDiff(t, marked(project), false)}, project, false},
		{"greeted directory deleted", map[string]string{"DIRENV_IN_ENVRC": "1", "DIRENV_DIFF": direnvDiff(t, marked(removed), false)}, project, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := direnvReload(func(key string) string { return tc.env[key] }, tc.dir); got != tc.want {
				t.Fatalf("direnvReload() = %v, want %v", got, tc.want)
			}
		})
	}
}
