// Package conffile compares installed do-agent packaging conffiles against
// the checksums recorded by the package manager (COBS-2342).
package conffile

import (
	"bufio"
	"crypto/md5" //nolint:gosec // dpkg md5sums uses MD5; we must match that format
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	// DefaultUnitPath is the systemd unit installed by the do-agent package.
	DefaultUnitPath = "/etc/systemd/system/do-agent.service"
	// DefaultMD5SumsPath is the dpkg md5sums file for the do-agent package.
	DefaultMD5SumsPath = "/var/lib/dpkg/info/do-agent.md5sums"
)

// Status is the result of comparing an installed conffile to its packaged checksum.
type Status int

const (
	// StatusMatch means the installed file matches the packaged checksum.
	StatusMatch Status = 0
	// StatusMismatch means the installed file differs from the packaged checksum.
	StatusMismatch Status = 1
	// StatusUnsupported means the host is not a dpkg install (for example rpm)
	// or the checksum database/file needed for comparison is unavailable.
	StatusUnsupported Status = -1
	// StatusNoEntry means the dpkg checksum database exists but does not
	// record the unit. On a package that installs the unit this signals that
	// packaging stopped recording the conffile (or the database is corrupt);
	// the metric is omitted and the collector logs it so the check cannot
	// disappear silently.
	StatusNoEntry Status = -2
)

// Result holds the comparison outcome for a single conffile path.
type Result struct {
	Path   string
	Status Status
	// Err is set when Status is StatusUnsupported because of an unexpected
	// read/parse failure. Missing dpkg md5sums is not an error.
	Err error
}

// CheckUnit compares unitPath to the recorded md5 in md5sumsPath.
//
// Behavior:
//   - dpkg hosts with a readable md5sums entry: StatusMatch or StatusMismatch
//   - rpm / non-dpkg hosts (no md5sums file): StatusUnsupported, Err == nil
//   - dpkg md5sums present but the unit is not recorded: StatusNoEntry, Err == nil
//   - unexpected I/O or parse errors: StatusUnsupported with Err set
//
// Non-dpkg installs are intentionally skipped. The 3.18.17 rpm payload was
// already root-owned, so rpm hosts are lower priority for residual
// detection, and running `rpm -V` would add a process dependency without a
// privilege benefit for the agent user.
func CheckUnit(unitPath, md5sumsPath string) Result {
	res := Result{Path: unitPath, Status: StatusUnsupported}

	expected, found, dbPresent, err := expectedMD5(md5sumsPath, unitPath)
	if err != nil {
		res.Err = err
		return res
	}
	if !dbPresent {
		// No dpkg checksum database — treat as unsupported (rpm / source install).
		return res
	}
	if !found {
		res.Status = StatusNoEntry
		return res
	}

	actual, err := fileMD5(unitPath)
	if err != nil {
		res.Err = fmt.Errorf("read %s: %w", unitPath, err)
		return res
	}

	if actual == expected {
		res.Status = StatusMatch
		return res
	}
	res.Status = StatusMismatch
	return res
}

// expectedMD5 returns the packaged checksum for unitPath. found reports
// whether md5sumsPath records unitPath; dbPresent reports whether the dpkg
// checksum database exists at all, which distinguishes a non-dpkg install
// from a dpkg install whose database does not record the unit.
func expectedMD5(md5sumsPath, unitPath string) (sum string, found, dbPresent bool, err error) {
	f, err := os.Open(md5sumsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", false, false, nil
		}
		return "", false, false, fmt.Errorf("open %s: %w", md5sumsPath, err)
	}
	defer f.Close()

	rel := strings.TrimPrefix(unitPath, "/")
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		// dpkg md5sums: "<32-hex-md5><two spaces><path-relative-to-/>"
		hash, path, found := strings.Cut(line, "  ")
		if !found || len(hash) != md5.Size*2 {
			continue
		}
		if path == rel || path == unitPath {
			return strings.ToLower(hash), true, true, nil
		}
	}
	if err := sc.Err(); err != nil {
		return "", false, true, fmt.Errorf("scan %s: %w", md5sumsPath, err)
	}
	// md5sums present but unit not listed — cannot verify.
	return "", false, true, nil
}

func fileMD5(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	//nolint:gosec // dpkg records MD5; comparing with anything else is useless
	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// UnitRelPath returns the path form stored in dpkg md5sums for unitPath.
func UnitRelPath(unitPath string) string {
	return filepath.ToSlash(strings.TrimPrefix(unitPath, "/"))
}
