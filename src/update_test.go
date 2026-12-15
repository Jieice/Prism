package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseChecks(t *testing.T) {
	data := []byte("test")
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	manifest := fmt.Sprintf("%s  Prism.exe\n# v2.4.10 4 bytes\n", digest)
	body := fmt.Sprintf(`{"tag_name":"v2.4.10","draft":false,"prerelease":false,"assets":[{"name":"Prism.exe","digest":"sha256:%s","size":4,"browser_download_url":"%sv2.4.10/Prism.exe"}]}`, digest, releasesURL)
	f, e := releaseAsset([]byte(body), "2.4.9")
	if e != nil || !f.matches(data) || f.matches([]byte("Test")) || f.matches(data[:3]) {
		t.Fatal(e, f)
	}
	if alt, e := checksumAsset([]byte(manifest), "2.4.10"); e != nil || alt != f {
		t.Fatal(alt, e)
	}
	if _, e := checksumAsset([]byte(manifest), "2.4.11"); e == nil {
		t.Fatal("wrong manifest")
	}
	for _, v := range []string{"2.4.10", "2.5.0", "3.0.0"} {
		if a, e := releaseAsset([]byte(body), v); e != nil || a.link != "" {
			t.Fatal(v, a, e)
		}
	}
	for _, r := range [][2]string{{"v2.4.10", "v2.4.10-beta"}, {"2.4.10", "2.4.65536"}, {"false", "true"}, {"Jieice", "other"}, {"sha256:", ""}, {"Prism.exe", "other.exe"}, {"size\":4", "size\":100000000"}} {
		if _, e := releaseAsset([]byte(strings.ReplaceAll(body, r[0], r[1])), "2.4.9"); e == nil {
			t.Fatal(r)
		}
	}
	u := updateState{visible: true, result: make(chan updateResult, 1)}
	u.hide()
	u.result <- updateResult{asset: f, data: data}
	if !u.poll() || u.data != nil || u.installed {
		t.Fatal("closed panel")
	}
}
func TestReplaceAndRollback(t *testing.T) {
	if !hasVersion(programPath, appVersion) {
		t.Skip("build.ps1 -Prepare generates Windows resources")
	}
	b, err := os.ReadFile(programPath)
	if err != nil {
		t.Fatal(err)
	}
	f := updateAsset{version: appVersion, size: len(b), digest: fmt.Sprintf("%x", sha256.Sum256(b))}
	dir := t.TempDir()
	path := filepath.Join(dir, "Prism.exe")
	if err = os.WriteFile(path, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	orig, _ := os.Stat(path)
	tried := false
	fail := func(string) error { tried = true; return errors.New("fail") }
	if f.install(path, orig, b, fail) == nil || !tried {
		t.Fatal("no rollback")
	}
	old, _ := os.ReadFile(path)
	if string(old) != "old" {
		t.Fatal("lost backup")
	}
	if e := f.install(path, orig, b, func(p string) error {
		if p != path || !hasVersion(p, appVersion) {
			return errors.New("version")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if f.install(path, orig, b, fail) == nil {
		t.Fatal("stale instance")
	}
	backups, _ := filepath.Glob(filepath.Join(dir, "Prism-backup-*", "Prism.exe"))
	if len(backups) != 1 {
		t.Fatal(backups)
	}
}
