package finance

import (
	"fmt"
	"sort"
)

// Expense representa un gasto (con importe en centavos exactos).
type Expense struct {
	ID           string `json:"id"`
	Date         string `json:"date"` // YYYY-MM-DD
	Description  string `json:"description"`
	Category     string `json:"category"`
	Currency     string `json:"currency"` // ARS | USD
	AmountCents  int64  `json:"amount_cents"`
	Installments int    `json:"installments"` // >= 1
}

// CategoryTotal agrupa gasto total por categoría.
type CategoryTotal struct {
	Category    string `json:"category"`
	Currency    string `json:"currency"`
	TotalCents  int64  `json:"total_cents"`
}

// SummarizeMonthly calcula totales por moneda y categoría para un mes (YYYY-MM).
func SummarizeMonthly(expenses []Expense, yearMonth string) []CategoryTotal {
	acc := make(map[string]int64)
	for _, e := range expenses {
		if len(e.Date) < 7 || e.Date[:7] != yearMonth {
			continue
		}
		cuotas := e.Installments
		if cuotas < 1 {
			cuotas = 1
		}
		perInstallment := e.AmountCents / int64(cuotas)
		key := fmt.Sprintf("%s|%s", e.Currency, e.Category)
		acc[key] += perInstallment
	}
	out := make([]CategoryTotal, 0, len(acc))
	for k, v := range acc {
		cur, cat := "", ""
		for i := 0; i < len(k); i++ {
			if k[i] == '|' {
				cur, cat = k[:i], k[i+1:]
				break
			}
		}
		out = append(out, CategoryTotal{Category: cat, Currency: cur, TotalCents: v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Currency != out[j].Currency {
			return out[i].Currency < out[j].Currency
		}
		return out[i].TotalCents > out[j].TotalCents
	})
	return out
}
