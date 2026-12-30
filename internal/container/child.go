package container

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

const (
	rootfsPath  = "/var/lib/minidocker/rootfs"
	defaultPATH = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
)

func Child(path string, name string, args []string) error {
	if err := syscall.Sethostname([]byte("container")); err != nil {
		return err
	}

	if err := syscall.Mount("", "/", "", syscall.MS_PRIVATE|syscall.MS_REC, ""); err != nil {
		return err
	}

	if err := syscall.Mount(rootfsPath, rootfsPath, "", syscall.MS_BIND|syscall.MS_REC, ""); err != nil {
		return err
	}

	oldrootPath, err := os.MkdirTemp(rootfsPath, "oldroot-")
	if err != nil {
		return err
	}

	pid := []byte(strconv.Itoa(os.Getpid()))
	if err := os.WriteFile(path+"/cgroup.procs", pid, 0644); err != nil {
		return err
	}

	if err := syscall.PivotRoot(rootfsPath, oldrootPath); err != nil {
		return err
	}
	if err := os.Chdir("/"); err != nil {
		return err
	}

	oldroot := "/" + filepath.Base(oldrootPath)

	if err := syscall.Unmount(oldroot, syscall.MNT_DETACH); err != nil {
		return err
	}

	if err := os.Remove(oldroot); err != nil {
		return err
	}

	if err := syscall.Mount("proc", "/proc", "proc", 0, ""); err != nil {
		return err
	}

	if err := os.Setenv("PATH", defaultPATH); err != nil {
		return err
	}

	progPath, err := exec.LookPath(name)
	if err != nil {
		return err
	}

	newargs := append([]string{name}, args...)
	return syscall.Exec(progPath, newargs, os.Environ())
}
