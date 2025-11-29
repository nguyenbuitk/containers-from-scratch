package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		panic("usage: run <cmd>")
	}

	switch os.Args[1] {
	case "run":
		run()
	case "child":
		child()
	default:
		panic("unknown command")
	}
}

func run() {
	fmt.Println("Running: ", os.Args[2:])
	cmd := exec.Command(
		"/proc/self/exe", // chạy lại chính chương trình
		append([]string{"child"}, os.Args[2:]...)..., // child <cmd>
	)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Chưa có namespace - giống phase 0
	cmd.Run()
}

func child() {
	fmt.Println("Running Child:", os.Args[2:])

	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.Run()
}
