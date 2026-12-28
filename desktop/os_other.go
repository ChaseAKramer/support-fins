//go:build !windows

package main

import (
	"fmt"
	"os/exec"
)

func browsers() []string           { return []string{"/usr/bin/google-chrome"} }
func openDefault(url string) error { return exec.Command("xdg-open", url).Start() }
func fail(msg string)              { fmt.Println(msg) }
