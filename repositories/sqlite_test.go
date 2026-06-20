package repositories

import (
	"testing"
)

func newTestStore(t *testing.T) *SQLiteStore {
	t.Helper()
	store, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal("NewSQLiteStore:", err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func TestSQLiteStore_InsertAndExists(t *testing.T) {
	store := newTestStore(t)

	exists, err := store.Exists(100)
	if err != nil {
		t.Fatal("Exists:", err)
	}
	if exists {
		t.Error("expected product 100 to not exist initially")
	}

	if err := store.Insert(100, "Test Car", "December 15, 2025", "29.99"); err != nil {
		t.Fatal("Insert:", err)
	}

	exists, err = store.Exists(100)
	if err != nil {
		t.Fatal("Exists:", err)
	}
	if !exists {
		t.Error("expected product 100 to exist after insert")
	}
}

func TestSQLiteStore_NeedsNotification(t *testing.T) {
	store := newTestStore(t)

	if err := store.Insert(200, "Car A", "Jan 1, 2026", "24.99"); err != nil {
		t.Fatal("Insert:", err)
	}

	needed, err := store.NeedsNotification(200)
	if err != nil {
		t.Fatal("NeedsNotification:", err)
	}
	if !needed {
		t.Error("new product should need notification")
	}

	if err := store.MarkNotified([]int64{200}); err != nil {
		t.Fatal("MarkNotified:", err)
	}

	needed, err = store.NeedsNotification(200)
	if err != nil {
		t.Fatal("NeedsNotification:", err)
	}
	if needed {
		t.Error("notified product should not need notification")
	}
}

func TestSQLiteStore_HasChanged(t *testing.T) {
	store := newTestStore(t)

	if err := store.Insert(300, "Car B", "Jan 1, 2026", "24.99"); err != nil {
		t.Fatal("Insert:", err)
	}

	changed, err := store.HasChanged(300, "Jan 1, 2026", "24.99")
	if err != nil {
		t.Fatal("HasChanged:", err)
	}
	if changed {
		t.Error("same data should not be considered changed")
	}

	changed, err = store.HasChanged(300, "Feb 1, 2026", "24.99")
	if err != nil {
		t.Fatal("HasChanged:", err)
	}
	if !changed {
		t.Error("different date should be considered changed")
	}

	changed, err = store.HasChanged(300, "Jan 1, 2026", "29.99")
	if err != nil {
		t.Fatal("HasChanged:", err)
	}
	if !changed {
		t.Error("different price should be considered changed")
	}
}

func TestSQLiteStore_HasChanged_NonExistent(t *testing.T) {
	store := newTestStore(t)

	changed, err := store.HasChanged(999, "any date", "any price")
	if err != nil {
		t.Fatal("HasChanged:", err)
	}
	if !changed {
		t.Error("non-existent product should be considered changed")
	}
}

func TestSQLiteStore_UpdateDataResetsNotified(t *testing.T) {
	store := newTestStore(t)

	if err := store.Insert(400, "Car C", "Jan 1, 2026", "24.99"); err != nil {
		t.Fatal("Insert:", err)
	}
	if err := store.MarkNotified([]int64{400}); err != nil {
		t.Fatal("MarkNotified:", err)
	}

	needed, _ := store.NeedsNotification(400)
	if needed {
		t.Fatal("expected notified=1 after MarkNotified")
	}

	if err := store.UpdateData(400, "Feb 1, 2026", "29.99"); err != nil {
		t.Fatal("UpdateData:", err)
	}

	needed, err := store.NeedsNotification(400)
	if err != nil {
		t.Fatal("NeedsNotification:", err)
	}
	if !needed {
		t.Error("after UpdateData, product should need re-notification")
	}
}

func TestSQLiteStore_MarkNotifiedMultiple(t *testing.T) {
	store := newTestStore(t)

	for _, id := range []int64{500, 501, 502} {
		if err := store.Insert(id, "Car", "date", "price"); err != nil {
			t.Fatal("Insert:", err)
		}
	}

	if err := store.MarkNotified([]int64{500, 501, 502}); err != nil {
		t.Fatal("MarkNotified:", err)
	}

	for _, id := range []int64{500, 501, 502} {
		needed, _ := store.NeedsNotification(id)
		if needed {
			t.Errorf("product %d should be notified after MarkNotified", id)
		}
	}
}
