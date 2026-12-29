package twofold

import "testing"

func TestValidateEntries(t *testing.T) {
	tests := []struct {
		name    string
		entries []Entry
		wantErr bool
	}{
		{
			name: "simple transfer",
			entries: []Entry{
				{AccountID: "alice", Currency: "USD", Amount: 4000, Operation: OperationDebit},
				{AccountID: "bob", Currency: "USD", Amount: 4000, Operation: OperationCredit},
			},
			wantErr: false,
		},
		{
			name: "one debit split into two credits",
			entries: []Entry{
				{AccountID: "alice", Currency: "USD", Amount: 4000, Operation: OperationDebit},
				{AccountID: "bob", Currency: "USD", Amount: 3000, Operation: OperationCredit},
				{AccountID: "fees", Currency: "USD", Amount: 1000, Operation: OperationCredit},
			},
			wantErr: false,
		},
		{
			name:    "no entries",
			entries: []Entry{},
			wantErr: true,
		},
		{
			name: "debit without credit",
			entries: []Entry{
				{AccountID: "alice", Currency: "USD", Amount: 4000, Operation: OperationDebit},
			},
			wantErr: true,
		},
		{
			name: "same amount in different currencies",
			entries: []Entry{
				{AccountID: "alice", Currency: "USD", Amount: 4000, Operation: OperationDebit},
				{AccountID: "bob", Currency: "EUR", Amount: 4000, Operation: OperationCredit},
			},
			wantErr: true,
		},
		{
			name: "negative amounts",
			entries: []Entry{
				{AccountID: "alice", Currency: "USD", Amount: -4000, Operation: OperationDebit},
				{AccountID: "bob", Currency: "USD", Amount: -4000, Operation: OperationCredit},
			},
			wantErr: true,
		},
		{
			name: "zero amounts",
			entries: []Entry{
				{AccountID: "alice", Currency: "USD", Amount: 0, Operation: OperationDebit},
				{AccountID: "bob", Currency: "USD", Amount: 0, Operation: OperationCredit},
			},
			wantErr: true,
		},
		{
			name: "unknown operation",
			entries: []Entry{
				{AccountID: "alice", Currency: "USD", Amount: 4000, Operation: OperationDebit},
				{AccountID: "bob", Currency: "USD", Amount: 4000, Operation: OperationCredit},
				{AccountID: "fees", Currency: "USD", Amount: 100, Operation: "banana"},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateEntries(tt.entries)
			if (err != nil) != tt.wantErr {
				t.Errorf("got error %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
