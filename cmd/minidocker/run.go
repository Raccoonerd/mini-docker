package main

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

func run(name string, args []string) error {
	path := "/sys/fs/cgroup/minidocker-" + strconv.Itoa(os.Getpid())
	newargs := append([]string{"child", path, name}, args...)
	cmd := exec.Command("/proc/self/exe", newargs...)

	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS |
			syscall.CLONE_NEWPID |
			syscall.CLONE_NEWNS,
	}

	if err := setupCgroup(path); err != nil {
		return err
	}

	runErr := cmd.Run()

	err := os.Remove(path)
	if runErr != nil {
		return runErr
	}

	return err
}
