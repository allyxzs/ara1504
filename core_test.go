package main

import (
	"strings"
	"testing"
)

func TestDepositOverCap(t *testing.T) {
	r, err := Notebook(DemoLease())
	if err != nil {
		t.Fatal(err)
	}
	if !r.DepositOverCap || r.ExcessBRL != 2400 || !r.GuaranteeStack {
		t.Fatalf("unexpected: %+v", r)
	}
}

func TestDepositWithinCap(t *testing.T) {
	r, err := Notebook(Lease{RentBRL: 1000, DepositMonths: 3, Guarantees: []string{"deposit"}})
	if err != nil {
		t.Fatal(err)
	}
	if r.DepositOverCap || r.ExcessBRL != 0 || r.GuaranteeStack {
		t.Fatalf("unexpected: %+v", r)
	}
}

func TestRepairSplitAndValidation(t *testing.T) {
	r, _ := Notebook(DemoLease())
	owners := map[string]string{}
	for _, rep := range r.Repairs {
		owners[rep.Issue] = rep.Who
		for _, lang := range []string{"en", "pt", "es"} {
			if rep.Note[lang] == "" {
				t.Fatalf("missing note %s %s", rep.Issue, lang)
			}
		}
	}
	if owners["roof_leak"] != "landlord" || owners["burned_lamp"] != "tenant" {
		t.Fatalf("split wrong: %v", owners)
	}
	if _, err := Notebook(Lease{RentBRL: 0}); err == nil {
		t.Fatal("expected rent error")
	}
	if !strings.Contains(DemoText("pt"), "ACIMA") || !strings.Contains(r.Disclaimer, "does not replace a lawyer") {
		t.Fatal("demo/disclaimer")
	}
}
