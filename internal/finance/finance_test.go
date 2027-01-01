package finance

import "testing"

func TestSummarizeMonthly(t *testing.T) {
	items := []Expense{
		{ID: "1", Date: "2027-01-05", Category: "Supermercado", Currency: "ARS", AmountCents: 1000000, Installments: 1},
		{ID: "2", Date: "2027-01-10", Category: "Tecnología", Currency: "ARS", AmountCents: 600000, Installments: 3},
		{ID: "3", Date: "2026-12-20", Category: "Supermercado", Currency: "ARS", AmountCents: 500000, Installments: 1},
	}
	got := SummarizeMonthly(items, "2027-01")
	if len(got) != 2 {
		t.Fatalf("esperaba 2 categorías, obtuve %d", len(got))
	}
	if got[0].TotalCents != 1000000 || got[1].TotalCents != 200000 {
		t.Fatalf("totales inesperados: %+v", got)
	}
}
