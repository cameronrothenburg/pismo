package main

import (
	"errors"
	"math"
	"sync"
	"time"
)

var (
	// ErrAccountNotFound is returned when an account with the specified ID does not exist.
	ErrAccountNotFound = errors.New("account not found")

	// ErrDuplicateDocument is returned when attempting to create an account with a document number that already exists.
	ErrDuplicateDocument = errors.New("document number already exists")

	// ErrInvalidOperationType is returned when an operation type is not within the valid range (1-4).
	ErrInvalidOperationType = errors.New("invalid operation type")
)

// Store is a thread-safe in-memory storage for accounts and transactions.
// It uses RWMutex to allow concurrent reads whilst protecting writes.
type Store struct {
	mu           sync.RWMutex          // Protects all fields below
	accounts     map[int64]Account     // account_id -> Account
	docToAccount map[string]int64      // document_number -> account_id for duplicate checking
	transactions map[int64]Transaction // transaction_id -> Transaction
	nextAcctID   int64                 // Auto-incrementing account ID counter
	nextTxnID    int64                 // Auto-incrementing transaction ID counter
}

// NewStore creates and initialises a new Store instance.
func NewStore() *Store {
	return &Store{
		accounts:     make(map[int64]Account),
		docToAccount: make(map[string]int64),
		transactions: make(map[int64]Transaction),
		nextAcctID:   0,
		nextTxnID:    0,
	}
}

// CreateAccount creates a new account with the specified document number.
// It ensures thread-safety and prevents duplicate document numbers.
//
// The function uses a write lock (Lock) to ensure exclusive access during account creation.
// The duplicate check is performed inside the lock to prevent race conditions.
//
// Returns the created Account or an error if:
//   - The document number already exists (ErrDuplicateDocument)
func (s *Store) CreateAccount(documentNumber string) (Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check for duplicate document number inside the lock to prevent race conditions
	if _, exists := s.docToAccount[documentNumber]; exists {
		return Account{}, ErrDuplicateDocument
	}

	// Atomic increment and create
	s.nextAcctID++
	account := Account{
		ID:             s.nextAcctID,
		DocumentNumber: documentNumber,
	}

	s.accounts[account.ID] = account
	s.docToAccount[documentNumber] = account.ID

	return account, nil
}

// GetAccount retrieves an account by its ID.
// It uses a read lock (RLock) to allow concurrent read operations.
//
// Returns the Account or an error if:
//   - The account ID does not exist (ErrAccountNotFound)
func (s *Store) GetAccount(id int64) (Account, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	account, exists := s.accounts[id]
	if !exists {
		return Account{}, ErrAccountNotFound
	}

	return account, nil
}

// CreateTransaction creates a new transaction for the specified account.
// It validates the account exists and the operation type is valid, then normalises
// the amount based on the operation type before storing.
//
// The function uses a write lock (Lock) to ensure thread-safety.
// The event date is automatically set to the current time.
//
// Returns the created Transaction or an error if:
//   - The account does not exist (ErrAccountNotFound)
//   - The operation type is invalid (ErrInvalidOperationType)
func (s *Store) CreateTransaction(accountID int64, operationType OperationType, amount float64) (Transaction, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Verify account exists
	if _, exists := s.accounts[accountID]; !exists {
		return Transaction{}, ErrAccountNotFound
	}

	// Validate operation type
	if !operationType.IsValid() {
		return Transaction{}, ErrInvalidOperationType
	}

	// Normalise amount based on operation type
	normalizedAmount := normalizeAmount(operationType, amount)

	// Create transaction
	s.nextTxnID++
	transaction := Transaction{
		ID:              s.nextTxnID,
		AccountID:       accountID,
		OperationTypeID: operationType,
		Amount:          normalizedAmount,
		EventDate:       time.Now(),
	}

	s.transactions[transaction.ID] = transaction

	return transaction, nil
}

// normalizeAmount ensures amounts are stored with the correct sign based on operation type.
// Debt operations (Purchase, InstallmentPurchase, Withdrawal) are stored as negative values.
// Credit operations (Payment) are stored as positive values.
//
// The function takes the absolute value of the input amount first to ensure
// consistent behaviour regardless of the input sign.
func normalizeAmount(opType OperationType, amount float64) float64 {
	absAmount := math.Abs(amount)

	// Debt operations: PURCHASE, INSTALLMENT_PURCHASE, WITHDRAWAL
	if opType == Purchase || opType == InstallmentPurchase || opType == Withdrawal {
		return -absAmount
	}

	// Credit operation: PAYMENT
	return absAmount
}
