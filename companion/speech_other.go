//go:build !windows

package main

import (
	"context"
	"fmt"
)

func nativeSpeech(_ context.Context, _ string, _ int) error {
	return fmt.Errorf("Windows speech is not available on this platform")
}
