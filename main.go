package main

import (
	"log"
	"os"
	"os/exec"
	"syscall"
)

var DOCKER_USER uint32 = 10001

func main() {
	cmd := exec.Command("bash")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWIPC | syscall.CLONE_NEWPID |
			syscall.CLONE_NEWNS | syscall.CLONE_NEWUSER | syscall.CLONE_NEWNET,
		Unshareflags: syscall.CLONE_NEWNS,
		UidMappings: []syscall.SysProcIDMap{
			{ContainerID: int(DOCKER_USER), HostID: os.Getuid(), Size: 1}, // 映射容器内 root 用户
		},
		GidMappings: []syscall.SysProcIDMap{
			{ContainerID: int(DOCKER_USER), HostID: os.Getgid(), Size: 1}, // 映射容器内 root 组
		},
		Credential: &syscall.Credential{Uid: DOCKER_USER, Gid: DOCKER_USER},
	}
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Fatalln(err)
	}
}
