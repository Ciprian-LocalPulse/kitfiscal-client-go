# kitfiscal — SDK Go

Client Go pentru `kitfiscal API` (estimator fiscal PFA / SRL Micro / SRL
Profit, România 2026), plus un CLI nativ compilat static
(`kitfiscal-cli`). Fără dependențe externe — doar biblioteca standard
(`net/http`, `encoding/json`).

Gândit pentru volum mare: procesare paralelă a zeci de mii de fișiere XML
e-Factura / e-Transport pe minut, cu goroutine-uri ieftine și consum de
resurse mult sub un runtime interpretat (Python/PHP/Node) sau cu JVM/CLR.

## Instalare (pachet)

```bash
go get github.com/Ciprian-LocalPulse/kit-fiscal-digital-romania-2026/sdks/go
```

## Utilizare — client simplu

```go
package main

import (
	"context"
	"fmt"

	"github.com/Ciprian-LocalPulse/kit-fiscal-digital-romania-2026/sdks/go/kitfiscal"
)

func main() {
	client := kitfiscal.NewClient("https://api.exemplu.ro/kitfiscal/")
	rezultat, err := client.Pfa(context.Background(), kitfiscal.NewVenitInput(250_000, 60_000))
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s: %.2f lei net\n", rezultat.FormaJuridica, rezultat.VenitNetRamas)
}
```

## Utilizare — procesare în paralel (batch)

```go
inputs := []kitfiscal.VenitInput{
	kitfiscal.NewVenitInput(100_000, 20_000),
	kitfiscal.NewVenitInput(250_000, 60_000),
	kitfiscal.NewVenitInput(500_000, 120_000),
	// ... mii de intrări
}

// concurrency = numărul maxim de cereri simultane către server
results := client.PfaBatch(context.Background(), inputs, 20)

for _, r := range results {
	if r.Err != nil {
		fmt.Printf("intrarea %d a eșuat: %v\n", r.Index, r.Err)
		continue
	}
	fmt.Printf("intrarea %d: %.2f lei net\n", r.Index, r.Result.VenitNetRamas)
}
```

Ordinea rezultatelor corespunde exact ordinii din slice-ul de input, chiar
dacă cererile HTTP se termină în altă ordine — util când rezultatele trebuie
realiniate cu fișierele XML originale procesate.

## CLI

```bash
go build -o kitfiscal-cli ./cmd/kitfiscal-cli

./kitfiscal-cli pfa -venit 250000 -cheltuieli 60000 -url http://localhost:8000/
./kitfiscal-cli compara -venit 300000 -cheltuieli 50000 -url http://localhost:8000/
./kitfiscal-cli health -url http://localhost:8000/
```

Binarul rezultat e static și nu are nicio dependență de runtime — poate fi
copiat direct pe orice mașină Linux/macOS/Windows x86-64 sau ARM64 fără
Python, Node sau JVM instalate, ceea ce îl face potrivit pentru imagini
Docker minimale sau job-uri cron simple.

## Gestionarea erorilor

Orice răspuns HTTP 4xx/5xx întoarce `*kitfiscal.APIError`, cu `StatusCode` și
`ResponseBody` disponibile. Erorile 5xx sunt reîncercate automat
(`Client.MaxRetries`, implicit 2); erorile 4xx (validare) nu sunt
reîncercate.

```go
rezultat, err := client.Pfa(ctx, input)
var apiErr *kitfiscal.APIError
if errors.As(err, &apiErr) {
	log.Printf("kitfiscal API a eșuat: status %d, corp: %s", apiErr.StatusCode, apiErr.ResponseBody)
}
```

## Testare

```bash
go test ./... -v
```

Testele folosesc `httptest.Server` — pornesc un server HTTP real, local, în
procesul de test, deci verifică efectiv formatul cererilor/răspunsurilor, nu
doar un mock in-memory.
