package bulk_complete

import (
	"context"
	"errors"
	"sync"
	"testing"

	"order-assessments/domain"
)

// memRepo is a thread-safe in-memory stub of contracts.OrderRepository.
type memRepo struct {
	mu     sync.Mutex
	orders map[string]*domain.Order
}

func newMemRepo(orders ...*domain.Order) *memRepo {
	m := &memRepo{orders: make(map[string]*domain.Order)}
	for _, o := range orders {
		cp := *o
		m.orders[o.ID] = &cp
	}
	return m
}

func (m *memRepo) Retrieve(_ context.Context, id string) (*domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.orders[id]
	if !ok {
		return nil, errors.New("not found: " + id)
	}
	cp := *o
	return &cp, nil
}

func (m *memRepo) Update(_ context.Context, o *domain.Order) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.orders[o.ID]; !ok {
		return errors.New("not found: " + o.ID)
	}
	cp := *o
	m.orders[o.ID] = &cp
	return nil
}

func (m *memRepo) CreateAuditLog(_ context.Context, _ domain.AuditLog) error {
	return nil
}

func TestBulkExecute_NilInteractor(t *testing.T) {
	var uc *Interactor
	err := uc.Execute(context.Background(), Request{OrderIDs: []string{"x"}})
	if !errors.Is(err, ErrMissingCompleteUseCase) {
		t.Fatalf("expected ErrMissingCompleteUseCase, got %v", err)
	}
}

func TestBulkExecute_EmptyRequest(t *testing.T) {
	uc := NewInteractor(newMemRepo())
	if err := uc.Execute(context.Background(), Request{}); err != nil {
		t.Fatalf("unexpected error for empty request: %v", err)
	}
}

func TestBulkExecute_BlankIDsSkipped(t *testing.T) {
	uc := NewInteractor(newMemRepo())
	err := uc.Execute(context.Background(), Request{OrderIDs: []string{"", "  ", ""}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBulkExecute_HappyPath(t *testing.T) {
	repo := newMemRepo(
		&domain.Order{ID: "o1", Status: domain.OrderStatusConfirmed},
		&domain.Order{ID: "o2", Status: domain.OrderStatusConfirmed},
	)
	uc := NewInteractor(repo)
	if err := uc.Execute(context.Background(), Request{OrderIDs: []string{"o1", "o2"}}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, id := range []string{"o1", "o2"} {
		o, _ := repo.Retrieve(context.Background(), id)
		if o.Status != domain.OrderStatusCompleted {
			t.Fatalf("expected %s COMPLETED, got %s", id, o.Status)
		}
	}
}

func TestBulkExecute_PartialFailure(t *testing.T) {
	// o1 is CONFIRMED (will succeed), o2 is PENDING (Complete will fail)
	repo := newMemRepo(
		&domain.Order{ID: "o1", Status: domain.OrderStatusConfirmed},
		&domain.Order{ID: "o2", Status: domain.OrderStatusPending},
	)
	uc := NewInteractor(repo)
	err := uc.Execute(context.Background(), Request{OrderIDs: []string{"o1", "o2"}})
	if err == nil {
		t.Fatal("expected BulkError, got nil")
	}
	var bulkErr BulkError
	if !errors.As(err, &bulkErr) {
		t.Fatalf("expected BulkError, got %T: %v", err, err)
	}
	if _, failed := bulkErr.Failures["o2"]; !failed {
		t.Fatal("expected o2 in failures")
	}
	if _, failed := bulkErr.Failures["o1"]; failed {
		t.Fatal("expected o1 not in failures")
	}
}

func TestBulkExecute_Deduplication(t *testing.T) {
	repo := newMemRepo(
		&domain.Order{ID: "o1", Status: domain.OrderStatusConfirmed},
	)
	uc := NewInteractor(repo)
	// o1 appears twice; after dedup it should be processed once and succeed
	err := uc.Execute(context.Background(), Request{OrderIDs: []string{"o1", "o1"}})
	if err != nil {
		t.Fatalf("expected no error after dedup, got %v", err)
	}
	o, _ := repo.Retrieve(context.Background(), "o1")
	if o.Status != domain.OrderStatusCompleted {
		t.Fatalf("expected COMPLETED, got %s", o.Status)
	}
}

func TestBulkError_Error_Deterministic(t *testing.T) {
	err := BulkError{
		Failures: map[string]error{
			"ord-b": errors.New("err b"),
			"ord-a": errors.New("err a"),
		},
	}
	got := err.Error()
	want := "2 order(s) failed: ord-a: err a; ord-b: err b"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
