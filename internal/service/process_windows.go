//go:build windows

package service

import (
	"os/exec"
)

func setProcessGroup(cmd *exec.Cmd) {
}
