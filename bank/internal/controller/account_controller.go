package controller

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/kevinprada/bank/internal/service"
)

type AccountController struct {
	service service.AccountService
}

func NewAccountController(s service.AccountService) *AccountController {
	return &AccountController{service: s}
}

func (c *AccountController) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/", c.create)
	r.Get("/{id}", c.get)
	r.Post("/{id}/deposit", c.deposit)
	r.Post("/{id}/withdraw", c.withdraw)
	r.Post("/transfer", c.transfer)
	return r
}

func (c *AccountController) create(w http.ResponseWriter, r *http.Request) {
	var req struct{ Owner string `json:"owner"` }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Owner == "" {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	acc, err := c.service.CreateAccount(r.Context(), req.Owner)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, acc)
}

func (c *AccountController) get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	acc, err := c.service.Get(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, acc)
}

func (c *AccountController) deposit(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var req struct{
		AmountCents int64   `json:"amountCents"`
		Description *string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	acc, err := c.service.Deposit(r.Context(), id, req.AmountCents, req.Description)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, acc)
}

func (c *AccountController) withdraw(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var req struct{
		AmountCents int64   `json:"amountCents"`
		Description *string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	acc, err := c.service.Withdraw(r.Context(), id, req.AmountCents, req.Description)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, acc)
}

func (c *AccountController) transfer(w http.ResponseWriter, r *http.Request) {
	var req struct{
		FromID       int64   `json:"fromId"`
		ToID         int64   `json:"toId"`
		AmountCents  int64   `json:"amountCents"`
		Description  *string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	from, to, err := c.service.Transfer(r.Context(), req.FromID, req.ToID, req.AmountCents, req.Description)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"from": from, "to": to})
}

func parseID(s string) (int64, error) { return strconv.ParseInt(s, 10, 64) }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}