package daemon

import (
	"errors"
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"

	"github.com/bernardofernandezz/mosaic/internal/config"
)

// launch starts the daemon without a console and outside of the caller's job. Terminals and agents
// often put what they start into a job that ends everything in it when they close.
func launch(program string, args []string, logPath string, paths config.Paths) (hint string, err error) {
	const detached = windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP
	err = launchProcess(program, args, logPath, paths, detached|windows.CREATE_BREAKAWAY_FROM_JOB)
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		hint = "the program that started it does not let processes leave its job, so the daemon ends together with that program"
		err = launchProcess(program, args, logPath, paths, detached)
	}
	return hint, err
}

func launchProcess(program string, args []string, logPath string, paths config.Paths, flags uint32) error {
	stderr, err := os.OpenFile(logPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer stderr.Close()
	cmd := exec.Command(program, args...)
	cmd.Dir = paths.State // so that no other directory stays in use
	cmd.Env = os.Environ()
	if os.Getenv("MOSAIC_HOME") != "" {
		cmd.Env = append(cmd.Env, "MOSAIC_HOME="+paths.State) // absolute, whatever the user wrote
	}
	cmd.Stderr = stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags, HideWindow: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
