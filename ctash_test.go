package ctash_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ctash"
)

func TestCreateListDeleteStableNumericKeys(t *testing.T) {
	vault := ctash.Vault{
		"0":   {Cmd: "echo zero"},
		"2":   {Cmd: "echo two"},
		"dev": {Cmd: "go test ./..."},
	}

	if next := ctash.NextIndex(vault); next != "1" {
		t.Fatalf("NextIndex() = %q, want 1", next)
	}
	name, updated, err := ctash.CreateEntry(vault, "", ctash.VaultEntry{Cmd: "echo one"})
	if err != nil {
		t.Fatal(err)
	}
	if name != "1" {
		t.Fatalf("CreateEntry name = %q, want 1", name)
	}

	summaries := ctash.ListEntries(updated)
	gotOrder := make([]string, 0, len(summaries))
	for _, summary := range summaries {
		gotOrder = append(gotOrder, summary.Name)
	}
	if strings.Join(gotOrder, ",") != "1,0,2,dev" {
		t.Fatalf("ListEntries order = %v", gotOrder)
	}

	reindexed, err := ctash.DeleteEntry(updated, "1")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := reindexed["1"]; ok {
		t.Fatal("deleted numeric key 1 should be gone")
	}
	if reindexed["2"].Cmd != "echo two" {
		t.Fatalf("key 2 command = %q, want echo two", reindexed["2"].Cmd)
	}
	if _, ok := reindexed["dev"]; !ok {
		t.Fatal("custom key dev should be preserved")
	}
}

func TestCreateRejectsDuplicateAndInvalidKeys(t *testing.T) {
	vault := ctash.Vault{"dev": {Cmd: "echo dev"}, "7": {Cmd: "echo seven"}}
	if _, _, err := ctash.CreateEntry(vault, "dev", ctash.VaultEntry{Cmd: "echo other"}); err == nil {
		t.Fatal("expected duplicate alphanumeric key to fail")
	}
	if _, _, err := ctash.CreateEntry(vault, "7", ctash.VaultEntry{Cmd: "echo other"}); err == nil {
		t.Fatal("expected duplicate numeric key to fail")
	}
	if _, _, err := ctash.CreateEntry(vault, "bad key", ctash.VaultEntry{Cmd: "echo bad"}); err == nil {
		t.Fatal("expected key with space to fail")
	}
	name, updated, err := ctash.CreateEntry(vault, "8", ctash.VaultEntry{Cmd: "echo eight"})
	if err != nil {
		t.Fatal(err)
	}
	if name != "8" || updated["8"].Cmd != "echo eight" {
		t.Fatalf("numeric key create failed: %q %+v", name, updated["8"])
	}
}

func TestSaveLoadVaultAndPathOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CTASH_CONFIG_DIR", dir)
	path, err := ctash.VaultFilePath()
	if err != nil {
		t.Fatal(err)
	}
	wantPath := filepath.Join(dir, "ctash", "vault.json")
	if path != wantPath {
		t.Fatalf("VaultFilePath() = %q, want %q", path, wantPath)
	}

	vault := ctash.Vault{"name": {Cmd: "printf test"}}
	if err := ctash.SaveVault(path, vault); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("vault mode = %o, want 600", info.Mode().Perm())
	}
	loaded, err := ctash.LoadVault(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded["name"].Cmd != "printf test" {
		t.Fatalf("loaded command = %q", loaded["name"].Cmd)
	}
}

func TestValidateRejectsMultilineCommand(t *testing.T) {
	err := ctash.ValidateEntry(ctash.VaultEntry{Cmd: "echo one\necho two"})
	if err == nil {
		t.Fatal("expected multiline command to be rejected")
	}
}

func TestListEntriesOrdersByUsageRecencyThenCreated(t *testing.T) {
	vault := ctash.Vault{
		"old":    {Cmd: "echo old", CreatedAt: "2026-01-01T00:00:00Z"},
		"new":    {Cmd: "echo new", CreatedAt: "2026-01-03T00:00:00Z"},
		"recent": {Cmd: "echo recent", UseCount: 1, LastUsedAt: "2026-01-02T00:00:00Z", CreatedAt: "2026-01-01T00:00:00Z"},
		"used":   {Cmd: "echo used", UseCount: 2, LastUsedAt: "2026-01-01T00:00:00Z", CreatedAt: "2026-01-01T00:00:00Z"},
	}

	entries := ctash.ListEntries(vault)
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name)
	}
	if strings.Join(names, ",") != "used,recent,new,old" {
		t.Fatalf("ListEntries order = %v", names)
	}
}

func TestMarkUsedUpdatesUsageMetadata(t *testing.T) {
	updated, err := ctash.MarkUsed(ctash.Vault{"dev": {Cmd: "echo dev"}}, "dev", "/tmp/project")
	if err != nil {
		t.Fatal(err)
	}
	entry := updated["dev"]
	if entry.UseCount != 1 || entry.LastUsedAt == "" || entry.UpdatedAt == "" {
		t.Fatalf("usage metadata was not updated: %+v", entry)
	}
	if len(entry.FolderUsage) != 1 || entry.FolderUsage[0].Path != "/tmp/project" || entry.FolderUsage[0].UseCount != 1 {
		t.Fatalf("folder usage metadata was not updated: %+v", entry.FolderUsage)
	}
}

func TestListEntriesForDirPrefersFolderUsage(t *testing.T) {
	vault := ctash.Vault{
		"global": {Cmd: "echo global", UseCount: 10},
		"local":  {Cmd: "echo local", UseCount: 1, FolderUsage: []ctash.FolderUsage{{Path: "/tmp/project", UseCount: 2}}},
	}
	entries := ctash.ListEntriesForDir(vault, "/tmp/project")
	if len(entries) != 2 || entries[0].Name != "local" {
		t.Fatalf("folder-aware order = %+v", entries)
	}
}

func TestApplyStreamsCommandOutput(t *testing.T) {
	entry := ctash.VaultEntry{Cmd: "printf 'one\\ntwo\\nthree\\n'"}
	var stdout strings.Builder
	if err := ctash.Apply(context.Background(), entry, "", strings.NewReader(""), &stdout, &stdout); err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "one\ntwo\nthree\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
}
