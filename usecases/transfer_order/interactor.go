package transfer_order

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"order-assessments/contracts"
	"order-assessments/domain"
)

var (
	ErrEmptyTransferOrderID     = errors.New("order id cannot be empty")
	ErrEmptyFromCustomerID      = errors.New("from customer id cannot be empty")
	ErrEmptyToCustomerID        = errors.New("to customer id cannot be empty")
	ErrMissingTransferOrderRepo = errors.New("transactional order repository is nil")
)

type Interactor struct {
	repo contracts.TransactionalOrderRepository
}

type Request struct {
	OrderID        string
	FromCustomerID string
	ToCustomerID   string
}

func NewInteractor(repo contracts.TransactionalOrderRepository) *Interactor {
	return &Interactor{repo: repo}
}

func (uc *Interactor) Execute(ctx context.Context, req Request) error {
	if uc == nil || uc.repo == nil {
		return ErrMissingTransferOrderRepo
	}

	req.OrderID = strings.TrimSpace(req.OrderID)
	req.FromCustomerID = strings.TrimSpace(req.FromCustomerID)
	req.ToCustomerID = strings.TrimSpace(req.ToCustomerID)

	switch {
	case req.OrderID == "":
		return ErrEmptyTransferOrderID
	case req.FromCustomerID == "":
		return ErrEmptyFromCustomerID
	case req.ToCustomerID == "":
		return ErrEmptyToCustomerID
	}

	return uc.repo.RunInTransaction(ctx, func(ctx context.Context, repo contracts.OrderRepository) error {
		order, err := repo.Retrieve(ctx, req.OrderID)
		if err != nil {
			return fmt.Errorf("retrieve order %q: %w", req.OrderID, err)
		}
		if order == nil {
			return fmt.Errorf("retrieve order %q: repository returned nil order", req.OrderID)
		}

		if order.CustomerID != req.FromCustomerID {
			return fmt.Errorf(
				"order %q belongs to customer %q, not %q",
				order.ID,
				order.CustomerID,
				req.FromCustomerID,
			)
		}

		if err := order.TransferTo(req.ToCustomerID); err != nil {
			return fmt.Errorf("transfer order %q: %w", order.ID, err)
		}

		audit := domain.AuditLog{
			OrderID:        order.ID,
			FromCustomerID: req.FromCustomerID,
			ToCustomerID:   req.ToCustomerID,
			Event:          "order_transferred",
			AmountCents:    order.TotalCents,
			CreatedAt:      time.Now().UTC(),
		}

		if err := repo.Update(ctx, order); err != nil {
			return fmt.Errorf("update order %q: %w", order.ID, err)
		}

		if err := repo.CreateAuditLog(ctx, audit); err != nil {
			return fmt.Errorf("create audit log for order %q: %w", order.ID, err)
		}

		return nil
	})
}
