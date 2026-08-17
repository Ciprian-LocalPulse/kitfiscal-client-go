package kitfiscal

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// APIError este întoarsă când serviciul kitfiscal răspunde cu un status
// HTTP de eroare (4xx/5xx) sau când răspunsul nu poate fi decodat.
type APIError struct {
	StatusCode   int
	ResponseBody string
	Message      string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("kitfiscal API: %s (status %d)", e.Message, e.StatusCode)
}

// Client este un client HTTP subțire peste kitfiscal API. Sigur pentru
// utilizare concurentă din mai multe goroutine-uri — reutilizează un singur
// *http.Client, ca recomandarea standard din net/http.
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
	MaxRetries int
}

// NewClient construiește un client cu setări implicite rezonabile
// (timeout 15s, 2 reîncercări pe erori 5xx).
func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL:    strings.TrimRight(baseURL, "/") + "/",
		HTTPClient: &http.Client{Timeout: 15 * time.Second},
		MaxRetries: 2,
	}
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	url := c.BaseURL + strings.TrimLeft(path, "/")

	var bodyReader *bytes.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("codare JSON eșuată: %w", err)
		}
		bodyReader = bytes.NewReader(encoded)
	} else {
		bodyReader = bytes.NewReader(nil)
	}

	var lastErr error
	for attempt := 0; attempt <= c.MaxRetries; attempt++ {
		bodyReader.Seek(0, io.SeekStart)
		req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
		if err != nil {
			return fmt.Errorf("construire cerere eșuată: %w", err)
		}
		req.Header.Set("Accept", "application/json")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if c.APIKey != "" {
			req.Header.Set("Authorization", "Bearer "+c.APIKey)
		}

		resp, err := c.HTTPClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("eroare de rețea la %s %s: %w", method, path, err)
			if attempt < c.MaxRetries {
				time.Sleep(time.Duration(200*(attempt+1)) * time.Millisecond)
				continue
			}
			return lastErr
		}

		respBody, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("citire răspuns eșuată: %w", readErr)
		}

		if resp.StatusCode >= 500 && attempt < c.MaxRetries {
			lastErr = &APIError{
				StatusCode:   resp.StatusCode,
				ResponseBody: string(respBody),
				Message:      fmt.Sprintf("server a răspuns cu %d, reîncercare %d/%d", resp.StatusCode, attempt+1, c.MaxRetries),
			}
			time.Sleep(time.Duration(200*(attempt+1)) * time.Millisecond)
			continue
		}

		if resp.StatusCode >= 400 {
			return &APIError{
				StatusCode:   resp.StatusCode,
				ResponseBody: string(respBody),
				Message:      fmt.Sprintf("%s %s a eșuat", method, path),
			}
		}

		if out != nil {
			if err := json.Unmarshal(respBody, out); err != nil {
				return fmt.Errorf("decodare JSON eșuată pentru %s %s: %w", method, path, err)
			}
		}
		return nil
	}
	return lastErr
}

// Health interoghează endpoint-ul de liveness/readiness.
func (c *Client) Health(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := c.do(ctx, http.MethodGet, "health", nil, &out)
	return out, err
}

// Parametri întoarce parametrii fiscali 2026 folosiți implicit de API.
func (c *Client) Parametri(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := c.do(ctx, http.MethodGet, "parametri", nil, &out)
	return out, err
}

// Pfa calculează taxele pentru un PFA la sistem real.
func (c *Client) Pfa(ctx context.Context, input VenitInput) (RezultatFiscal, error) {
	var out RezultatFiscal
	err := c.do(ctx, http.MethodPost, "pfa", input, &out)
	return out, err
}

// SrlMicro calculează taxele pentru un SRL microîntreprindere.
func (c *Client) SrlMicro(ctx context.Context, input VenitInput) (RezultatFiscal, error) {
	var out RezultatFiscal
	err := c.do(ctx, http.MethodPost, "srl-micro", input, &out)
	return out, err
}

// SrlProfit calculează taxele pentru un SRL la impozit pe profit.
func (c *Client) SrlProfit(ctx context.Context, input VenitInput) (RezultatFiscal, error) {
	var out RezultatFiscal
	err := c.do(ctx, http.MethodPost, "srl-profit", input, &out)
	return out, err
}

// Compara rulează PFA, SRL Micro și SRL Profit pe același input.
func (c *Client) Compara(ctx context.Context, input VenitInput) (RezultatComparativ, error) {
	var out RezultatComparativ
	err := c.do(ctx, http.MethodPost, "compara", input, &out)
	return out, err
}

// Prag găsește pragul de venit la care forma_b devine mai avantajoasă.
func (c *Client) Prag(ctx context.Context, req PragRequest) (PragRezultat, error) {
	var out PragRezultat
	err := c.do(ctx, http.MethodPost, "prag", req, &out)
	return out, err
}
