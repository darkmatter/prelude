package motd

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/json"
	"io"
	"os"
	"strings"
)

func direnvReload(getenv func(string) string, dir string) bool {
	if getenv("DIRENV_IN_ENVRC") == "" {
		return false
	}
	previous, ok := previousDirenvLoad(getenv("DIRENV_DIFF"))
	// direnv also records blocked and failed loads, which never export the marker.
	if !ok {
		return false
	}
	pid, greetedDir, found := strings.Cut(previous["PRELUDE_MOTD_GREETED"], ":")
	if !found || pid == "" || greetedDir == "" {
		return false
	}
	return sameDirectory(greetedDir, dir)
}

func previousDirenvLoad(diff string) (map[string]string, bool) {
	compressed, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(strings.TrimSpace(diff), "="))
	if err != nil {
		return nil, false
	}
	reader, err := zlib.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, false
	}
	defer reader.Close()
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, false
	}
	var load struct {
		New map[string]string `json:"n"`
	}
	if err := json.Unmarshal(data, &load); err != nil || load.New == nil {
		return nil, false
	}
	return load.New, true
}

func sameDirectory(a, b string) bool {
	first, err := os.Stat(a)
	if err != nil || !first.IsDir() {
		return false
	}
	second, err := os.Stat(b)
	return err == nil && os.SameFile(first, second)
}
