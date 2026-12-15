package store

import (
	"os"
	"path/filepath"
	"testing"

	"kaiboard/internal/scraper"
)

func TestManager_LinksLegacyDataToOwnerAndIsolatesOtherAccounts(t *testing.T) {
	baseDir := t.TempDir()

	// 1. Seed pre-existing legacy data in baseDir (simulating existing /mnt/data/kaiboard)
	legacyStore, err := NewStore(baseDir)
	if err != nil {
		t.Fatalf("seed NewStore: %v", err)
	}
	fxArt, ok := scraper.FixtureArticle(scraper.ExampleURL)
	if !ok {
		t.Fatal("expected example fixture article")
	}
	legacyBM, _, _ := legacyStore.SaveBookmark(fxArt, "", "", "")
	if legacyBM == nil {
		t.Fatal("expected saved legacy bookmark")
	}
	legacyStore.RecordKeystroke("E", true)

	// 2. Restart with Manager configured with owner email
	mgr, err := NewManager(baseDir, "Galfan18Kasec@Gmail.com")
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	// 3. Another user signs in FIRST -> must NOT inherit legacy data!
	guestAcc, guestStore, err := mgr.ResolveOrCreateGoogleAccount(
		"google-sub-guest-1",
		"friend@example.com",
		"Friend User",
		"https://example.com/friend.png",
	)
	if err != nil {
		t.Fatalf("ResolveOrCreateGoogleAccount(guest): %v", err)
	}
	if guestAcc.IsOwner {
		t.Fatalf("expected guest account not to be owner")
	}
	if got := len(guestStore.ListBookmarks()); got != 0 {
		t.Fatalf("expected guest store to start with 0 bookmarks, got %d", got)
	}

	// Guest saves their own bookmark (X article)
	xArt, _ := scraper.FixtureArticle(scraper.ExampleXURL)
	guestBM, _, _ := guestStore.SaveBookmark(xArt, "", "", "")
	if got := len(guestStore.ListBookmarks()); got != 1 {
		t.Fatalf("expected guest to have 1 bookmark, got %d", got)
	}

	// 4. Owner signs in -> inherits all legacy data untouched!
	ownerAcc, ownerStore, err := mgr.ResolveOrCreateGoogleAccount(
		"google-sub-owner-1",
		"galfan18kasec@gmail.com",
		"Gelaz",
		"https://example.com/owner.png",
	)
	if err != nil {
		t.Fatalf("ResolveOrCreateGoogleAccount(owner): %v", err)
	}
	if !ownerAcc.IsOwner || ownerAcc.DataDir != "." {
		t.Fatalf("expected owner account linked to '.', got %+v", ownerAcc)
	}

	ownerBookmarks := ownerStore.ListBookmarks()
	if len(ownerBookmarks) != 1 || ownerBookmarks[0].ID != legacyBM.ID {
		t.Fatalf("expected owner to inherit legacy bookmark %s, got %+v", legacyBM.ID, ownerBookmarks)
	}

	// Verify owner does NOT see guest's bookmark, and guest does NOT see owner's bookmark
	if _, _, found := ownerStore.GetBookmark(guestStore.ListBookmarks()[0].ID); found {
		t.Fatalf("owner should not see guest's bookmark")
	}
	if _, _, found := guestStore.GetBookmark(legacyBM.ID); found {
		t.Fatalf("guest should not see owner's legacy bookmark")
	}

	// Verify on-disk isolation (guest files live under users/<id>/library, owner under library)
	if _, err := os.Stat(filepath.Join(baseDir, "users", guestAcc.ID, "state.json")); err != nil {
		t.Fatalf("expected guest state.json in isolated users dir: %v", err)
	}

	// 5. Simulate process restart -> both accounts and their separate data persist!
	mgr2, err := NewManager(baseDir, "galfan18kasec@gmail.com")
	if err != nil {
		t.Fatalf("NewManager restart: %v", err)
	}
	reloadedOwnerStore, err := mgr2.StoreForAccount(ownerAcc.ID)
	if err != nil {
		t.Fatalf("StoreForAccount(owner): %v", err)
	}
	if len(reloadedOwnerStore.ListBookmarks()) != 1 || reloadedOwnerStore.ListBookmarks()[0].ID != legacyBM.ID {
		t.Fatalf("expected owner bookmark to persist across restart")
	}
	reloadedGuestStore, err := mgr2.StoreForAccount(guestAcc.ID)
	if err != nil {
		t.Fatalf("StoreForAccount(guest): %v", err)
	}
	if len(reloadedGuestStore.ListBookmarks()) != 1 || reloadedGuestStore.ListBookmarks()[0].ID != guestBM.ID {
		t.Fatalf("expected guest bookmark %s to persist across restart, got %+v", guestBM.ID, reloadedGuestStore.ListBookmarks())
	}
}
