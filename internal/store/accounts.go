package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// LocalAccountID is used when authentication is disabled (single local workspace).
const LocalAccountID = "local"

// OwnerAccountID is used for the configured owner account that inherits legacy root data.
const OwnerAccountID = "owner"

// Account represents a Google-authenticated user (or local workspace) with its own isolated store.
type Account struct {
	ID          string `json:"id"`
	GoogleSub   string `json:"googleSub,omitempty"`
	Email       string `json:"email"`
	Name        string `json:"name"`
	Picture     string `json:"picture,omitempty"`
	DataDir     string `json:"dataDir"` // "." for legacy/owner root dir, or "users/<id>"
	IsOwner     bool   `json:"isOwner"`
	CreatedAt   int64  `json:"createdAt"`
	LastLoginAt int64  `json:"lastLoginAt"`
}

type accountRegistry struct {
	Accounts []Account `json:"accounts"`
}

// Manager coordinates isolated per-account Store instances while linking legacy
// root data (state.json + library/) to the configured owner email with zero data loss.
type Manager struct {
	mu           sync.RWMutex
	baseDir      string
	ownerEmail   string
	accountsPath string
	accounts     map[string]*Account // keyed by Account.ID
	stores       map[string]*Store   // keyed by Account.ID
	rootStore    *Store
}

// NewManager initializes the root store (preserving startup snapshots and fail-fast
// corruption checks) and loads the persisted accounts registry if present.
func NewManager(baseDir, ownerEmail string) (*Manager, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create base data dir: %w", err)
	}

	rootStore, err := NewStore(baseDir)
	if err != nil {
		return nil, err
	}

	m := &Manager{
		baseDir:      baseDir,
		ownerEmail:   normalizeEmail(ownerEmail),
		accountsPath: filepath.Join(baseDir, "accounts.json"),
		accounts:     make(map[string]*Account),
		stores:       make(map[string]*Store),
		rootStore:    rootStore,
	}

	if err := m.loadRegistry(); err != nil {
		return nil, fmt.Errorf("failed to load accounts registry: %w", err)
	}

	return m, nil
}

// LocalStore returns the root store used when auth is disabled.
func (m *Manager) LocalStore() *Store {
	return m.rootStore
}

// OwnerEmail returns the normalized owner email configured to inherit legacy data.
func (m *Manager) OwnerEmail() string {
	return m.ownerEmail
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func deriveAccountID(googleSub, email string) string {
	seed := strings.TrimSpace(googleSub)
	if seed == "" {
		seed = normalizeEmail(email)
	}
	sum := sha256.Sum256([]byte("kaiboard-account:" + seed))
	return "u-" + hex.EncodeToString(sum[:8])
}

func (m *Manager) loadRegistry() error {
	data, err := os.ReadFile(m.accountsPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var reg accountRegistry
	if err := json.Unmarshal(data, &reg); err != nil {
		return err
	}
	for i := range reg.Accounts {
		acc := reg.Accounts[i]
		if acc.ID == "" {
			continue
		}
		acc.Email = normalizeEmail(acc.Email)
		if acc.DataDir == "" {
			if acc.IsOwner {
				acc.DataDir = "."
			} else {
				acc.DataDir = filepath.ToSlash(filepath.Join("users", acc.ID))
			}
		}
		cp := acc
		m.accounts[acc.ID] = &cp
	}
	return nil
}

func (m *Manager) saveRegistryLocked() error {
	reg := accountRegistry{
		Accounts: make([]Account, 0, len(m.accounts)),
	}
	for _, acc := range m.accounts {
		reg.Accounts = append(reg.Accounts, *acc)
	}
	data, err := json.MarshalIndent(reg, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(m.accountsPath, data, 0o600)
}

func (m *Manager) hasRootOwnerLocked() bool {
	for _, acc := range m.accounts {
		if acc.DataDir == "." || acc.IsOwner {
			return true
		}
	}
	return false
}

// ResolveOrCreateGoogleAccount finds or provisions an account for a verified Google profile.
// If the email matches OwnerEmail and no account owns the legacy root data yet, this links
// the existing root state.json and library/ directly to the owner's account without removing
// or migrating any files. Every other account receives its own isolated users/<id>/ directory.
func (m *Manager) ResolveOrCreateGoogleAccount(googleSub, email, name, picture string) (*Account, *Store, error) {
	normEmail := normalizeEmail(email)
	googleSub = strings.TrimSpace(googleSub)
	name = strings.TrimSpace(name)
	picture = strings.TrimSpace(picture)

	if normEmail == "" && googleSub == "" {
		return nil, nil, errors.New("google profile missing subject and email")
	}
	if name == "" {
		name = normEmail
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now().Unix()

	// 1. Match by immutable Google subject first
	var matched *Account
	if googleSub != "" {
		for _, acc := range m.accounts {
			if acc.GoogleSub == googleSub {
				matched = acc
				break
			}
		}
	}

	// 2. Fallback match by normalized email
	if matched == nil && normEmail != "" {
		for _, acc := range m.accounts {
			if acc.Email == normEmail {
				matched = acc
				break
			}
		}
	}

	if matched != nil {
		if googleSub != "" && matched.GoogleSub == "" {
			matched.GoogleSub = googleSub
		}
		if normEmail != "" {
			matched.Email = normEmail
		}
		if name != "" {
			matched.Name = name
		}
		if picture != "" {
			matched.Picture = picture
		}
		matched.LastLoginAt = now
		if err := m.saveRegistryLocked(); err != nil {
			return nil, nil, fmt.Errorf("failed to persist account update: %w", err)
		}
		s, err := m.loadStoreLocked(matched)
		if err != nil {
			return nil, nil, err
		}
		cp := *matched
		return &cp, s, nil
	}

	// 3. Provision a new account
	isOwner := m.ownerEmail != "" && normEmail == m.ownerEmail && !m.hasRootOwnerLocked()
	var acc *Account
	if isOwner {
		acc = &Account{
			ID:          OwnerAccountID,
			GoogleSub:   googleSub,
			Email:       normEmail,
			Name:        name,
			Picture:     picture,
			DataDir:     ".",
			IsOwner:     true,
			CreatedAt:   now,
			LastLoginAt: now,
		}
	} else {
		id := deriveAccountID(googleSub, normEmail)
		acc = &Account{
			ID:          id,
			GoogleSub:   googleSub,
			Email:       normEmail,
			Name:        name,
			Picture:     picture,
			DataDir:     filepath.ToSlash(filepath.Join("users", id)),
			IsOwner:     false,
			CreatedAt:   now,
			LastLoginAt: now,
		}
	}

	s, err := m.loadStoreLocked(acc)
	if err != nil {
		return nil, nil, err
	}

	m.accounts[acc.ID] = acc
	if err := m.saveRegistryLocked(); err != nil {
		return nil, nil, fmt.Errorf("failed to persist new account: %w", err)
	}

	cp := *acc
	return &cp, s, nil
}

// GetAccount looks up an account by its internal ID.
func (m *Manager) GetAccount(accountID string) (*Account, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	acc, ok := m.accounts[accountID]
	if !ok {
		return nil, false
	}
	cp := *acc
	return &cp, true
}

// StoreForAccount returns the isolated Store for a known account ID.
func (m *Manager) StoreForAccount(accountID string) (*Store, error) {
	if accountID == "" || accountID == LocalAccountID {
		return m.rootStore, nil
	}

	m.mu.RLock()
	if s, ok := m.stores[accountID]; ok {
		m.mu.RUnlock()
		return s, nil
	}
	acc, ok := m.accounts[accountID]
	m.mu.RUnlock()
	if !ok {
		return nil, errors.New("account not found")
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	return m.loadStoreLocked(acc)
}

func (m *Manager) loadStoreLocked(acc *Account) (*Store, error) {
	if s, ok := m.stores[acc.ID]; ok {
		return s, nil
	}
	if acc.DataDir == "." {
		m.stores[acc.ID] = m.rootStore
		return m.rootStore, nil
	}
	fullDir := filepath.Join(m.baseDir, filepath.FromSlash(acc.DataDir))
	s, err := NewStore(fullDir)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize store for account %s: %w", acc.ID, err)
	}
	m.stores[acc.ID] = s
	return s, nil
}

// ResetForTest resets a specific account's store (or all accounts when resetAllAccounts is true).
// Intended strictly for E2E test isolation.
func (m *Manager) ResetForTest(accountID string, resetAllAccounts bool) UserState {
	m.mu.Lock()
	defer m.mu.Unlock()

	if resetAllAccounts {
		for id, s := range m.stores {
			if s != m.rootStore {
				s.ResetAll()
			}
			delete(m.stores, id)
		}
		m.accounts = make(map[string]*Account)
		_ = os.RemoveAll(filepath.Join(m.baseDir, "users"))
		_ = os.Remove(m.accountsPath)
		return m.rootStore.ResetAll()
	}

	if accountID == "" || accountID == LocalAccountID {
		return m.rootStore.ResetAll()
	}
	if acc, ok := m.accounts[accountID]; ok {
		if s, err := m.loadStoreLocked(acc); err == nil {
			return s.ResetAll()
		}
	}
	return m.rootStore.ResetAll()
}
