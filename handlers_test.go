package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Helper function to create a test handler with a fresh store
func setupTestHandler() *Handler {
	store := NewStore()
	return NewHandler(store)
}

// TestCreateAccount_Success tests successful account creation
func TestCreateAccount_Success(t *testing.T) {
	handler := setupTestHandler()

	reqBody := `{"document_number":"12345678900"}`
	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateAccount(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var response Account
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.DocumentNumber != "12345678900" {
		t.Errorf("Expected document number '12345678900', got '%s'", response.DocumentNumber)
	}

	if response.ID != 1 {
		t.Errorf("Expected account ID 1, got %d", response.ID)
	}

	// Verify Content-Type header
	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
	}
}

// TestCreateAccount_EmptyDocumentNumber tests empty document number validation
func TestCreateAccount_EmptyDocumentNumber(t *testing.T) {
	handler := setupTestHandler()

	reqBody := `{"document_number":""}`
	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateAccount(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var response map[string]string
	json.NewDecoder(w.Body).Decode(&response)

	if response["error"] != "document_number is required" {
		t.Errorf("Expected error 'document_number is required', got '%s'", response["error"])
	}
}

// TestCreateAccount_MissingDocumentNumber tests missing document_number field
func TestCreateAccount_MissingDocumentNumber(t *testing.T) {
	handler := setupTestHandler()

	reqBody := `{}`
	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateAccount(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// TestCreateAccount_InvalidJSON tests invalid JSON handling
func TestCreateAccount_InvalidJSON(t *testing.T) {
	handler := setupTestHandler()

	reqBody := `{"document_number": invalid}`
	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateAccount(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var response map[string]string
	json.NewDecoder(w.Body).Decode(&response)

	if response["error"] != "invalid request body" {
		t.Errorf("Expected error 'invalid request body', got '%s'", response["error"])
	}
}

// TestHandlerCreateAccount_DuplicateDocument tests duplicate document number handling via HTTP
func TestHandlerCreateAccount_DuplicateDocument(t *testing.T) {
	handler := setupTestHandler()
	documentNumber := "12345678900"

	// Create first account
	reqBody := `{"document_number":"` + documentNumber + `"}`
	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.CreateAccount(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("First account creation failed with status %d", w.Code)
	}

	// Try to create duplicate
	req2 := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(reqBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	handler.CreateAccount(w2, req2)

	if w2.Code != http.StatusConflict {
		t.Errorf("Expected status %d, got %d", http.StatusConflict, w2.Code)
	}

	var response map[string]string
	json.NewDecoder(w2.Body).Decode(&response)

	if response["error"] != "document number already exists" {
		t.Errorf("Expected error 'document number already exists', got '%s'", response["error"])
	}
}

// TestHandlerGetAccount_Success tests successful account retrieval via HTTP
func TestHandlerGetAccount_Success(t *testing.T) {
	handler := setupTestHandler()

	// Create account first
	handler.store.CreateAccount("12345678900")

	req := httptest.NewRequest(http.MethodGet, "/accounts/1", nil)
	w := httptest.NewRecorder()

	handler.GetAccount(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response Account
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.ID != 1 {
		t.Errorf("Expected account ID 1, got %d", response.ID)
	}

	if response.DocumentNumber != "12345678900" {
		t.Errorf("Expected document number '12345678900', got '%s'", response.DocumentNumber)
	}
}

// TestHandlerGetAccount_NotFound tests retrieval of non-existent account via HTTP
func TestHandlerGetAccount_NotFound(t *testing.T) {
	handler := setupTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/accounts/999", nil)
	w := httptest.NewRecorder()

	handler.GetAccount(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, w.Code)
	}

	var response map[string]string
	json.NewDecoder(w.Body).Decode(&response)

	if response["error"] != "account not found" {
		t.Errorf("Expected error 'account not found', got '%s'", response["error"])
	}
}

// TestGetAccount_InvalidID tests invalid account ID format
func TestGetAccount_InvalidID(t *testing.T) {
	handler := setupTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/accounts/abc", nil)
	w := httptest.NewRecorder()

	handler.GetAccount(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var response map[string]string
	json.NewDecoder(w.Body).Decode(&response)

	if response["error"] != "invalid account id" {
		t.Errorf("Expected error 'invalid account id', got '%s'", response["error"])
	}
}

// TestGetAccount_NonNumericID tests non-numeric account ID
func TestGetAccount_NonNumericID(t *testing.T) {
	handler := setupTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/accounts/not-a-number", nil)
	w := httptest.NewRecorder()

	handler.GetAccount(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// TestCreateTransaction_Success tests successful transaction creation
func TestCreateTransaction_Success(t *testing.T) {
	handler := setupTestHandler()

	// Create account first
	account, _ := handler.store.CreateAccount("12345678900")

	reqBody := `{"account_id":` + string(rune(account.ID+48)) + `,"operation_type_id":4,"amount":123.45}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateTransaction(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var response Transaction
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.AccountID != account.ID {
		t.Errorf("Expected account ID %d, got %d", account.ID, response.AccountID)
	}

	if response.OperationTypeID != Payment {
		t.Errorf("Expected operation type %d, got %d", Payment, response.OperationTypeID)
	}

	if response.Amount != 123.45 {
		t.Errorf("Expected amount 123.45, got %f", response.Amount)
	}
}

// TestCreateTransaction_PurchaseNormalization tests purchase amount normalization
func TestCreateTransaction_PurchaseNormalization(t *testing.T) {
	handler := setupTestHandler()
	account, _ := handler.store.CreateAccount("12345678900")

	reqBody := `{"account_id":1,"operation_type_id":1,"amount":50.0}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateTransaction(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var response Transaction
	json.NewDecoder(w.Body).Decode(&response)

	// Purchase should be stored as negative
	if response.Amount != -50.0 {
		t.Errorf("Expected amount -50.0, got %f", response.Amount)
	}

	if response.AccountID != account.ID {
		t.Errorf("Expected account ID %d, got %d", account.ID, response.AccountID)
	}
}

// TestCreateTransaction_PaymentNormalization tests payment amount normalization
func TestCreateTransaction_PaymentNormalization(t *testing.T) {
	handler := setupTestHandler()
	handler.store.CreateAccount("12345678900")

	reqBody := `{"account_id":1,"operation_type_id":4,"amount":123.45}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateTransaction(w, req)

	var response Transaction
	json.NewDecoder(w.Body).Decode(&response)

	// Payment should be stored as positive
	if response.Amount != 123.45 {
		t.Errorf("Expected amount 123.45, got %f", response.Amount)
	}
}

// TestCreateTransaction_InvalidJSON tests invalid JSON handling
func TestCreateTransaction_InvalidJSON(t *testing.T) {
	handler := setupTestHandler()

	reqBody := `{"account_id": invalid}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateTransaction(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var response map[string]string
	json.NewDecoder(w.Body).Decode(&response)

	if response["error"] != "invalid request body" {
		t.Errorf("Expected error 'invalid request body', got '%s'", response["error"])
	}
}

// TestCreateTransaction_ZeroAmount tests zero amount validation
func TestCreateTransaction_ZeroAmount(t *testing.T) {
	handler := setupTestHandler()
	handler.store.CreateAccount("12345678900")

	reqBody := `{"account_id":1,"operation_type_id":4,"amount":0}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateTransaction(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var response map[string]string
	json.NewDecoder(w.Body).Decode(&response)

	if response["error"] != "amount must be greater than zero" {
		t.Errorf("Expected error 'amount must be greater than zero', got '%s'", response["error"])
	}
}

// TestCreateTransaction_NegativeAmount tests negative amount validation
func TestCreateTransaction_NegativeAmount(t *testing.T) {
	handler := setupTestHandler()
	handler.store.CreateAccount("12345678900")

	reqBody := `{"account_id":1,"operation_type_id":4,"amount":-50.0}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateTransaction(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var response map[string]string
	json.NewDecoder(w.Body).Decode(&response)

	if response["error"] != "amount must be greater than zero" {
		t.Errorf("Expected error 'amount must be greater than zero', got '%s'", response["error"])
	}
}

// TestCreateTransaction_InvalidOperationType tests invalid operation type validation
func TestCreateTransaction_InvalidOperationType(t *testing.T) {
	handler := setupTestHandler()
	handler.store.CreateAccount("12345678900")

	reqBody := `{"account_id":1,"operation_type_id":99,"amount":50.0}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateTransaction(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var response map[string]string
	json.NewDecoder(w.Body).Decode(&response)

	if response["error"] != "invalid operation type" {
		t.Errorf("Expected error 'invalid operation type', got '%s'", response["error"])
	}
}

// TestCreateTransaction_NonExistentAccount tests transaction creation for non-existent account
func TestCreateTransaction_NonExistentAccount(t *testing.T) {
	handler := setupTestHandler()

	reqBody := `{"account_id":999,"operation_type_id":4,"amount":50.0}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateTransaction(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, w.Code)
	}

	var response map[string]string
	json.NewDecoder(w.Body).Decode(&response)

	if response["error"] != "account not found" {
		t.Errorf("Expected error 'account not found', got '%s'", response["error"])
	}
}

// TestCompleteWorkflow_PismoExample tests the complete workflow from Pismo requirements
func TestCompleteWorkflow_PismoExample(t *testing.T) {
	handler := setupTestHandler()

	// Step 1: Create account
	createAccountBody := `{"document_number":"12345678900"}`
	req1 := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(createAccountBody))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	handler.CreateAccount(w1, req1)

	if w1.Code != http.StatusCreated {
		t.Fatalf("Failed to create account: status %d", w1.Code)
	}

	var account Account
	json.NewDecoder(w1.Body).Decode(&account)

	// Step 2: Retrieve account
	req2 := httptest.NewRequest(http.MethodGet, "/accounts/1", nil)
	w2 := httptest.NewRecorder()
	handler.GetAccount(w2, req2)

	if w2.Code != http.StatusOK {
		t.Fatalf("Failed to get account: status %d", w2.Code)
	}

	var retrievedAccount Account
	json.NewDecoder(w2.Body).Decode(&retrievedAccount)

	if retrievedAccount.DocumentNumber != "12345678900" {
		t.Errorf("Expected document number '12345678900', got '%s'", retrievedAccount.DocumentNumber)
	}

	// Step 3: Create purchase transaction (-50.0)
	createTxn1 := `{"account_id":1,"operation_type_id":1,"amount":50.0}`
	req3 := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(createTxn1))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	handler.CreateTransaction(w3, req3)

	if w3.Code != http.StatusCreated {
		t.Fatalf("Failed to create purchase transaction: status %d", w3.Code)
	}

	var txn1 Transaction
	json.NewDecoder(w3.Body).Decode(&txn1)

	if txn1.Amount != -50.0 {
		t.Errorf("Expected purchase amount -50.0, got %f", txn1.Amount)
	}

	// Step 4: Create installment purchase transaction (-23.5)
	createTxn2 := `{"account_id":1,"operation_type_id":2,"amount":23.5}`
	req4 := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(createTxn2))
	req4.Header.Set("Content-Type", "application/json")
	w4 := httptest.NewRecorder()
	handler.CreateTransaction(w4, req4)

	var txn2 Transaction
	json.NewDecoder(w4.Body).Decode(&txn2)

	if txn2.Amount != -23.5 {
		t.Errorf("Expected installment amount -23.5, got %f", txn2.Amount)
	}

	// Step 5: Create withdrawal transaction (-18.7)
	createTxn3 := `{"account_id":1,"operation_type_id":3,"amount":18.7}`
	req5 := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(createTxn3))
	req5.Header.Set("Content-Type", "application/json")
	w5 := httptest.NewRecorder()
	handler.CreateTransaction(w5, req5)

	var txn3 Transaction
	json.NewDecoder(w5.Body).Decode(&txn3)

	if txn3.Amount != -18.7 {
		t.Errorf("Expected withdrawal amount -18.7, got %f", txn3.Amount)
	}

	// Step 6: Create payment transaction (60.0)
	createTxn4 := `{"account_id":1,"operation_type_id":4,"amount":60.0}`
	req6 := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(createTxn4))
	req6.Header.Set("Content-Type", "application/json")
	w6 := httptest.NewRecorder()
	handler.CreateTransaction(w6, req6)

	// Decode response into map to verify structure (don't decode into Transaction first)
	var responseMap map[string]interface{}
	json.NewDecoder(w6.Body).Decode(&responseMap)

	// Extract amount from the map for validation
	if amount, ok := responseMap["amount"].(float64); !ok || amount != 60.0 {
		t.Errorf("Expected payment amount 60.0, got %v", responseMap["amount"])
	}

	if _, hasEventDate := responseMap["event_date"]; hasEventDate {
		t.Error("Response should not contain 'event_date' field")
	}

	// Verify required fields are present
	if _, hasID := responseMap["transaction_id"]; !hasID {
		t.Error("Response should contain 'transaction_id' field")
	}
	if _, hasAccountID := responseMap["account_id"]; !hasAccountID {
		t.Error("Response should contain 'account_id' field")
	}
	if _, hasOpType := responseMap["operation_type_id"]; !hasOpType {
		t.Error("Response should contain 'operation_type_id' field")
	}
	if _, hasAmount := responseMap["amount"]; !hasAmount {
		t.Error("Response should contain 'amount' field")
	}
}

// TestTransactionResponseFormat verifies transaction response format matches requirements
func TestTransactionResponseFormat(t *testing.T) {
	handler := setupTestHandler()
	handler.store.CreateAccount("12345678900")

	reqBody := `{"account_id":1,"operation_type_id":4,"amount":123.45}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateTransaction(w, req)

	// Decode into generic map to verify structure
	var responseMap map[string]interface{}
	json.NewDecoder(w.Body).Decode(&responseMap)

	// Verify event_date is NOT in response
	if _, hasEventDate := responseMap["event_date"]; hasEventDate {
		t.Error("Response contains 'event_date' field but it should not per requirements")
	}

	// Verify all required fields are present
	requiredFields := []string{"transaction_id", "account_id", "operation_type_id", "amount"}
	for _, field := range requiredFields {
		if _, exists := responseMap[field]; !exists {
			t.Errorf("Response missing required field '%s'", field)
		}
	}

	// Verify only expected fields are present (no extras)
	if len(responseMap) != 4 {
		t.Errorf("Expected exactly 4 fields in response, got %d", len(responseMap))
	}
}
