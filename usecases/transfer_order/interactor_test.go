package transfer_order

import (
	"context"
	"errors"
	"testing"

	"order-assessments/contracts"
	"order-assessments/domain"
)

// txStubRepo satisfies both contracts.TransactionalOrderRepository and
// contracts.OrderRepository. RunInTransaction calls fn with itself so that
// all reads and writes inside the transaction hit the same stub.
type txStubRepo struct {
	order          *domain.Order
	retrieveErr    error
	updateErr      error
	auditErr       error
	updatedOrder   *domain.Order
	auditLogCalled bool
}

func (s *txStubRepo) Retrieve(_ context.Context, _ string) (*domain.Order, error) {
	return s.order, s.retrieveErr
}

func (s *txStubRepo) Update(_ context.Context, o *domain.Order) error {
	s.updatedOrder = o
	return s.updateErr
}

func (s *txStubRepo) CreateAuditLog(_ context.Context, _ domain.AuditLog) error {
	s.auditLogCalled = true
	return s.auditErr
}

func (s *txStubRepo) RunInTransaction(ctx context.Context, fn func(context.Context, contracts.OrderRepository) error) error {
	return fn(ctx, s)
}

func TestTransfer_NilInteractor(t *testing.T) {
	var uc *Interactor
	if err := uc.Execute(context.Background(), Request{}); !errors.Is(err, ErrMissingTransferOrderRepo) {
		t.Fatalf("expected ErrMissingTransferOrderRepo, got %v", err)
	}
}

func TestTransfer_NilRepo(t *testing.T) {
	uc := &Interactor{repo: nil}
	if err := uc.Execute(context.Background(), Request{}); !errors.Is(err, ErrMissingTransferOrderRepo) {
		t.Fatalf("expected ErrMissingTransferOrderRepo, got %v", err)
	}
}

func TestTransfer_EmptyOrderID(t *testing.T) {
	uc := NewInteractor(&txStubRepo{})
	err := uc.Execute(context.Background(), Request{FromCustomerID: "a", ToCustomerID: "b"})
	if !errors.Is(err, ErrEmptyTransferOrderID) {
		t.Fatalf("expected ErrEmptyTransferOrderID, got %v", err)
	}
}

func TestTransfer_EmptyFromCustomerID(t *testing.T) {
	uc := NewInteractor(&txStubRepo{})
	err := uc.Execute(context.Background(), Request{OrderID: "o", ToCustomerID: "b"})
	if !errors.Is(err, ErrEmptyFromCustomerID) {
		t.Fatalf("expected ErrEmptyFromCustomerID, got %v", err)
	}
}

func TestTransfer_EmptyToCustomerID(t *testing.T) {
	uc := NewInteractor(&txStubRepo{})
	err := uc.Execute(context.Background(), Request{OrderID: "o", FromCustomerID: "a"})
	if !errors.Is(err, ErrEmptyToCustomerID) {
		t.Fatalf("expected ErrEmptyToCustomerID, got %v", err)
	}
}

func TestTransfer_RetrieveError(t *testing.T) {
	stub := &txStubRepo{retrieveErr: errors.New("db down")}
	uc := NewInteractor(stub)
	err := uc.Execute(context.Background(), Request{OrderID: "o", FromCustomerID: "a", ToCustomerID: "b"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestTransfer_WrongOwner(t *testing.T) {
	stub := &txStubRepo{
		order: &domain.Order{ID: "o", CustomerID: "other-cust", Status: domain.OrderStatusConfirmed},
	}
	uc := NewInteractor(stub)
	err := uc.Execute(context.Background(), Request{OrderID: "o", FromCustomerID: "cust-1", ToCustomerID: "cust-2"})
	if err == nil {
		t.Fatal("expected error for wrong owner, got nil")
	}
}

func TestTransfer_AlreadyCompleted(t *testing.T) {
	stub := &txStubRepo{
		order: &domain.Order{ID: "o", CustomerID: "cust-1", Status: domain.OrderStatusCompleted},
	}
	uc := NewInteractor(stub)
	err := uc.Execute(context.Background(), Request{OrderID: "o", FromCustomerID: "cust-1", ToCustomerID: "cust-2"})
	if !errors.Is(err, domain.ErrOrderAlreadyCompleted) {
		t.Fatalf("expected ErrOrderAlreadyCompleted, got %v", err)
	}
}

func TestTransfer_UpdateError(t *testing.T) {
	stub := &txStubRepo{
		order:     &domain.Order{ID: "o", CustomerID: "cust-1", Status: domain.OrderStatusConfirmed},
		updateErr: errors.New("update failed"),
	}
	uc := NewInteractor(stub)
	err := uc.Execute(context.Background(), Request{OrderID: "o", FromCustomerID: "cust-1", ToCustomerID: "cust-2"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestTransfer_AuditLogError(t *testing.T) {
	stub := &txStubRepo{
		order:    &domain.Order{ID: "o", CustomerID: "cust-1", Status: domain.OrderStatusConfirmed},
		auditErr: errors.New("audit failed"),
	}
	uc := NewInteractor(stub)
	err := uc.Execute(context.Background(), Request{OrderID: "o", FromCustomerID: "cust-1", ToCustomerID: "cust-2"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestTransfer_HappyPath(t *testing.T) {
	stub := &txStubRepo{
		order: &domain.Order{
			ID:         "o",
			CustomerID: "cust-1",
			TotalCents: 999,
			Status:     domain.OrderStatusConfirmed,
		},
	}
	uc := NewInteractor(stub)
	err := uc.Execute(context.Background(), Request{OrderID: "o", FromCustomerID: "cust-1", ToCustomerID: "cust-2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stub.updatedOrder == nil {
		t.Fatal("expected Update to have been called")
	}
	if stub.updatedOrder.CustomerID != "cust-2" {
		t.Fatalf("expected updated CustomerID cust-2, got %s", stub.updatedOrder.CustomerID)
	}
	if !stub.auditLogCalled {
		t.Fatal("expected CreateAuditLog to have been called")
	}
}
