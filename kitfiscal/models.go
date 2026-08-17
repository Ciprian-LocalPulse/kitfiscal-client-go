// Package kitfiscal oferă un client Go pentru serviciul kitfiscal API
// (estimator fiscal PFA / SRL Micro / SRL Profit, Romania 2026).
//
// Gândit pentru procesare de volum mare — de exemplu validarea în paralel
// a zeci de mii de fișiere XML e-Factura / e-Transport pe minut — folosind
// goroutine-uri și un client HTTP reutilizabil, cu consum redus de resurse
// comparativ cu un runtime cu garbage collector mai greu (JVM/CLR) sau cu
// un interpretor (Python/PHP/Node). Nu conține nicio logică fiscală proprie
// — sursa unică de adevăr a calculului rămâne serverul Python.
package kitfiscal

// VenitInput corespunde 1:1 cu VenitInputSchema din API-ul Python
// (kitfiscal.api).
type VenitInput struct {
	VenitBrutAnual            float64 `json:"venit_brut_anual"`
	CheltuieliAnuale          float64 `json:"cheltuieli_anuale"`
	SalariuAdministratorLunar float64 `json:"salariu_administrator_lunar"`
	NumarSalariati            int     `json:"numar_salariati"`
	AmortizareAnuala          float64 `json:"amortizare_anuala"`
	BazaCasOptiune            string  `json:"baza_cas_optiune"`
	BazaCasManuala            float64 `json:"baza_cas_manuala"`
}

const (
	BazaCasMinim  = "Minim (12 salarii)"
	BazaCasMaxim  = "Maxim (24 salarii)"
	BazaCasManual = "Manual"
)

// NewVenitInput construiește un VenitInput cu valorile implicite ale
// API-ului (fără salariați, bază CAS minimă).
func NewVenitInput(venitBrutAnual, cheltuieliAnuale float64) VenitInput {
	return VenitInput{
		VenitBrutAnual:   venitBrutAnual,
		CheltuieliAnuale: cheltuieliAnuale,
		BazaCasOptiune:   BazaCasMinim,
	}
}

// RezultatFiscal corespunde 1:1 cu RezultatFiscalSchema din API-ul Python.
type RezultatFiscal struct {
	FormaJuridica      string             `json:"forma_juridica"`
	VenitBrutAnual     float64            `json:"venit_brut_anual"`
	TotalTaxe          float64            `json:"total_taxe"`
	VenitNetRamas      float64            `json:"venit_net_ramas"`
	RataEfectivaTaxare float64            `json:"rata_efectiva_taxare"`
	Detaliu            map[string]float64 `json:"detaliu"`
}

// RezultatComparativ corespunde 1:1 cu RezultatComparativSchema.
type RezultatComparativ struct {
	Pfa             RezultatFiscal `json:"pfa"`
	SrlMicro        RezultatFiscal `json:"srl_micro"`
	SrlProfit       RezultatFiscal `json:"srl_profit"`
	CelMaiFavorabil string         `json:"cel_mai_favorabil"`
}

// PragRequest corespunde 1:1 cu PragRequestSchema.
type PragRequest struct {
	FormaA                    string  `json:"forma_a"`
	FormaB                    string  `json:"forma_b"`
	VenitMin                  float64 `json:"venit_min"`
	VenitMax                  float64 `json:"venit_max"`
	Pas                       float64 `json:"pas"`
	CheltuieliAnuale          float64 `json:"cheltuieli_anuale"`
	SalariuAdministratorLunar float64 `json:"salariu_administrator_lunar"`
	NumarSalariati            int     `json:"numar_salariati"`
	AmortizareAnuala          float64 `json:"amortizare_anuala"`
}

// PragRezultat corespunde 1:1 cu PragResponseSchema.
type PragRezultat struct {
	FormaA       string   `json:"forma_a"`
	FormaB       string   `json:"forma_b"`
	PragLei      *float64 `json:"prag_lei"`
	Interpretare string   `json:"interpretare"`
}

// ErrorResponse corespunde cu ErrorResponseSchema — răspunsul de eroare
// standard al API-ului pe 4xx/5xx-urile proprii aplicației.
type ErrorResponse struct {
	Eroare  string `json:"eroare"`
	Detaliu string `json:"detaliu"`
}
