package ctash

import "sort"

// ListEntries returns entries sorted by global usage, recent use, and created time.
func ListEntries(vault Vault) []EntrySummary {
	return ListEntriesForDir(vault, "")
}

// ListEntriesForDir returns entries sorted for the current working directory first.
func ListEntriesForDir(vault Vault, dir string) []EntrySummary {
	entries := make([]EntrySummary, 0, len(vault))
	for key, entry := range vault {
		entries = append(entries, summarizeEntry(key, normalizeEntry(entry), dir))
	}
	sort.SliceStable(entries, func(i, j int) bool {
		left, right := entries[i], entries[j]
		if left.FolderUseCount != right.FolderUseCount {
			return left.FolderUseCount > right.FolderUseCount
		}
		if left.UseCount != right.UseCount {
			return left.UseCount > right.UseCount
		}
		if left.LastUsedAt != right.LastUsedAt {
			return left.LastUsedAt > right.LastUsedAt
		}
		if left.CreatedAt != right.CreatedAt {
			return left.CreatedAt > right.CreatedAt
		}
		return left.Name < right.Name
	})
	return entries
}

func summarizeEntry(name string, entry VaultEntry, dir string) EntrySummary {
	return EntrySummary{
		Name:           name,
		Cmd:            entry.Cmd,
		CreatedAt:      entry.CreatedAt,
		LastUsedAt:     entry.LastUsedAt,
		UseCount:       entry.UseCount,
		FolderUseCount: folderUseCount(entry, dir),
	}
}

func folderUseCount(entry VaultEntry, dir string) int {
	if dir == "" {
		return 0
	}
	for _, usage := range entry.FolderUsage {
		if usage.Path == dir {
			return usage.UseCount
		}
	}
	return 0
}
