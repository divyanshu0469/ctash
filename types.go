package ctash

const Version = "0.1.0"

// VaultEntry represents one saved single-line command stash.
type VaultEntry struct {
	Cmd         string        `json:"cmd"`
	CreatedAt   string        `json:"created_at,omitempty"`
	UpdatedAt   string        `json:"updated_at,omitempty"`
	LastUsedAt  string        `json:"last_used_at,omitempty"`
	UseCount    int           `json:"use_count,omitempty"`
	FolderUsage []FolderUsage `json:"folder_usage"`
}

// FolderUsage tracks command usage from a specific working directory.
type FolderUsage struct {
	Path       string `json:"path"`
	UseCount   int    `json:"use_count"`
	LastUsedAt string `json:"last_used_at,omitempty"`
}

// Vault represents all saved entries loaded from vault.json.
type Vault map[string]VaultEntry

// EntrySummary represents one listable vault entry.
type EntrySummary struct {
	Name           string
	Cmd            string
	CreatedAt      string
	LastUsedAt     string
	UseCount       int
	FolderUseCount int
}
