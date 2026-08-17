package kitfiscal

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestPfaDecodeazaRezultatulCorect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/pfa" {
			t.Fatalf("cerere neașteptată: %s %s", r.Method, r.URL.Path)
		}
		var decoded VenitInput
		if err := json.NewDecoder(r.Body).Decode(&decoded); err != nil {
			t.Fatalf("decodare corp eșuată: %v", err)
		}
		if decoded.VenitBrutAnual != 100000 {
			t.Fatalf("venit_brut_anual neașteptat: %v", decoded.VenitBrutAnual)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(RezultatFiscal{
			FormaJuridica:      "PFA sistem real",
			VenitBrutAnual:     100000,
			TotalTaxe:          26135,
			VenitNetRamas:      53865,
			RataEfectivaTaxare: 0.26135,
			Detaliu:            map[string]float64{"cas": 12150},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	rezultat, err := client.Pfa(context.Background(), NewVenitInput(100000, 20000))
	if err != nil {
		t.Fatalf("eroare neașteptată: %v", err)
	}
	if rezultat.TotalTaxe != 26135 {
		t.Errorf("total_taxe = %v, așteptat 26135", rezultat.TotalTaxe)
	}
	if rezultat.VenitNetRamas != 53865 {
		t.Errorf("venit_net_ramas = %v, așteptat 53865", rezultat.VenitNetRamas)
	}
}

func TestEroare4xxNuEsteReincercata(t *testing.T) {
	var apeluri int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&apeluri, 1)
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(ErrorResponse{Eroare: "ValueError", Detaliu: "venit invalid"})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	_, err := client.Pfa(context.Background(), NewVenitInput(1000, 0))
	if err == nil {
		t.Fatal("se aștepta o eroare")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("tip de eroare neașteptat: %T", err)
	}
	if apiErr.StatusCode != 422 {
		t.Errorf("status = %d, așteptat 422", apiErr.StatusCode)
	}
	if got := atomic.LoadInt32(&apeluri); got != 1 {
		t.Errorf("apeluri = %d, așteptat 1 (fără retry pe 4xx)", got)
	}
}

func TestEroare5xxEsteReincercataApoiEsueaza(t *testing.T) {
	var apeluri int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&apeluri, 1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.MaxRetries = 2
	_, err := client.Health(context.Background())
	if err == nil {
		t.Fatal("se aștepta o eroare")
	}
	if got := atomic.LoadInt32(&apeluri); got != 3 {
		t.Errorf("apeluri = %d, așteptat 3 (1 + maxRetries(2))", got)
	}
}

func TestPfaBatchProceseazaToateIntrarile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var decoded VenitInput
		json.NewDecoder(r.Body).Decode(&decoded)
		json.NewEncoder(w).Encode(RezultatFiscal{
			FormaJuridica:  "PFA sistem real",
			VenitBrutAnual: decoded.VenitBrutAnual,
			TotalTaxe:      decoded.VenitBrutAnual * 0.26,
			VenitNetRamas:  decoded.VenitBrutAnual * 0.74,
			Detaliu:        map[string]float64{},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	inputs := make([]VenitInput, 25)
	for i := range inputs {
		inputs[i] = NewVenitInput(float64(100000+i*1000), 20000)
	}

	results := client.PfaBatch(context.Background(), inputs, 5)
	if len(results) != 25 {
		t.Fatalf("rezultate = %d, așteptat 25", len(results))
	}
	for i, r := range results {
		if r.Err != nil {
			t.Errorf("rezultat[%d] are eroare: %v", i, r.Err)
		}
		if r.Result.VenitBrutAnual != inputs[i].VenitBrutAnual {
			t.Errorf("rezultat[%d] venit=%v, așteptat=%v (ordinea trebuie păstrată)", i, r.Result.VenitBrutAnual, inputs[i].VenitBrutAnual)
		}
	}
}
