package checks

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFindDirective(t *testing.T) {
	cfg := `# PermitRootLogin yes
PermitRootLogin yes

  permitrootlogin No
PasswordAuthentication
`
	if got := findDirective(cfg, "PermitRootLogin"); got != "no" {
		t.Errorf("PermitRootLogin = %q, want %q", got, "no")
	}
	if got := findDirective(cfg, "PasswordAuthentication"); got != "" {
		t.Errorf("PasswordAuthentication = %q, want empty", got)
	}
}

func TestUFWActive(t *testing.T) {
	cases := map[string]bool{
		"Status: active\n\nTo   Action  From\n": true,
		"Status: inactive\n":                    false,
		"":                                      false,
	}
	for in, want := range cases {
		if got := ufwActive(in); got != want {
			t.Errorf("ufwActive(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestParseFreeOutput(t *testing.T) {
	out := `               total        used        free      shared  buff/cache   available
Mem:           16000       14400        1000         100         600        1500
Swap:           2047           0        2047
`
	got := parseFreeOutput(out)
	want := result("memory_usage", Warn, "Memory usage high: 90%")
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if got := parseFreeOutput("garbage"); got.Status != Warn || got.Message != "Could not parse memory info" {
		t.Errorf("unparseable: got %+v", got)
	}
}

func TestParseVMStat(t *testing.T) {
	out := `Mach Virtual Memory Statistics: (page size of 16384 bytes)
Pages free:                               50.
Pages active:                             30.
Pages inactive:                           10.
Pages speculative:                         5.
Pages wired down:                          5.
`
	got := parseVMStat(out)
	want := result("memory_usage", Pass, "Memory usage normal: 35%")
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestCountZombies(t *testing.T) {
	out := `USER  PID %CPU %MEM VSZ RSS TTY STAT START TIME COMMAND
root    1  0.0  0.0   0   0 ?   Ss   10:00 0:01 init
me     42  0.0  0.0   0   0 ?   Z    10:00 0:00 [a] <defunct>
me     43  0.0  0.0   0   0 ?   Z+   10:00 0:00 [b] <defunct>
`
	if got := countZombies(out); got != 2 {
		t.Errorf("countZombies = %d, want 2", got)
	}
}

func TestDockerConfigIssues(t *testing.T) {
	all := []string{"inter-container communication enabled", "userland-proxy enabled", "no-new-privileges not set"}
	if got := dockerConfigIssues(map[string]any{}); !reflect.DeepEqual(got, all) {
		t.Errorf("empty config: got %v", got)
	}
	secure := map[string]any{"icc": false, "userland-proxy": false, "no-new-privileges": true}
	if got := dockerConfigIssues(secure); len(got) != 0 {
		t.Errorf("secure config: got %v", got)
	}
}

func TestReadOSReleaseIDs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "os-release")
	content := "NAME=\"Rocky Linux\"\nID=\"rocky\"\nID_LIKE=\"rhel centos fedora\"\nVERSION_ID=\"9.3\"\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	got := readOSReleaseIDs(path)
	want := map[string]bool{"rocky": true, "rhel": true, "centos": true, "fedora": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSplitLines(t *testing.T) {
	if got := splitLines("a\r\nb\n\nc\n"); !reflect.DeepEqual(got, []string{"a", "b", "", "c"}) {
		t.Errorf("got %q", got)
	}
	if got := splitLines(""); got != nil {
		t.Errorf("empty: got %q", got)
	}
}
