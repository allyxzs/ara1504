// ARA 1504 — Tenant Rights Notebook. Local, private, standard library
// only. Educational plain language: this does not replace a lawyer,
// public defender, Procon or official court guidance.
package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

const Accent = "#34d399"

const disclaimer = "Educational plain-language information only — this does not replace a lawyer, public defender, Procon or official court guidance, and is not legal advice for your specific case."

type Lease struct {
	RentBRL         float64  `json:"rent_brl"`
	DepositMonths   float64  `json:"deposit_months"`
	Guarantees      []string `json:"guarantees"` // deposit|guarantor|insurance|capitalization
	Issues          []string `json:"issues"`
	NoticeDaysGiven int      `json:"notice_days_given"`
	AdjustmentIndex string   `json:"adjustment_index"`
}

var repairOwner = map[string]struct {
	Who  string
	Note map[string]string
}{
	"roof_leak": {"landlord", map[string]string{"en": "structural / roof: generally landlord", "pt": "estrutural / telhado: em geral o locador", "es": "estructural / techo: en general el arrendador"}},
	"broken_pipe": {"landlord", map[string]string{"en": "hidden plumbing: generally landlord", "pt": "encanamento oculto: em geral o locador", "es": "tubería oculta: en general el arrendador"}},
	"electrical_panel": {"landlord", map[string]string{"en": "electrical installation: generally landlord", "pt": "instalação elétrica: em geral o locador", "es": "instalación eléctrica: en general el arrendador"}},
	"burned_lamp": {"tenant", map[string]string{"en": "everyday consumable: generally tenant", "pt": "consumo do dia a dia: em geral o inquilino", "es": "consumo diario: en general el inquilino"}},
	"clogged_drain": {"tenant", map[string]string{"en": "routine unclogging: generally tenant (unless structural)", "pt": "desentupimento rotineiro: em geral o inquilino (salvo estrutural)", "es": "desatasco rutinario: en general el inquilino (salvo estructural)"}},
	"paint_wear": {"tenant", map[string]string{"en": "normal wear on return: check contract/condition report", "pt": "desgaste normal na devolução: confira contrato/vistoria", "es": "desgaste normal al devolver: revise contrato/inventario"}},
	"lock_change": {"tenant", map[string]string{"en": "tenant's own security change: generally tenant, keep originals", "pt": "troca de fechadura por segurança própria: em geral o inquilino, guarde as originais", "es": "cambio de cerradura por seguridad propia: en general el inquilino, guarde las originales"}},
}

type Repair struct {
	Issue string            `json:"issue"`
	Who   string            `json:"likely_responsible"`
	Note  map[string]string `json:"note"`
}

type Result struct {
	Agent            string   `json:"agente"`
	RentBRL          float64  `json:"rent_brl"`
	DepositMonths    float64  `json:"deposit_months"`
	DepositBRL       float64  `json:"deposit_brl"`
	DepositCapMonths float64  `json:"deposit_cap_months"`
	DepositOverCap   bool     `json:"deposit_over_cap"`
	ExcessBRL        float64  `json:"excess_brl"`
	GuaranteeStack   bool     `json:"guarantee_stacking_warning"`
	Repairs          []Repair `json:"repairs"`
	NoticeDaysGiven  int      `json:"notice_days_given"`
	NoticeNote       map[string]string `json:"notice_note"`
	AdjustmentNote   map[string]string `json:"adjustment_note"`
	Notebook         []string `json:"notebook_entries"`
	Disclaimer       string   `json:"disclaimer"`
}

func Notebook(l Lease) (Result, error) {
	if l.RentBRL <= 0 {
		return Result{}, fmt.Errorf("rent_brl must be > 0")
	}
	if l.DepositMonths < 0 {
		return Result{}, fmt.Errorf("deposit_months must be >= 0")
	}
	const capMonths = 3.0 // classic caução cap: 3 months of rent
	excess := 0.0
	if l.DepositMonths > capMonths {
		excess = (l.DepositMonths - capMonths) * l.RentBRL
	}
	repairs := []Repair{}
	issues := append([]string{}, l.Issues...)
	sort.Strings(issues)
	for _, is := range issues {
		if r, ok := repairOwner[is]; ok {
			repairs = append(repairs, Repair{Issue: is, Who: r.Who, Note: r.Note})
		} else {
			repairs = append(repairs, Repair{Issue: is, Who: "check_contract", Note: map[string]string{
				"en": "unknown issue: check contract + condition report (vistoria)",
				"pt": "item desconhecido: confira contrato + vistoria",
				"es": "ítem desconocido: revise contrato + inventario"}})
		}
	}
	notice := map[string]string{
		"en": fmt.Sprintf("%d days notice given; the classic reference is 30 days — confirm your contract and reason (end of term, sale, breach differ)", l.NoticeDaysGiven),
		"pt": fmt.Sprintf("%d dias de aviso; a referência clássica é 30 dias — confirme contrato e motivo (fim de prazo, venda e descumprimento diferem)", l.NoticeDaysGiven),
		"es": fmt.Sprintf("%d días de aviso; la referencia clásica es 30 días — confirme contrato y motivo (fin de plazo, venta e incumplimiento difieren)", l.NoticeDaysGiven),
	}
	idx := l.AdjustmentIndex
	if idx == "" {
		idx = "(none stated)"
	}
	adj := map[string]string{
		"en": fmt.Sprintf("adjustment index %s: annual adjustment by the agreed index is the classic rule; mid-contract rent hikes beyond it deserve a written explanation", idx),
		"pt": fmt.Sprintf("índice de reajuste %s: reajuste anual pelo índice pactuado é a regra clássica; aumento além dele no meio do contrato merece explicação por escrito", idx),
		"es": fmt.Sprintf("índice de reajuste %s: el reajuste anual por el índice pactado es la regla clásica; un aumento mayor merece explicación por escrito", idx),
	}
	entries := []string{
		fmt.Sprintf("2026-12-18 rent R$ %.2f, deposit %.1f months (R$ %.2f)", l.RentBRL, l.DepositMonths, l.DepositMonths*l.RentBRL),
		fmt.Sprintf("guarantees: %s", strings.Join(l.Guarantees, ", ")),
		fmt.Sprintf("issues logged: %s", strings.Join(issues, ", ")),
	}
	return Result{
		Agent: "ara1504", RentBRL: l.RentBRL, DepositMonths: l.DepositMonths,
		DepositBRL: l.DepositMonths * l.RentBRL, DepositCapMonths: capMonths,
		DepositOverCap: l.DepositMonths > capMonths, ExcessBRL: excess,
		GuaranteeStack: len(l.Guarantees) > 1, Repairs: repairs,
		NoticeDaysGiven: l.NoticeDaysGiven, NoticeNote: notice,
		AdjustmentNote: adj, Notebook: entries, Disclaimer: disclaimer,
	}, nil
}

func DemoLease() Lease {
	return Lease{RentBRL: 2400, DepositMonths: 4, Guarantees: []string{"deposit", "guarantor"},
		Issues: []string{"roof_leak", "burned_lamp", "broken_pipe"}, NoticeDaysGiven: 15, AdjustmentIndex: "IPCA"}
}

func AnalyzeJSON(raw []byte) ([]byte, error) {
	var l Lease
	if err := json.Unmarshal(raw, &l); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	r, err := Notebook(l)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(r, "", "  ")
}

func DemoJSON() ([]byte, error) {
	r, err := Notebook(DemoLease())
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(r, "", "  ")
}

var titles = map[string]string{
	"en": "ARA 1504 — Tenant Rights Notebook (demo, 2026-12-18)",
	"pt": "ARA 1504 — Caderno de Direitos do Inquilino (demo, 2026-12-18)",
	"es": "ARA 1504 — Cuaderno de Derechos del Inquilino (demo, 2026-12-18)",
}

func text(r Result, lang string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", titles[lang])
	state := map[string]string{"en": "within", "pt": "dentro do", "es": "dentro del"}[lang]
	if r.DepositOverCap {
		state = map[string]string{"en": "ABOVE classic", "pt": "ACIMA do", "es": "SOBRE el"}[lang]
	}
	fmt.Fprintf(&b, "- deposit %.0f months: %s 3-month cap (excess R$ %.2f)\n", r.DepositMonths, state, r.ExcessBRL)
	if r.GuaranteeStack {
		fmt.Fprintf(&b, "- warning: more than one guarantee type — stacking guarantees is generally not allowed; ask in writing\n")
	}
	for _, rep := range r.Repairs {
		fmt.Fprintf(&b, "- %s -> %s (%s)\n", rep.Issue, rep.Who, rep.Note[lang])
	}
	fmt.Fprintf(&b, "- %s\n- %s\n", r.NoticeNote[lang], r.AdjustmentNote[lang])
	fmt.Fprintf(&b, "! %s\n", disclaimer)
	return b.String()
}

func DemoText(lang string) string {
	r, _ := Notebook(DemoLease())
	return text(r, lang)
}

func AnalyzeText(raw []byte, lang string) (string, error) {
	var l Lease
	if err := json.Unmarshal(raw, &l); err != nil {
		return "", fmt.Errorf("invalid JSON: %w", err)
	}
	r, err := Notebook(l)
	if err != nil {
		return "", err
	}
	return text(r, lang), nil
}

func ChartData() (string, []string, []float64, string) {
	r, _ := Notebook(DemoLease())
	return "ARA 1504 — deposit vs classic cap (months)",
		[]string{"your deposit", "classic cap", "notice given (days/10)"},
		[]float64{r.DepositMonths, r.DepositCapMonths, float64(r.NoticeDaysGiven) / 10}, "months"
}
