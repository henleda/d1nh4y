package policy

import "testing"

func TestInMemoryStoreCreateAndGet(t *testing.T) {
	store := NewInMemoryStore()

	input := Policy{
		Name:        "test policy",
		Description: "unit test",
		IR:          map[string]any{"selectors": []string{"example"}},
		Tags:        map[string]string{"env": "test"},
	}

	created, err := store.Create(input)
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if created.ID == "" {
		t.Fatalf("expected generated ID, got empty string")
	}

	retrieved, err := store.Get(created.ID)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}

	if retrieved.Name != input.Name {
		t.Errorf("expected name %q, got %q", input.Name, retrieved.Name)
	}
	if retrieved.Version != 1 {
		t.Errorf("expected version 1, got %d", retrieved.Version)
	}
}

func TestInMemoryStoreDelete(t *testing.T) {
	store := NewInMemoryStore()

	created, err := store.Create(Policy{Name: "delete-me", IR: map[string]any{}})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if err := store.Delete(created.ID); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}

	if _, err := store.Get(created.ID); err == nil {
		t.Fatalf("expected error when retrieving deleted policy")
	}
}

func TestInMemoryStoreList(t *testing.T) {
	store := NewInMemoryStore()

	_, err := store.Create(Policy{Name: "one", IR: map[string]any{}})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	policies, err := store.List()
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}

	if len(policies) != 1 {
		t.Fatalf("expected 1 policy, got %d", len(policies))
	}
}
