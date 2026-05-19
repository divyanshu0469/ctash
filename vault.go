package ctash

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// VaultFilePath returns the active vault file path.
func VaultFilePath() (string, error) {
	base := os.Getenv("CTASH_CONFIG_DIR")
	if base == "" {
		var err error
		base, err = os.UserConfigDir()
		if err != nil {
			return "", err
		}
	}
	return filepath.Join(base, "ctash", "vault.json"), nil
}

// LoadVault loads and validates a vault from path. Missing file returns an empty vault.
func LoadVault(path string) (Vault, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Vault{}, nil
		}
		return nil, err
	}
	var vault Vault
	if err := json.Unmarshal(data, &vault); err != nil {
		return nil, err
	}
	if vault == nil {
		return nil, errors.New("vault JSON must be an object")
	}
	for key, entry := range vault {
		vault[key] = normalizeEntry(entry)
	}
	if err := validateVault(vault); err != nil {
		return nil, err
	}
	return vault, nil
}

// SaveVault validates and writes the vault JSON to disk atomically.
func SaveVault(path string, vault Vault) error {
	if vault == nil {
		vault = Vault{}
	}
	for key, entry := range vault {
		vault[key] = normalizeEntry(entry)
	}
	if err := validateVault(vault); err != nil {
		return err
	}
	data, err := json.MarshalIndent(vault, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return writeFileAtomic(path, data, 0600)
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".vault-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	return os.Chmod(path, perm)
}

func validateVault(vault Vault) error {
	for name, entry := range vault {
		if err := ValidateEntry(entry); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

// ValidateEntry enforces command string validation.
func ValidateEntry(entry VaultEntry) error {
	if entry.Cmd == "" {
		return errors.New("cmd must be non-empty")
	}
	if strings.ContainsAny(entry.Cmd, "\r\n") {
		return errors.New("cmd must be a single line")
	}
	if entry.UseCount < 0 {
		return errors.New("use_count must not be negative")
	}
	for _, usage := range entry.FolderUsage {
		if usage.Path == "" {
			return errors.New("folder usage path must be non-empty")
		}
		if usage.UseCount < 0 {
			return errors.New("folder usage count must not be negative")
		}
	}
	return nil
}

func normalizeEntry(entry VaultEntry) VaultEntry {
	if entry.FolderUsage == nil {
		entry.FolderUsage = []FolderUsage{}
	}
	return entry
}

func isNumericKey(key string) bool {
	if key == "" {
		return false
	}
	for _, r := range key {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// IsNumericKey reports whether key is an auto-index key.
func IsNumericKey(key string) bool {
	return isNumericKey(key)
}

// NextIndex returns the smallest unused non-negative integer key.
func NextIndex(vault Vault) string {
	used := map[int]bool{}
	for key := range vault {
		if !isNumericKey(key) {
			continue
		}
		n, err := strconv.Atoi(key)
		if err == nil && n >= 0 {
			used[n] = true
		}
	}
	for i := 0; ; i++ {
		if !used[i] {
			return strconv.Itoa(i)
		}
	}
}

// ValidateKey enforces stable command key names.
func ValidateKey(key string) error {
	if key == "" {
		return errors.New("key must be non-empty")
	}
	if len(key) > 80 {
		return errors.New("key must be 80 characters or fewer")
	}
	for _, r := range key {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			continue
		}
		return errors.New("key may only contain letters, numbers, dots, dashes, and underscores")
	}
	return nil
}

// CreateEntry adds one entry and returns the saved name plus the updated vault.
func CreateEntry(vault Vault, name string, entry VaultEntry) (string, Vault, error) {
	if vault == nil {
		vault = Vault{}
	}
	entry = normalizeEntry(entry)
	if err := ValidateEntry(entry); err != nil {
		return "", nil, err
	}
	savedName := name
	if savedName == "" {
		savedName = NextIndex(vault)
	}
	if err := ValidateKey(savedName); err != nil {
		return "", nil, err
	}
	if _, exists := vault[savedName]; exists {
		return "", nil, fmt.Errorf("entry %q already exists", savedName)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if entry.CreatedAt == "" {
		entry.CreatedAt = now
	}
	entry.UpdatedAt = now
	next := cloneVault(vault)
	next[savedName] = entry
	return savedName, next, nil
}

// MarkUsed increments global and per-folder usage metadata for one entry.
func MarkUsed(vault Vault, name string, dir string) (Vault, error) {
	if vault == nil {
		vault = Vault{}
	}
	entry, exists := vault[name]
	if !exists {
		return nil, fmt.Errorf("entry %q not found", name)
	}
	entry = normalizeEntry(entry)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	entry.UseCount++
	entry.LastUsedAt = now
	entry.UpdatedAt = now
	if dir != "" {
		entry.FolderUsage = markFolderUsed(entry.FolderUsage, dir, now)
	}
	next := cloneVault(vault)
	next[name] = entry
	return next, nil
}

func markFolderUsed(usages []FolderUsage, dir string, now string) []FolderUsage {
	for i := range usages {
		if usages[i].Path == dir {
			usages[i].UseCount++
			usages[i].LastUsedAt = now
			return usages
		}
	}
	return append(usages, FolderUsage{Path: dir, UseCount: 1, LastUsedAt: now})
}

// DeleteEntry deletes one entry by stable key.
func DeleteEntry(vault Vault, name string) (Vault, error) {
	if vault == nil {
		vault = Vault{}
	}
	if _, exists := vault[name]; !exists {
		return nil, fmt.Errorf("entry %q not found", name)
	}
	remaining := cloneVault(vault)
	delete(remaining, name)
	return remaining, nil
}

func cloneVault(vault Vault) Vault {
	next := make(Vault, len(vault))
	for key, entry := range vault {
		next[key] = normalizeEntry(entry)
	}
	return next
}
