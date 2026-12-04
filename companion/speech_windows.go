package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func nativeSpeech(ctx context.Context, phrase string, volume int) error {
	const script = `$ErrorActionPreference='Stop'; Add-Type -AssemblyName System.Speech; $s=[System.Speech.Synthesis.SpeechSynthesizer]::new(); try { $v=$s.GetInstalledVoices() | Where-Object { $_.Enabled -and $_.VoiceInfo.Culture.TwoLetterISOLanguageName -eq 'en' } | Select-Object -First 1; if(-not $v){throw 'No English Windows voice is installed'}; $s.SelectVoice($v.VoiceInfo.Name); $s.Volume=[int][Console]::ReadLine(); $s.Rate=1; $s.SetOutputToDefaultAudioDevice(); $s.Speak([Console]::ReadLine()); } finally { $s.Dispose() }`
	root := os.Getenv("SystemRoot")
	if root == "" {
		return fmt.Errorf("Windows installation path missing")
	}
	cmd := exec.CommandContext(ctx, filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	cmd.Stdin = strings.NewReader(fmt.Sprintf("%d\n%s\n", volume, phrase))
	if out, err := cmd.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(out))
		if strings.Contains(msg, "No English Windows voice") {
			return fmt.Errorf("no English Windows voice installed")
		}
		return fmt.Errorf("Windows speech or audio device unavailable: %w", err)
	}
	return nil
}
