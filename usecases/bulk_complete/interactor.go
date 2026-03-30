package bulk_complete

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"order-assessments/contracts"
	completeorder "order-assessments/usecases/complete_order"
)

const defaultMaxConcurrency = 10

var ErrMissingCompleteUseCase = errors.New("complete order use case is nil")

type Interactor struct {
	complete      *completeorder.Interactor
	maxConcurrent int
}

type Request struct {
	OrderIDs []string
}

type BulkError struct {
	Failures map[string]error
}

func (e BulkError) Error() string {
	orderIDs := make([]string, 0, len(e.Failures))
	for id := range e.Failures {
		orderIDs = append(orderIDs, id)
	}
	sort.Strings(orderIDs)

	messages := make([]string, 0, len(orderIDs))
	for _, id := range orderIDs {
		if err := e.Failures[id]; err != nil {
			messages = append(messages, fmt.Sprintf("%s: %s", id, err.Error()))
			continue
		}
		messages = append(messages, fmt.Sprintf("%s: unknown error", id))
	}

	return fmt.Sprintf("%d order(s) failed: %s", len(orderIDs), strings.Join(messages, "; "))
}

func NewInteractor(repo contracts.OrderRepository) *Interactor {
	return &Interactor{
		complete:      completeorder.NewInteractor(repo),
		maxConcurrent: defaultMaxConcurrency,
	}
}

func (uc *Interactor) Execute(ctx context.Context, req Request) error {
	if uc == nil || uc.complete == nil {
		return ErrMissingCompleteUseCase
	}

	unique := deduplicate(req.OrderIDs)
	if len(unique) == 0 {
		return nil
	}

	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs = make(map[string]error)
	)

	sem := make(chan struct{}, uc.maxConcurrent)

	for _, orderID := range unique {
		orderID := orderID

		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			mu.Lock()
			errs[orderID] = ctx.Err()
			mu.Unlock()
			continue
		}

		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			if _, err := uc.complete.Execute(ctx, completeorder.Request{OrderID: orderID}); err != nil {
				mu.Lock()
				errs[orderID] = err
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	if len(errs) > 0 {
		return BulkError{Failures: errs}
	}

	return nil
}

// deduplicate returns a new slice with trimmed, non-empty, unique order IDs
// preserving first-seen order.
func deduplicate(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
