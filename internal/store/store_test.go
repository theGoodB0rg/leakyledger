package store_test

import (
	"context"
	"testing"

	"github.com/theGoodB0rg/leakyledger/internal/store"
)

func newStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

// The money-path fix: the same reference credits exactly once.
func TestCreditIdempotent(t *testing.T) {
	st := newStore(t)
	ctx := context.Background()
	id, err := st.CreateUser(ctx, "a@lab", "h", "s", false)
	if err != nil {
		t.Fatal(err)
	}

	ok1, err := st.CreditIdempotent(ctx, id, 100000, "REF-1", "top-up")
	if err != nil || !ok1 {
		t.Fatalf("first credit should apply, got ok=%v err=%v", ok1, err)
	}
	ok2, err := st.CreditIdempotent(ctx, id, 100000, "REF-1", "top-up")
	if err != nil || ok2 {
		t.Fatalf("duplicate reference must not credit again, got ok=%v err=%v", ok2, err)
	}

	bal, _ := st.Balance(ctx, id)
	if bal != 100000 {
		t.Fatalf("balance = %d, want 100000 (credited once)", bal)
	}
}

// The non-idempotent (vulnerable) path credits on every call — the bug.
func TestCreditVulnerableDoubles(t *testing.T) {
	st := newStore(t)
	ctx := context.Background()
	id, _ := st.CreateUser(ctx, "b@lab", "h", "s", false)
	_ = st.Credit(ctx, id, 100000, "credit", "webhook", "REF-9", "")
	_ = st.Credit(ctx, id, 100000, "credit", "webhook", "REF-9", "")
	if bal, _ := st.Balance(ctx, id); bal != 200000 {
		t.Fatalf("vulnerable path should double-credit to 200000, got %d", bal)
	}
}

func TestTransferInsufficientFunds(t *testing.T) {
	st := newStore(t)
	ctx := context.Background()
	from, _ := st.CreateUser(ctx, "from@lab", "h", "s", false)
	to, _ := st.CreateUser(ctx, "to@lab", "h", "s", false)
	if err := st.Transfer(ctx, from, to, 5000, "x"); err == nil {
		t.Fatal("transfer with no balance should fail")
	}
}
