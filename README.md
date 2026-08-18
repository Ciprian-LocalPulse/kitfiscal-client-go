# kitfiscal — SDK Go

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/Ciprian-LocalPulse/kitfiscal-client-go.svg)](https://pkg.go.dev/github.com/Ciprian-LocalPulse/kitfiscal-client-go)

Client Go pentru `kitfiscal API` (estimator fiscal PFA / SRL Micro / SRL
Profit, România 2026), plus un CLI nativ compilat static
(`kitfiscal-cli`). Fără dependențe externe — doar biblioteca standard
(`net/http`, `encoding/json`).

Gândit pentru volum mare: procesare paralelă a zeci de mii de fișiere XML
e-Factura / e-Transport pe minut, cu goroutine-uri ieftine și consum de
resurse mult sub un runtime interpretat (Python/PHP/Node) sau cu JVM/CLR.

## Instalare (pachet)

```bash
go get github.com/Ciprian-LocalPulse/kitfiscal-client-go
```

## Utilizare — client simplu

```go
package main

import (
	"context"
	"fmt"

	"github.com/Ciprian-LocalPulse/kitfiscal-client-go/kitfiscal"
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

## Publicare (mirror public + tag, nu un "push" separat)

Repo-ul principal (`kit-fiscal-digital-romania-2026`) e **privat** — conține
motorul de calcul proprietar. Acest SDK Go trebuie să fie public, deci
codul din `sdks/go/` e oglindit automat, la fiecare tag, într-un repo public
separat: [`kitfiscal-client-go`](https://github.com/Ciprian-LocalPulse/kitfiscal-client-go)
(vezi `.github/workflows/mirror-go-sdk.yml`). `go get` citește din acel
mirror, nu din repo-ul privat — modulele Go nu au un pas de "publicare"
separat, `proxy.golang.org` le pune în cache automat la prima cerere.

Pentru a publica o versiune nouă, din repo-ul principal (privat):

```bash
git tag sdks/go/v1.0.0
git push origin sdks/go/v1.0.0
```

Workflow-ul oglindește conținutul lui `sdks/go/` în repo-ul public, la
rădăcină, și etichetează mirror-ul cu `v1.0.0` (fără prefixul `sdks/go/`,
pentru că acolo `go.mod` e deja la rădăcină). După asta, oricine poate
instala:

```bash
go get github.com/Ciprian-LocalPulse/kitfiscal-client-go@v1.0.0
```
