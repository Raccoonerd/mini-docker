package container

import (
	"os"
	"os/exec"
	"syscall"
)

type Container struct {
	ID         string
	cmd        *exec.Cmd
	cgroupPath string
}

func Start(name string, args []string) (*Container, error) {
	id := newID()
	path := "/sys/fs/cgroup/minidocker-" + id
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
		os.Remove(path)
		return nil, err
	}

	container := Container{ID: id, cmd: cmd, cgroupPath: path}

	if err := cmd.Start(); err != nil {
		os.Remove(path)
		return nil, err
	}

	return &container, nil
}

func (c *Container) Wait() error {
	procErr := c.cmd.Wait()
	err := os.Remove(c.cgroupPath)

	if procErr != nil {
		return procErr
	}
	return err
}

func Run(name string, args []string) error {
	container, err := Start(name, args)
	if err != nil {
		return err
	}
	return container.Wait()
}
