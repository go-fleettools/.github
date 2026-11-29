package vuln

// The witness for the lane's install step. `go install pkg@vN` also resolves the
// module's NEWEST release (to print its deprecation) and checks that go.mod
// against sum.golang.org, so it goes red for ~30 minutes after every fleettools
// tag. `go install tool` from this side module reads go.mod and go.sum only.
//
// The proof is a cache warmed with the pinned versions and nothing else, then
// GOPROXY=off: the old form must FAIL on the latest-version lookup, the new one
// must SUCCEED. It needs the network once, to warm, so -short skips it.

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

const oldForm = "github.com/go-fleettools/fleettools/cmd/vulngate@v0.123.0"

func goCmd(t *testing.T, gopath, proxy, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOPATH="+gopath, "GOFLAGS=-modcacherw",
		"GOBIN="+gopath+"/bin", "GOTOOLCHAIN=auto")
	if proxy != "" {
		cmd.Env = append(cmd.Env, "GOPROXY="+proxy)
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestPinnedToolInstallNeedsNoLatestLookup(t *testing.T) {
	if testing.Short() {
		t.Skip("warms a module cache over the network")
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	// New form: warm online, then offline.
	b := t.TempDir()
	if out, err := goCmd(t, b, "", wd, "install", "tool"); err != nil {
		t.Fatalf("warming `go install tool`: %v\n%s", err, out)
	}
	if out, err := goCmd(t, b, "off", wd, "install", "tool"); err != nil {
		t.Fatalf("`go install tool` with GOPROXY=off must succeed from go.mod+go.sum alone: %v\n%s", err, out)
	}

	// Old form: warm online (its own pinned version), then offline.
	a := t.TempDir()
	if out, err := goCmd(t, a, "", a, "install", oldForm); err != nil {
		t.Fatalf("warming `go install %s`: %v\n%s", oldForm, err, out)
	}
	out, err := goCmd(t, a, "off", a, "install", oldForm)
	if err == nil {
		t.Fatalf("control: `go install %s` succeeded offline, so the witness proves nothing", oldForm)
	}
	if !strings.Contains(out, "loading deprecation") {
		t.Fatalf("control failed, but not on the latest-version lookup:\n%s", out)
	}
}
