package complete_order

import (
	"context"
	"errors"
	"testing"

	"order-assessments/domain"
)

type stubOrderRepo struct {
	order       *domain.Order
	retrieveErr error
	updateErr   error
	updated     *domain.Order
}

func (s *stubOrderRepo) Retrieve(_ context.Context, _ string) (*domain.Order, error) {
	return s.order, s.retrieveErr
}

func (s *stubOrderRepo) Update(_ context.Context, o *domain.Order) error {
	s.updated = o
	return s.updateErr
}

func (s *stubOrderRepo) CreateAuditLog(_ context.Context, _ domain.AuditLog) error {
	return nil
}

func TestExecute_NilInteractor(t *testing.T) {
	var uc *Interactor
	_, err := uc.Execute(context.Background(), Request{OrderID: "x"})
	if !errors.Is(err, ErrMissingOrderRepo) {
		t.Fatalf("expected ErrMissingOrderRepo, got %v", err)
	}
}

func TestExecute_NilRepo(t *testing.T) {
	uc := &Interactor{repo: nil}
	_, err := uc.Execute(context.Background(), Request{OrderID: "x"})
	if !errors.Is(err, ErrMissingOrderRepo) {
		t.Fatalf("expected ErrMissingOrderRepo, got %v", err)
	}
}

func TestExecute_EmptyOrderID(t *testing.T) {
	uc := NewInteractor(&stubOrderRepo{})
	_, err := uc.Execute(context.Background(), Request{OrderID: "   "})
	if !errors.Is(err, ErrEmptyOrderID) {
		t.Fatalf("expected ErrEmptyOrderID, got %v", err)
	}
}

func TestExecute_RetrieveError(t *testing.T) {
	stub := &stubOrderRepo{retrieveErr: errors.New("db down")}
	uc := NewInteractor(stub)
	_, err := uc.Execute(context.Background(), Request{OrderID: "order-1"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestExecute_OrderNotConfirmed(t *testing.T) {
	stub := &stubOrderRepo{
		order: &domain.Order{ID: "order-1", Status: domain.OrderStatusPending},
	}
	uc := NewInteractor(stub)
	_, err := uc.Execute(context.Background(), Request{OrderID: "order-1"})
	if !errors.Is(err, domain.ErrOrderNotConfirmed) {
		t.Fatalf("expected ErrOrderNotConfirmed, got %v", err)
	}
}

func TestExecute_UpdateError(t *testing.T) {
	stub := &stubOrderRepo{
		order:     &domain.Order{ID: "order-1", Status: domain.OrderStatusConfirmed},
		updateErr: errors.New("disk full"),
	}
	uc := NewInteractor(stub)
	_, err := uc.Execute(context.Background(), Request{OrderID: "order-1"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestExecute_HappyPath(t *testing.T) {
	stub := &stubOrderRepo{
		order: &domain.Order{
			ID:         "order-1",
			CustomerID: "cust-1",
			TotalCents: 2000,
			Status:     domain.OrderStatusConfirmed,
		},
	}
	uc := NewInteractor(stub)
	got, err := uc.Execute(context.Background(), Request{OrderID: "  order-1  "})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Status != domain.OrderStatusCompleted {
		t.Fatalf("expected COMPLETED, got %s", got.Status)
	}
	if stub.updated == nil || stub.updated.Status != domain.OrderStatusCompleted {
		t.Fatal("expected Update to have been called with completed order")
	}
}
