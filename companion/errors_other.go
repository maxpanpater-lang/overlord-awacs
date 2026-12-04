//go:build !windows

package main

import (
	"fmt"
	"os"
)

func reportStartup(err error) { fmt.Fprintln(os.Stderr, err) }
