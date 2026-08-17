package kitfiscal

import (
	"context"
	"sync"
)

// BatchResult perechea input/rezultat (sau eroare) pentru o intrare dintr-un
// lot procesat în paralel.
type BatchResult struct {
	Index  int
	Input  VenitInput
	Result RezultatFiscal
	Err    error
}

// PfaBatch calculează PFA pentru mai multe VenitInput în paralel, limitând
// numărul de cereri concurente la concurrency (recomandat: 10-50, în
// funcție de capacitatea serverului kitfiscal API).
//
// Gândit pentru cazuri de tipul "validează zeci de mii de facturi
// e-Factura / declarații e-Transport pe minut" — unde motorul de calcul
// Python e apelat prin API HTTP, dar orchestrarea cererilor concurente și
// backpressure-ul se fac eficient în Go, cu goroutine-uri ieftine în loc de
// thread-uri de sistem de operare.
//
// Rezultatele păstrează indexul din slice-ul de input, deci ordinea poate
// fi refăcută de apelant chiar dacă cererile se termină în ordine diferită.
func (c *Client) PfaBatch(ctx context.Context, inputs []VenitInput, concurrency int) []BatchResult {
	return c.batch(ctx, inputs, concurrency, c.Pfa)
}

// SrlMicroBatch — echivalentul PfaBatch pentru calculatorul SRL Micro.
func (c *Client) SrlMicroBatch(ctx context.Context, inputs []VenitInput, concurrency int) []BatchResult {
	return c.batch(ctx, inputs, concurrency, c.SrlMicro)
}

// SrlProfitBatch — echivalentul PfaBatch pentru calculatorul SRL Profit.
func (c *Client) SrlProfitBatch(ctx context.Context, inputs []VenitInput, concurrency int) []BatchResult {
	return c.batch(ctx, inputs, concurrency, c.SrlProfit)
}

func (c *Client) batch(
	ctx context.Context,
	inputs []VenitInput,
	concurrency int,
	call func(context.Context, VenitInput) (RezultatFiscal, error),
) []BatchResult {
	if concurrency <= 0 {
		concurrency = 10
	}

	results := make([]BatchResult, len(inputs))
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup

	for i, input := range inputs {
		wg.Add(1)
		go func(index int, in VenitInput) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			rezultat, err := call(ctx, in)
			results[index] = BatchResult{Index: index, Input: in, Result: rezultat, Err: err}
		}(i, input)
	}

	wg.Wait()
	return results
}
