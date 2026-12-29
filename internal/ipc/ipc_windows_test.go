package ipc

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

// The pipe must name the current user and nobody else.
func TestPipePermissions(t *testing.T) {
	dir := privateDir(t)
	listener, err := Listen(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		if conn, err := listener.Accept(); err == nil {
			conn.Close()
		}
	}()
	conn, err := winio.DialPipeContext(t.Context(), address(dir))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	descriptor, err := windows.GetSecurityInfo(windows.Handle(conn.(interface{ Fd() uintptr }).Fd()),
		windows.SE_KERNEL_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	user, err := currentUser()
	if err != nil {
		t.Fatal(err)
	}
	// Windows writes some users as two letters, such as LA for the built-in administrator. The
	// expected text goes through the same conversion.
	want, err := windows.SecurityDescriptorFromString(fmt.Sprintf("O:%sD:P(A;;0x12019f;;;%s)", user, user))
	if err != nil {
		t.Fatal(err)
	}
	if got := descriptor.String(); got != want.String() {
		t.Errorf("permissions of the pipe: %s", strings.ReplaceAll(got, user, "<user>"))
	}
	// Somebody else can take the name of the pipe first. The client must notice.
	if err := checkOwner(conn, user); err != nil {
		t.Errorf("own pipe: %v", err)
	}
	if err := checkOwner(conn, "S-1-5-18"); err == nil || !strings.Contains(err.Error(), "another user") {
		t.Errorf("pipe of another user: %v", err)
	}
}

func TestStateDirectoryIsPrivate(t *testing.T) {
	dir := privateDir(t)
	descriptor, err := windows.GetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	user, err := currentUser()
	if err != nil {
		t.Fatal(err)
	}
	sddl := strings.ReplaceAll(descriptor.String(), user, "<user>")
	// P: nothing is inherited. Then exactly the user, the system and administrators.
	if !strings.HasPrefix(sddl, "D:P") || strings.Count(sddl, "(A;") != 3 {
		t.Errorf("permissions of the state directory: %s", sddl)
	}
}
