// Command kitfiscal-cli este un CLI nativ, compilat static, peste
// kitfiscal API — util pentru scripting și pentru procesare batch (ex.
// dintr-un pipeline CI/CD sau un cron job) fără dependența de un runtime
// Python/Node/JVM instalat pe mașina care rulează comanda.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Ciprian-LocalPulse/kit-fiscal-digital-romania-2026/sdks/go/kitfiscal"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	comanda := os.Args[1]
	fs := flag.NewFlagSet(comanda, flag.ExitOnError)
	baseURL := fs.String("url", "http://localhost:8000/", "URL de bază al kitfiscal API")
	venit := fs.Float64("venit", 0, "Venit brut anual, lei")
	cheltuieli := fs.Float64("cheltuieli", 0, "Cheltuieli anuale deductibile, lei")
	salariu := fs.Float64("salariu", 0, "Salariu administrator lunar, lei")
	salariati := fs.Int("salariati", 0, "Număr salariați")
	_ = fs.Parse(os.Args[2:])

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	client := kitfiscal.NewClient(*baseURL)
	input := kitfiscal.VenitInput{
		VenitBrutAnual:            *venit,
		CheltuieliAnuale:          *cheltuieli,
		SalariuAdministratorLunar: *salariu,
		NumarSalariati:            *salariati,
		BazaCasOptiune:            kitfiscal.BazaCasMinim,
	}

	var (
		out any
		err error
	)

	switch comanda {
	case "pfa":
		out, err = client.Pfa(ctx, input)
	case "srl-micro":
		out, err = client.SrlMicro(ctx, input)
	case "srl-profit":
		out, err = client.SrlProfit(ctx, input)
	case "compara":
		out, err = client.Compara(ctx, input)
	case "health":
		out, err = client.Health(ctx)
	default:
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "eroare:", err)
		os.Exit(1)
	}

	encoded, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(encoded))
}

func printUsage() {
	fmt.Fprintln(os.Stderr, `kitfiscal-cli — client de linie de comandă pentru kitfiscal API

Utilizare:
  kitfiscal-cli <comanda> [flags]

Comenzi:
  health                verifică disponibilitatea API-ului
  pfa                    calculează taxele pentru un PFA
  srl-micro               calculează taxele pentru un SRL microîntreprindere
  srl-profit               calculează taxele pentru un SRL la impozit pe profit
  compara                  compară toate cele trei forme juridice

Flags:
  -url string          URL de bază al kitfiscal API (implicit: http://localhost:8000/)
  -venit float          venit brut anual, lei
  -cheltuieli float      cheltuieli anuale deductibile, lei
  -salariu float          salariu administrator lunar, lei
  -salariati int           număr salariați

Exemplu:
  kitfiscal-cli pfa -venit 250000 -cheltuieli 60000 -url http://localhost:8000/`)
}
