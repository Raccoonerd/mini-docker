package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: minidocker run <command> [args]")
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "run":
		err = run(os.Args[2], os.Args[3:])
	case "child":
		err = child(os.Args[2], os.Args[3], os.Args[4:])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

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

	err := setupCgroup(path)
	if err != nil {
		return err
	}

	runErr := cmd.Run()

	err = os.Remove(path)
	if runErr != nil {
		return runErr
	}
	if err != nil {
		return err
	}

	return nil
}

func child(path string, name string, args []string) error {
	err := syscall.Sethostname([]byte("container"))
	if err != nil {
		return err
	}

	err = syscall.Mount("", "/", "", syscall.MS_PRIVATE|syscall.MS_REC, "")
	if err != nil {
		return err
	}

	err = syscall.Mount("/var/lib/minidocker/rootfs", "/var/lib/minidocker/rootfs", "", syscall.MS_BIND|syscall.MS_REC, "")
	if err != nil {
		return err
	}
	oldrootPath, err := os.MkdirTemp("/var/lib/minidocker/rootfs", "oldroot-")
	if err != nil {
		return err
	}

	pid := []byte(strconv.Itoa(os.Getpid()))
	err = os.WriteFile(path+"/cgroup.procs", pid, 0644)
	if err != nil {
		return err
	}

	err = syscall.PivotRoot("/var/lib/minidocker/rootfs", oldrootPath)
	if err != nil {
		return err
	}
	err = os.Chdir("/")
	if err != nil {
		return err
	}

	oldroot := "/" + filepath.Base(oldrootPath)

	err = syscall.Unmount(oldroot, syscall.MNT_DETACH)
	if err != nil {
		return err
	}

	err = os.Remove(oldroot)
	if err != nil {
		return err
	}

	err = syscall.Mount("proc", "/proc", "proc", 0, "")
	if err != nil {
		return err
	}

	err = os.Setenv("PATH", "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin")
	if err != nil {
		return err
	}

	progPath, err := exec.LookPath(name)
	if err != nil {
		return err
	}

	newargs := append([]string{name}, args...)
	return syscall.Exec(progPath, newargs, os.Environ())
}

func setupCgroup(path string) error {
	err := os.MkdirAll(path, 0755)
	if err != nil {
		return err
	}

	err = os.WriteFile(path+"/memory.max", []byte("50M"), 0644)
	if err != nil {
		return err
	}

	err = os.WriteFile(path+"/memory.swap.max", []byte("0"), 0644)
	if err != nil {
		return err
	}

	err = os.WriteFile(path+"/cpu.max", []byte("50000 100000"), 0644)
	if err != nil {
		return err
	}

	return nil
}
