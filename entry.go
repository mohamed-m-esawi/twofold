package twofold

import (
	"errors"
	"fmt"
	"time"
)

type Operation string

const (
	OperationCredit Operation = "credit"
	OperationDebit  Operation = "debit"
)

type Entry struct {
	ID            string
	TransactionID string
	AccountID     string
	Currency      string
	Amount        int64
	Operation     Operation
	CreatedAt     time.Time
}

func ValidateEntries(entries []Entry) error {
	if len(entries) == 0 {
		return errors.New("transaction has no entries")
	}

	totals := make(map[string]int64)

	for i, e := range entries {
		if e.Amount <= 0 {
			return fmt.Errorf("entries[%d]: amount must be above zero, got %d", i, e.Amount)
		}
		switch e.Operation {
		case OperationCredit:
			totals[e.Currency] += e.Amount
		case OperationDebit:
			totals[e.Currency] -= e.Amount
		default:
			return fmt.Errorf("entries[%d]: operation must be %q or %q, got %q", i, OperationCredit, OperationDebit, e.Operation)
		}
	}

	for currency, total := range totals {
		if total != 0 {
			return fmt.Errorf("%s entries do not balance: credits minus debits is %d, want 0", currency, total)
		}
	}

	return nil
}
