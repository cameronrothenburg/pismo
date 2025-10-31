package main

import (
	"sync"
	"testing"
)

// TestConcurrentAccountCreation tests that only one account is created
// when multiple goroutines try to create accounts with the same document number
func TestConcurrentAccountCreation(t *testing.T) {
	store := NewStore()
	documentNumber := "12345678900"

	var wg sync.WaitGroup
	numGoroutines := 100
	results := make(chan error, numGoroutines)

	// Spawn 100 concurrent goroutines trying to create the same account
	for range numGoroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := store.CreateAccount(documentNumber)
			results <- err
		}()
	}

	wg.Wait()
	close(results)

	// Count successes and duplicates
	successCount := 0
	duplicateCount := 0

	for err := range results {
		if err == nil {
			successCount++
		} else if err == ErrDuplicateDocument {
			duplicateCount++
		} else {
			t.Errorf("Unexpected error: %v", err)
		}
	}

	// Exactly 1 should succeed, rest should get duplicate error
	if successCount != 1 {
		t.Errorf("Expected exactly 1 success, got %d", successCount)
	}

	if duplicateCount != numGoroutines-1 {
		t.Errorf("Expected %d duplicates, got %d", numGoroutines-1, duplicateCount)
	}

	// Verify only one account exists in store
	if len(store.accounts) != 1 {
		t.Errorf("Expected 1 account in store, got %d", len(store.accounts))
	}
}

// TestConcurrentTransactionCreation tests that multiple transactions
// can be created concurrently for the same account
func TestConcurrentTransactionCreation(t *testing.T) {
	store := NewStore()

	account, err := store.CreateAccount("12345678900")
	if err != nil {
		t.Fatalf("Failed to create account: %v", err)
	}

	var wg sync.WaitGroup
	numTransactions := 50

	for i := range numTransactions {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			// Alternate between purchases and payments
			var opType OperationType
			if idx%2 == 0 {
				opType = Purchase
			} else {
				opType = Payment
			}

			_, err := store.CreateTransaction(account.ID, opType, 100.0)
			if err != nil {
				t.Errorf("Failed to create transaction: %v", err)
			}
		}(i)
	}

	wg.Wait()

	// Verify all transactions were created
	if len(store.transactions) != numTransactions {
		t.Errorf("Expected %d transactions, got %d", numTransactions, len(store.transactions))
	}
}

// TestAmountNormalization tests that amounts are normalized correctly
func TestAmountNormalization(t *testing.T) {
	store := NewStore()

	account, _ := store.CreateAccount("12345678900")

	tests := []struct {
		name     string
		opType   OperationType
		amount   float64
		expected float64
	}{
		{"Purchase positive", Purchase, 50.0, -50.0},
		{"Purchase negative", Purchase, -50.0, -50.0},
		{"Installment positive", InstallmentPurchase, 23.5, -23.5},
		{"Withdrawal positive", Withdrawal, 18.7, -18.7},
		{"Payment positive", Payment, 60.0, 60.0},
		{"Payment negative", Payment, -60.0, 60.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txn, err := store.CreateTransaction(account.ID, tt.opType, tt.amount)
			if err != nil {
				t.Fatalf("Failed to create transaction: %v", err)
			}

			if txn.Amount != tt.expected {
				t.Errorf("Expected amount %f, got %f", tt.expected, txn.Amount)
			}
		})
	}
}

// TestInvalidOperationType tests that invalid operation types are rejected
func TestInvalidOperationType(t *testing.T) {
	store := NewStore()
	account, _ := store.CreateAccount("12345678900")

	invalidTypes := []OperationType{0, 5, 99, -1}

	for _, opType := range invalidTypes {
		_, err := store.CreateTransaction(account.ID, opType, 100.0)
		if err != ErrInvalidOperationType {
			t.Errorf("Expected ErrInvalidOperationType for opType %d, got %v", opType, err)
		}
	}
}

// TestTransactionForNonExistentAccount tests that transactions fail for non-existent accounts
func TestTransactionForNonExistentAccount(t *testing.T) {
	store := NewStore()

	_, err := store.CreateTransaction(999, Purchase, 100.0)
	if err != ErrAccountNotFound {
		t.Errorf("Expected ErrAccountNotFound, got %v", err)
	}
}

// TestGetAccount_Success tests successful account retrieval
func TestGetAccount_Success(t *testing.T) {
	store := NewStore()
	created, err := store.CreateAccount("12345678900")
	if err != nil {
		t.Fatalf("Failed to create account: %v", err)
	}

	retrieved, err := store.GetAccount(created.ID)
	if err != nil {
		t.Fatalf("Failed to get account: %v", err)
	}

	if retrieved.ID != created.ID {
		t.Errorf("Expected account ID %d, got %d", created.ID, retrieved.ID)
	}

	if retrieved.DocumentNumber != created.DocumentNumber {
		t.Errorf("Expected document number %s, got %s", created.DocumentNumber, retrieved.DocumentNumber)
	}
}

// TestGetAccount_NotFound tests retrieval of non-existent account
func TestGetAccount_NotFound(t *testing.T) {
	store := NewStore()

	_, err := store.GetAccount(999)
	if err != ErrAccountNotFound {
		t.Errorf("Expected ErrAccountNotFound, got %v", err)
	}
}

// TestCreateAccount_EmptyDocument tests that empty document numbers are accepted
// (business validation should happen at handler level)
func TestCreateAccount_EmptyDocument(t *testing.T) {
	store := NewStore()

	account, err := store.CreateAccount("")
	if err != nil {
		t.Errorf("Expected empty document to be accepted at store level, got error: %v", err)
	}

	if account.DocumentNumber != "" {
		t.Errorf("Expected empty document number, got %s", account.DocumentNumber)
	}
}

// TestAllOperationTypes tests all four operation types individually
func TestAllOperationTypes(t *testing.T) {
	store := NewStore()
	account, _ := store.CreateAccount("12345678900")

	tests := []struct {
		name           string
		opType         OperationType
		amount         float64
		expectedAmount float64
		expectNegative bool
	}{
		{"Purchase", Purchase, 100.0, -100.0, true},
		{"Installment Purchase", InstallmentPurchase, 200.0, -200.0, true},
		{"Withdrawal", Withdrawal, 50.0, -50.0, true},
		{"Payment", Payment, 150.0, 150.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txn, err := store.CreateTransaction(account.ID, tt.opType, tt.amount)
			if err != nil {
				t.Fatalf("Failed to create transaction: %v", err)
			}

			if txn.Amount != tt.expectedAmount {
				t.Errorf("Expected amount %f, got %f", tt.expectedAmount, txn.Amount)
			}

			if txn.OperationTypeID != tt.opType {
				t.Errorf("Expected operation type %d, got %d", tt.opType, txn.OperationTypeID)
			}

			if tt.expectNegative && txn.Amount >= 0 {
				t.Errorf("Expected negative amount for %s, got %f", tt.name, txn.Amount)
			}

			if !tt.expectNegative && txn.Amount < 0 {
				t.Errorf("Expected positive amount for %s, got %f", tt.name, txn.Amount)
			}
		})
	}
}

// TestCreateAccount_DuplicateDocument tests duplicate document number handling
func TestCreateAccount_DuplicateDocument(t *testing.T) {
	store := NewStore()
	documentNumber := "12345678900"

	// Create first account
	first, err := store.CreateAccount(documentNumber)
	if err != nil {
		t.Fatalf("Failed to create first account: %v", err)
	}

	// Try to create duplicate
	_, err = store.CreateAccount(documentNumber)
	if err != ErrDuplicateDocument {
		t.Errorf("Expected ErrDuplicateDocument, got %v", err)
	}

	// Verify only one account exists
	if len(store.accounts) != 1 {
		t.Errorf("Expected 1 account, got %d", len(store.accounts))
	}

	// Verify it's the first account
	retrieved, _ := store.GetAccount(first.ID)
	if retrieved.ID != first.ID {
		t.Errorf("Expected account ID %d, got %d", first.ID, retrieved.ID)
	}
}

// TestTransactionIDIncrement tests that transaction IDs increment correctly
func TestTransactionIDIncrement(t *testing.T) {
	store := NewStore()
	account, _ := store.CreateAccount("12345678900")

	var lastID int64
	for i := 0; i < 10; i++ {
		txn, err := store.CreateTransaction(account.ID, Purchase, 100.0)
		if err != nil {
			t.Fatalf("Failed to create transaction: %v", err)
		}

		if txn.ID <= lastID {
			t.Errorf("Transaction ID not incrementing. Last: %d, Current: %d", lastID, txn.ID)
		}
		lastID = txn.ID
	}
}

// TestAccountIDIncrement tests that account IDs increment correctly
func TestAccountIDIncrement(t *testing.T) {
	store := NewStore()

	var lastID int64
	for i := 0; i < 10; i++ {
		account, err := store.CreateAccount("doc" + string(rune(i)))
		if err != nil {
			t.Fatalf("Failed to create account: %v", err)
		}

		if account.ID <= lastID {
			t.Errorf("Account ID not incrementing. Last: %d, Current: %d", lastID, account.ID)
		}
		lastID = account.ID
	}
}
