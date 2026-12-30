// Package scripts has no code. Its test runs the install scripts against a server of its own.
package scripts

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv("MOSAIC_TEST_ROLE") == "wait" { // a daemon that runs while it is updated
		_, _ = io.Copy(io.Discard, os.Stdin)
		return
	}
	os.Exit(m.Run())
}

func TestInstall(t *testing.T) {
	t.Parallel()
	eachShell(t, func(s setup) {
		s.succeeds("Installed MOSAIC v0.0.9")
		s.holds("program of v0.0.9")
		if info, err := os.Stat(s.program()); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o755 {
			s.Errorf("the program is not executable: %v, %v", info, err)
		}
		s.version = "0.0.8" // also without the "v", and over the program that is there
		s.succeeds("Installed MOSAIC v0.0.8")
		s.holds("program of v0.0.8")
	})
}

func TestInstallRefuses(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct{ version, processor, want string }{
		"wrong checksum":            {version: "v0.0.7", want: "the checksum of mosaic-v0.0.7-"},
		"file missing":              {version: "v0.0.6", want: "the download failed"},
		"no such version":           {version: "v0.0.5", want: "cannot read the checksums of v0.0.5"},
		"not a version":             {version: "../v0.0.9", want: "is not a version"},
		"unsupported processor":     {processor: "riscv64", want: "no MOSAIC for this processor (riscv64)"},
		"release without processor": {version: "v0.0.1", processor: "ARM64", want: "release v0.0.1 has no program for"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			eachShell(t, func(s setup) {
				if err := os.WriteFile(s.program(), []byte("the old program"), 0o600); err != nil {
					s.Fatal(err)
				}
				s.version = test.version
				before := ""
				if test.processor != "" {
					before = pretend(test.processor)
				}
				s.fails(before, test.want)
				s.holds("the old program")
			})
		})
	}
}

// Linux replaces a program that is running. On Windows the script refuses, and says what to do.
func TestInstallWhileTheProgramRuns(t *testing.T) {
	t.Parallel()
	eachShell(t, func(s setup) {
		self, err := os.Executable()
		if err != nil {
			s.Fatal(err)
		}
		content, err := os.ReadFile(self)
		if err != nil {
			s.Fatal(err)
		}
		// Linux does not run a file that a child of another test holds open for writing.
		syscall.ForkLock.RLock()
		err = os.WriteFile(s.program(), content, 0o700)
		syscall.ForkLock.RUnlock()
		if err != nil {
			s.Fatal(err)
		}
		running := exec.Command(s.program())
		running.Env = append(os.Environ(), "MOSAIC_TEST_ROLE=wait")
		stdin, err := running.StdinPipe()
		if err != nil {
			s.Fatal(err)
		}
		if err := running.Start(); err != nil {
			s.Fatal(err)
		}
		s.Cleanup(func() { _ = running.Process.Kill() })

		if runtime.GOOS == "windows" {
			s.fails("", `run "mosaic daemon stop"`)
			s.holds(string(content))
		} else {
			s.succeeds("until you restart it")
			s.holds("program of v0.0.9")
		}
		// It ends without an error only if the script left it alone.
		stdin.Close()
		if err := running.Wait(); err != nil {
			s.Errorf("the running program was disturbed: %v", err)
		}
		s.succeeds("Installed MOSAIC v0.0.9")
		s.holds("program of v0.0.9")
	})
}

func TestScriptThatIsCutOffDoesNothing(t *testing.T) {
	t.Parallel()
	eachShell(t, func(s setup) {
		whole := strings.TrimSpace(s.script)
		for _, end := range []int{len(whole) / 2, strings.LastIndex(whole, "\n")} {
			s.script = whole[:end]
			if output, _ := s.run(""); strings.Contains(output, "Installed") {
				s.Errorf("the first %d bytes of the script install something:\n%s", end, output)
			}
			if entries, err := os.ReadDir(s.directory); err != nil || len(entries) != 0 {
				s.Errorf("the first %d bytes of the script leave %v, %v", end, entries, err)
			}
		}
	})
}

// setup is one shell with the script for it, and an empty directory to install into.
type setup struct {
	*testing.T
	shell, script      string
	releases, version  string
	directory, private string
}

func eachShell(t *testing.T, test func(setup)) {
	t.Helper()
	file, shells := "install.sh", []string{"sh"}
	if runtime.GOOS == "windows" {
		file, shells = "install.ps1", []string{"powershell", "pwsh"} // 5.1, and the current one
	}
	script, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(serve))
	t.Cleanup(server.Close)
	for _, shell := range shells {
		t.Run(shell, func(t *testing.T) {
			t.Parallel() // Windows PowerShell can take many seconds to start
			if _, err := exec.LookPath(shell); err != nil {
				t.Skip(err)
			}
			test(setup{
				T: t, shell: shell, script: string(script), releases: server.URL,
				directory: t.TempDir(), private: t.TempDir(),
			})
		})
	}
}

func (s setup) program() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(s.directory, "mosaic.exe")
	}
	return filepath.Join(s.directory, "mosaic")
}

// run gives the script to the shell as the documented command does: as text, not as a file. What
// is in before runs first and can replace a command that the script uses.
func (s setup) run(before string) (string, error) {
	s.Helper()
	cmd := exec.Command(s.shell)
	cmd.Stdin = strings.NewReader(before + s.script)
	if runtime.GOOS == "windows" {
		file := filepath.Join(s.private, "script.txt")
		if err := os.WriteFile(file, []byte(s.script), 0o600); err != nil {
			s.Fatal(err)
		}
		// The bare message, because PowerShell breaks the lines of an error to fit the window.
		cmd = exec.Command(s.shell, "-NoProfile", "-NonInteractive", "-Command", before+
			"try { Get-Content -Raw '"+file+"' | Invoke-Expression } catch { $_.Exception.Message; exit 1 }")
	}
	// Windows PowerShell cannot load the modules of the newer one, which may have started this test.
	cmd.Env = slices.DeleteFunc(os.Environ(), func(variable string) bool {
		return strings.HasPrefix(strings.ToUpper(variable), "PSMODULEPATH=")
	})
	cmd.Env = append(cmd.Env,
		"MOSAIC_RELEASES_URL="+s.releases, "MOSAIC_VERSION="+s.version, "MOSAIC_INSTALL_DIR="+s.directory,
		// Not used, because the directory is given. If that ever breaks, nothing real is touched.
		"HOME="+s.private, "LOCALAPPDATA="+s.private)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func (s setup) succeeds(want string) {
	s.Helper()
	if output, err := s.run(""); err != nil || !strings.Contains(output, want) {
		s.Fatalf("error %v, want success and %q in:\n%s", err, want, output)
	}
}

func (s setup) fails(before, want string) {
	s.Helper()
	if output, err := s.run(before); err == nil || !strings.Contains(output, want) {
		s.Fatalf("error %v, want a failure and %q in:\n%s", err, want, output)
	}
}

// holds checks that the directory has the program with this content and nothing else.
func (s setup) holds(want string) {
	s.Helper()
	if got, err := os.ReadFile(s.program()); err != nil || string(got) != want {
		s.Errorf("the program is %.40q (%d bytes), %v, want %.40q", got, len(got), err, want)
	}
	if entries, err := os.ReadDir(s.directory); err != nil || len(entries) != 1 {
		s.Errorf("the directory has %v, %v, want only the program", entries, err)
	}
}

// pretend replaces what the script asks for the processor.
func pretend(processor string) string {
	if runtime.GOOS == "windows" {
		return "function Get-ItemProperty { @{ PROCESSOR_ARCHITECTURE = '" + processor + "' } }; "
	}
	return "uname() { case $1 in -m) echo " + strings.ToLower(processor) + " ;; *) echo Linux ;; esac; }\n"
}

// serve answers like the releases of GitHub. The latest is v0.0.9. In v0.0.7 the checksums are
// wrong, in v0.0.6 the programs are missing, v0.0.5 does not exist, and v0.0.1 has no ARM64.
func serve(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/latest" {
		http.Redirect(w, r, "/tag/v0.0.9", http.StatusFound)
		return
	}
	rest, isDownload := strings.CutPrefix(r.URL.Path, "/download/")
	tag, file, _ := strings.Cut(rest, "/")
	if !isDownload || tag == "v0.0.5" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream") // GitHub sends every file like this
	program := "program of " + tag
	if file != "SHA256SUMS-"+tag {
		if tag == "v0.0.6" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, program)
		return
	}
	if tag == "v0.0.7" {
		program = "something else"
	}
	for _, platform := range []string{"linux-amd64", "linux-arm64", "windows-amd64.exe", "windows-arm64.exe"} {
		if tag != "v0.0.1" || strings.Contains(platform, "amd64") {
			fmt.Fprintf(w, "%x  mosaic-%s-%s\n", sha256.Sum256([]byte(program)), tag, platform)
		}
	}
}
