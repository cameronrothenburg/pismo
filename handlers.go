package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// Handler contains HTTP request handlers for the API endpoints.
type Handler struct {
	store *Store
}

// NewHandler creates a new Handler instance with the specified store.
func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

// CreateAccount handles POST /accounts requests.
// It creates a new account with the provided document number.
//
// Request body:
//
//	{
//	  "document_number": "12345678900"
//	}
//
// Response codes:
//   - 201 Created: Account successfully created
//   - 400 Bad Request: Invalid request body or missing document_number
//   - 409 Conflict: Document number already exists
//   - 500 Internal Server Error: Unexpected error
func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DocumentNumber string `json:"document_number"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.DocumentNumber == "" {
		respondError(w, http.StatusBadRequest, "document_number is required")
		return
	}

	account, err := h.store.CreateAccount(req.DocumentNumber)
	if err != nil {
		if err == ErrDuplicateDocument {
			respondError(w, http.StatusConflict, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusCreated, account)
}

// GetAccount handles GET /accounts/:accountId requests.
// It retrieves an account by its ID from the URL path.
//
// URL parameters:
//   - accountId: The account ID to retrieve
//
// Response codes:
//   - 200 OK: Account found and returned
//   - 400 Bad Request: Invalid account ID format
//   - 404 Not Found: Account does not exist
//   - 500 Internal Server Error: Unexpected error
func (h *Handler) GetAccount(w http.ResponseWriter, r *http.Request) {
	// Extract account ID from URL path /accounts/{id}
	idStr := strings.TrimPrefix(r.URL.Path, "/accounts/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid account id")
		return
	}

	account, err := h.store.GetAccount(id)
	if err != nil {
		if err == ErrAccountNotFound {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, account)
}

// CreateTransaction handles POST /transactions requests.
// It creates a new transaction for the specified account with automatic amount normalisation.
//
// Request body:
//
//	{
//	  "account_id": 1,
//	  "operation_type_id": 1,
//	  "amount": 123.45
//	}
//
// The amount will be normalised based on operation type:
//   - Types 1, 2, 3 (Purchase, Instalment Purchase, Withdrawal): stored as negative
//   - Type 4 (Payment): stored as positive
//
// Response codes:
//   - 201 Created: Transaction successfully created
//   - 400 Bad Request: Invalid request body, amount <= 0, or invalid operation type
//   - 404 Not Found: Account does not exist
//   - 500 Internal Server Error: Unexpected error
func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AccountID       int64   `json:"account_id"`
		OperationTypeID int     `json:"operation_type_id"`
		Amount          float64 `json:"amount"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Amount <= 0 {
		respondError(w, http.StatusBadRequest, "amount must be greater than zero")
		return
	}

	transaction, err := h.store.CreateTransaction(
		req.AccountID,
		OperationType(req.OperationTypeID),
		req.Amount,
	)
	if err != nil {
		switch err {
		case ErrAccountNotFound:
			respondError(w, http.StatusNotFound, err.Error())
		case ErrInvalidOperationType:
			respondError(w, http.StatusBadRequest, err.Error())
		default:
			respondError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	respondJSON(w, http.StatusCreated, transaction)
}

// respondJSON writes a JSON response with the specified status code and data.
func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// respondError writes a JSON error response with the specified status code and message.
func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
