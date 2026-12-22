package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// New-version notice. At most once a day the latest release is looked up on
// GitHub and remembered in the user's cache directory; when it is newer than
// this build, one line goes to standard error. It stays silent when standard
// error is not a terminal (pipes, scripts, the MCP server), for builds without
// a release version, and when MARBELLA_NO_UPDATE_CHECK is set.

var (
	latestURL     = "https://api.github.com/repos/wiyarmir/marbella-cli/releases/latest"
	releasesPage  = "https://github.com/wiyarmir/marbella-cli/releases/latest"
	checkInterval = 24 * time.Hour
)

type versionCache struct {
	Checked time.Time `json:"checked"`
	Latest  string    `json:"latest"`
}

// parseVersion reads "1.2.3" or "v1.2.3"; anything else (a development or
// pseudo-version) is not comparable.
func parseVersion(s string) ([3]int, bool) {
	var v [3]int
	parts := strings.Split(strings.TrimPrefix(s, "v"), ".")
	if len(parts) != 3 {
		return v, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

func newer(latest, current string) bool {
	l, ok1 := parseVersion(latest)
	c, ok2 := parseVersion(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

func fetchLatest() (string, error) {
	req, err := http.NewRequest(http.MethodGet, latestURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent())
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := (&http.Client{Timeout: 2 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var r struct {
		Tag string `json:"tag_name"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r); err != nil {
		return "", err
	}
	return strings.TrimPrefix(r.Tag, "v"), nil
}

// latestVersion returns the newest release known, asking GitHub only when the
// remembered answer is older than checkInterval. A failed lookup is remembered
// too, so being offline does not cost two seconds on every command.
func latestVersion(cacheFile string, now time.Time) string {
	var c versionCache
	if b, err := os.ReadFile(cacheFile); err == nil {
		json.Unmarshal(b, &c)
	}
	if now.Sub(c.Checked) < checkInterval {
		return c.Latest
	}
	if v, err := fetchLatest(); err == nil {
		c.Latest = v
	}
	c.Checked = now
	if b, err := json.Marshal(c); err == nil {
		os.MkdirAll(filepath.Dir(cacheFile), 0o755)
		os.WriteFile(cacheFile, b, 0o644)
	}
	return c.Latest
}

func updateNotice(cacheFile string, now time.Time) string {
	if latest := latestVersion(cacheFile, now); newer(latest, version) {
		return fmt.Sprintf("Hay una versión nueva de marbella: %s (tienes la %s). %s", latest, version, releasesPage)
	}
	return ""
}

func checkUpdate() {
	if _, ok := parseVersion(version); !ok || os.Getenv("MARBELLA_NO_UPDATE_CHECK") != "" {
		return
	}
	if st, err := os.Stderr.Stat(); err != nil || st.Mode()&os.ModeCharDevice == 0 {
		return
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return
	}
	if msg := updateNotice(filepath.Join(dir, "marbella-cli", "latest.json"), time.Now()); msg != "" {
		fmt.Fprintln(os.Stderr, "\n"+msg)
	}
}
