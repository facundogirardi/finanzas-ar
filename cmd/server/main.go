package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/facundogirardi/finanzas-ar/internal/finance"
)

func main() {
	addr := flag.String("addr", ":8080", "dirección HTTP")
	flag.Parse()

	var mu sync.Mutex
	var expenses []finance.Expense

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/expenses", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			mu.Lock()
			cp := append([]finance.Expense(nil), expenses...)
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(cp)
		case http.MethodPost:
			var e finance.Expense
			if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
				http.Error(w, "JSON inválido", http.StatusBadRequest)
				return
			}
			if e.Installments < 1 {
				e.Installments = 1
			}
			mu.Lock()
			e.ID = fmt.Sprintf("exp-%d", len(expenses)+1)
			expenses = append(expenses, e)
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(e)
		default:
			http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/expenses.csv", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		cp := append([]finance.Expense(nil), expenses...)
		mu.Unlock()
		w.Header().Set("Content-Type", "text/csv")
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"id", "date", "category", "currency", "amount_cents", "installments", "description"})
		for _, e := range cp {
			_ = cw.Write([]string{e.ID, e.Date, e.Category, e.Currency, strconv.FormatInt(e.AmountCents, 10), strconv.Itoa(e.Installments), e.Description})
		}
		cw.Flush()
	})
	mux.HandleFunc("/api/summary", func(w http.ResponseWriter, r *http.Request) {
		ym := r.URL.Query().Get("month")
		mu.Lock()
		res := finance.SummarizeMonthly(expenses, ym)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(res)
	})

	fmt.Fprintf(os.Stderr, "finanzas-ar escuchando en %s\n", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
