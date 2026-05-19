package ctash

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
)

// Apply executes a single-line vault entry with the provided terminal streams.
func Apply(ctx context.Context, entry VaultEntry, workDir string, stdin io.Reader, stdout, stderr io.Writer) error {
	entry = normalizeEntry(entry)
	if err := ValidateEntry(entry); err != nil {
		return err
	}
	cmd := shellCommand(ctx, entry.Cmd)
	if workDir != "" {
		cmd.Dir = workDir
	}
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

func shellCommand(ctx context.Context, command string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		return exec.CommandContext(ctx, "cmd", "/C", command)
	}
	return exec.CommandContext(ctx, "/bin/sh", "-c", command)
}

// RunEntry loads an entry, records usage, then executes it.
func RunEntry(ctx context.Context, vaultPath string, name string, workDir string, stdin io.Reader, stdout, stderr io.Writer) error {
	vault, err := LoadVault(vaultPath)
	if err != nil {
		return err
	}
	entry, exists := vault[name]
	if !exists {
		return fmt.Errorf("entry %q not found", name)
	}
	dir := workDir
	if dir == "" {
		dir, _ = os.Getwd()
	}
	updated, err := MarkUsed(vault, name, dir)
	if err != nil {
		return err
	}
	if err := SaveVault(vaultPath, updated); err != nil {
		return err
	}
	return Apply(ctx, entry, workDir, stdin, stdout, stderr)
}
