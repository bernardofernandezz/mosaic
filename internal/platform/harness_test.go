package platform

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"
)

// The test binary starts itself again as a child with known behaviour. Tests read only such
// children and themselves.
func TestMain(m *testing.M) {
	switch os.Getenv("MOSAIC_TEST_ROLE") {
	case "":
		os.Exit(m.Run())
	case "hold": // keep an amount of memory
		mib, _ := strconv.Atoi(os.Args[1])
		block := make([]byte, mib<<20)
		for i := 0; i < len(block); i += 512 {
			block[i] = byte(i)
		}
		fmt.Println("ready")
		_, _ = io.Copy(io.Discard, os.Stdin)
		runtime.KeepAlive(block)
	case "wait":
		_, _ = io.Copy(io.Discard, os.Stdin)
	case "spin": // use one CPU until told to stop
		go func() {
			for { //nolint:staticcheck // using a whole CPU is the point
			}
		}()
		fmt.Println("ready")
		_, _ = io.Copy(io.Discard, os.Stdin)
	case "parent": // run a child that uses CPU and is gone before anybody looks
		child := exec.Command(testBinary)
		child.Env = append(os.Environ(), "MOSAIC_TEST_ROLE=burn")
		if err := child.Run(); err != nil {
			panic(err)
		}
		fmt.Println("ready")
		_, _ = io.Copy(io.Discard, os.Stdin)
	case "burn":
		for end := time.Now().Add(300 * time.Millisecond); time.Now().Before(end); {
		}
	}
}

// testBinary is absolute, because os.Args[0] can be relative.
var testBinary, _ = os.Executable()

func startChild(t *testing.T, mode string, args ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(testBinary, args...)
	cmd.Env = append(os.Environ(), "MOSAIC_TEST_ROLE="+mode)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		stdin.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	if _, err := bufio.NewReader(stdout).ReadString('\n'); err != nil {
		t.Fatalf("the child did not become ready: %v", err)
	}
	return cmd
}

func newReader(t *testing.T) *Reader {
	t.Helper()
	r, err := NewReader()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func inspectAll(string) bool { return true }

func find(t *testing.T, r *Reader, pid int) Process {
	t.Helper()
	list, err := r.Processes(inspectAll)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(list, func(p Process) bool { return p.PID == pid })
	if i < 0 {
		t.Fatalf("process %d is not among the %d processes found", pid, len(list))
	}
	return list[i]
}
