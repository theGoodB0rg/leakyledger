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

func mkUser(t *testing.T, st *store.Store, tenant, email string) int64 {
	t.Helper()
	id, err := st.CreateUser(context.Background(), tenant, email, "h", "s", false, "")
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestCreditIdempotent(t *testing.T) {
	st := newStore(t)
	ctx := context.Background()
	id := mkUser(t, st, "t1", "a@lab")

	ok1, _ := st.CreditIdempotent(ctx, "t1", id, 100000, "REF-1", "top-up")
	ok2, _ := st.CreditIdempotent(ctx, "t1", id, 100000, "REF-1", "top-up")
	if !ok1 || ok2 {
		t.Fatalf("idempotent credit: first=%v second=%v, want true/false", ok1, ok2)
	}
	if bal, _ := st.Balance(ctx, "t1", id); bal != 100000 {
		t.Fatalf("balance=%d, want 100000", bal)
	}
}

func TestCreditVulnerableDoubles(t *testing.T) {
	st := newStore(t)
	ctx := context.Background()
	id := mkUser(t, st, "t1", "b@lab")
	_ = st.Credit(ctx, "t1", id, 100000, "credit", "webhook", "REF-9", "")
	_ = st.Credit(ctx, "t1", id, 100000, "credit", "webhook", "REF-9", "")
	if bal, _ := st.Balance(ctx, "t1", id); bal != 200000 {
		t.Fatalf("vulnerable double-credit: balance=%d, want 200000", bal)
	}
}

// Isolation: a user in tenant A is invisible from tenant B.
func TestTenantIsolation(t *testing.T) {
	st := newStore(t)
	ctx := context.Background()
	idA := mkUser(t, st, "ta", "same@lab")
	_ = mkUser(t, st, "tb", "same@lab") // same email, different tenant — allowed

	if _, err := st.UserByID(ctx, "tb", idA); err != store.ErrNotFound {
		t.Fatalf("tenant B should not see tenant A's user, got %v", err)
	}
	// A webhook ref seen in A is new again in B.
	first, _ := st.MarkWebhookSeen(ctx, "ta", "R")
	firstB, _ := st.MarkWebhookSeen(ctx, "tb", "R")
	if !first || !firstB {
		t.Fatal("webhook refs must be isolated per tenant")
	}
}

func TestSolves(t *testing.T) {
	st := newStore(t)
	ctx := context.Background()
	first, _ := st.RecordSolve(ctx, "t1", "idor")
	again, _ := st.RecordSolve(ctx, "t1", "idor")
	if !first || again {
		t.Fatalf("RecordSolve: first=%v again=%v, want true/false", first, again)
	}
	solved, _ := st.SolvedIDs(ctx, "t1")
	if _, ok := solved["idor"]; !ok {
		t.Fatal("idor should be recorded")
	}
}

func TestTransferInsufficientFunds(t *testing.T) {
	st := newStore(t)
	ctx := context.Background()
	from := mkUser(t, st, "t1", "from@lab")
	to := mkUser(t, st, "t1", "to@lab")
	if err := st.Transfer(ctx, "t1", from, to, 5000, "x"); err == nil {
		t.Fatal("transfer with no balance should fail")
	}
}
