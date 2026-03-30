package domain

import (
	"errors"
	"testing"
)

// -- Complete --

func TestComplete_NilReceiver(t *testing.T) {
	var o *Order
	if err := o.Complete(); !errors.Is(err, ErrNilOrder) {
		t.Fatalf("expected ErrNilOrder, got %v", err)
	}
}

func TestComplete_Pending(t *testing.T) {
	o := &Order{ID: "1", Status: OrderStatusPending}
	if err := o.Complete(); !errors.Is(err, ErrOrderNotConfirmed) {
		t.Fatalf("expected ErrOrderNotConfirmed, got %v", err)
	}
}

func TestComplete_AlreadyCompleted(t *testing.T) {
	o := &Order{ID: "1", Status: OrderStatusCompleted}
	if err := o.Complete(); !errors.Is(err, ErrOrderNotConfirmed) {
		t.Fatalf("expected ErrOrderNotConfirmed, got %v", err)
	}
}

func TestComplete_HappyPath(t *testing.T) {
	o := &Order{ID: "1", CustomerID: "cust-1", TotalCents: 1000, Status: OrderStatusConfirmed}
	if err := o.Complete(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if o.Status != OrderStatusCompleted {
		t.Fatalf("expected COMPLETED, got %s", o.Status)
	}
}

// -- TransferTo --

func TestTransferTo_NilReceiver(t *testing.T) {
	var o *Order
	if err := o.TransferTo("cust-2"); !errors.Is(err, ErrNilOrder) {
		t.Fatalf("expected ErrNilOrder, got %v", err)
	}
}

func TestTransferTo_AlreadyCompleted(t *testing.T) {
	o := &Order{ID: "1", CustomerID: "cust-1", Status: OrderStatusCompleted}
	if err := o.TransferTo("cust-2"); !errors.Is(err, ErrOrderAlreadyCompleted) {
		t.Fatalf("expected ErrOrderAlreadyCompleted, got %v", err)
	}
}

func TestTransferTo_EmptyCustomerID(t *testing.T) {
	o := &Order{ID: "1", CustomerID: "cust-1", Status: OrderStatusConfirmed}
	if err := o.TransferTo("   "); !errors.Is(err, ErrEmptyCustomerID) {
		t.Fatalf("expected ErrEmptyCustomerID, got %v", err)
	}
}

func TestTransferTo_SameCustomer(t *testing.T) {
	o := &Order{ID: "1", CustomerID: "cust-1", Status: OrderStatusConfirmed}
	if err := o.TransferTo("cust-1"); !errors.Is(err, ErrSameCustomerTransfer) {
		t.Fatalf("expected ErrSameCustomerTransfer, got %v", err)
	}
}

func TestTransferTo_HappyPath_Confirmed(t *testing.T) {
	o := &Order{ID: "1", CustomerID: "cust-1", TotalCents: 500, Status: OrderStatusConfirmed}
	if err := o.TransferTo("cust-2"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if o.CustomerID != "cust-2" {
		t.Fatalf("expected CustomerID cust-2, got %s", o.CustomerID)
	}
}

func TestTransferTo_HappyPath_Pending(t *testing.T) {
	o := &Order{ID: "1", CustomerID: "cust-1", Status: OrderStatusPending}
	if err := o.TransferTo("cust-2"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if o.CustomerID != "cust-2" {
		t.Fatalf("expected CustomerID cust-2, got %s", o.CustomerID)
	}
}

func TestTransferTo_TrimsWhitespace(t *testing.T) {
	o := &Order{ID: "1", CustomerID: "cust-1", Status: OrderStatusPending}
	if err := o.TransferTo("  cust-2  "); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if o.CustomerID != "cust-2" {
		t.Fatalf("expected CustomerID cust-2, got %s", o.CustomerID)
	}
}
