package exec

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

const maxCommandLen = 8192

// Run starts the given command without waiting. On Windows, if path ends in .exe
// it runs directly; otherwise it runs via cmd /c. On Linux, if path looks like
// a script it runs via /bin/sh -c.
func Run(command string) error {
	command = strings.TrimSpace(command)
	if command == "" {
		return nil
	}
	if len(command) > maxCommandLen {
		return errors.New("command too long")
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = runWindows(command)
	} else {
		cmd = runLinux(command)
	}
	if cmd == nil {
		return nil
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Start()
}

func runWindows(command string) *exec.Cmd {
	// Run via cmd /c so .exe, .bat, .cmd, .ps1 and scripts all work. Start() avoids blocking.
	return exec.Command("cmd", "/c", command)
}

func runLinux(command string) *exec.Cmd {
	// Run via shell so scripts and PATH work
	return exec.Command("/bin/sh", "-c", command)
}
