package conffile

import (
	"crypto/md5"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func md5Hex(contents string) string {
	sum := md5.Sum([]byte(contents))
	return hex.EncodeToString(sum[:])
}

func md5sumsLine(contents, unitPath string) string {
	return md5Hex(contents) + "  " + strings.TrimPrefix(unitPath, "/") + "\n"
}

func TestCheckUnitMatch(t *testing.T) {
	dir := t.TempDir()
	unit := filepath.Join(dir, "etc", "systemd", "system", "do-agent.service")
	body := "[Unit]\nDescription=test\n"
	writeFile(t, unit, body)

	md5sums := filepath.Join(dir, "var", "lib", "dpkg", "info", "do-agent.md5sums")
	writeFile(t, md5sums, md5sumsLine(body, unit))

	got := CheckUnit(unit, md5sums)
	if got.Status != StatusMatch {
		t.Fatalf("status = %v, want StatusMatch (err=%v)", got.Status, got.Err)
	}
	if got.Err != nil {
		t.Fatalf("unexpected err: %v", got.Err)
	}
}

func TestCheckUnitMismatch(t *testing.T) {
	dir := t.TempDir()
	unit := filepath.Join(dir, "etc", "systemd", "system", "do-agent.service")
	writeFile(t, unit, "[Unit]\nDescription=tampered\nExecStartPre=/bin/evil\n")

	md5sums := filepath.Join(dir, "var", "lib", "dpkg", "info", "do-agent.md5sums")
	packaged := "[Unit]\nDescription=packaged\n"
	writeFile(t, md5sums, md5sumsLine(packaged, unit))

	got := CheckUnit(unit, md5sums)
	if got.Status != StatusMismatch {
		t.Fatalf("status = %v, want StatusMismatch (err=%v)", got.Status, got.Err)
	}
}

func TestCheckUnitUnsupportedMissingMD5Sums(t *testing.T) {
	dir := t.TempDir()
	unit := filepath.Join(dir, "etc", "systemd", "system", "do-agent.service")
	writeFile(t, unit, "[Unit]\nDescription=test\n")

	got := CheckUnit(unit, filepath.Join(dir, "missing.md5sums"))
	if got.Status != StatusUnsupported {
		t.Fatalf("status = %v, want StatusUnsupported", got.Status)
	}
	if got.Err != nil {
		t.Fatalf("missing md5sums should not be an error, got %v", got.Err)
	}
}

func TestCheckUnitNoEntryWhenUnitNotListed(t *testing.T) {
	dir := t.TempDir()
	unit := filepath.Join(dir, "etc", "systemd", "system", "do-agent.service")
	writeFile(t, unit, "[Unit]\nDescription=test\n")

	md5sums := filepath.Join(dir, "do-agent.md5sums")
	writeFile(t, md5sums, md5Hex("other")+"  opt/digitalocean/bin/do-agent\n")

	got := CheckUnit(unit, md5sums)
	if got.Status != StatusNoEntry {
		t.Fatalf("status = %v, want StatusNoEntry", got.Status)
	}
	if got.Err != nil {
		t.Fatalf("unit not listed should not be an error, got %v", got.Err)
	}
}

func TestCheckUnitAbsolutePathInMD5Sums(t *testing.T) {
	dir := t.TempDir()
	unit := filepath.Join(dir, "etc", "systemd", "system", "do-agent.service")
	body := "[Service]\nExecStart=/opt/digitalocean/bin/do-agent\n"
	writeFile(t, unit, body)

	md5sums := filepath.Join(dir, "do-agent.md5sums")
	// Tolerate an absolute path form if present.
	writeFile(t, md5sums, md5Hex(body)+"  "+unit+"\n")

	got := CheckUnit(unit, md5sums)
	if got.Status != StatusMatch {
		t.Fatalf("status = %v, want StatusMatch (err=%v)", got.Status, got.Err)
	}
}

func TestCheckUnitMissingUnitFile(t *testing.T) {
	dir := t.TempDir()
	unit := filepath.Join(dir, "etc", "systemd", "system", "do-agent.service")
	md5sums := filepath.Join(dir, "do-agent.md5sums")
	writeFile(t, md5sums, md5sumsLine("packaged-body", unit))

	got := CheckUnit(unit, md5sums)
	if got.Status != StatusUnsupported {
		t.Fatalf("status = %v, want StatusUnsupported", got.Status)
	}
	if got.Err == nil {
		t.Fatal("expected error reading missing unit")
	}
}

func TestUnitRelPath(t *testing.T) {
	if got := UnitRelPath(DefaultUnitPath); got != "etc/systemd/system/do-agent.service" {
		t.Fatalf("UnitRelPath = %q", got)
	}
}
