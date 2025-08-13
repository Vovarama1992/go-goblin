package infra

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Vovarama1992/go-goblin/internal/transaction/ports"
)

type httpRateProvider struct {
	client *http.Client
	apiURL string
}

func NewHTTPRateProvider(apiURL string) ports.RateProvider {
	return &httpRateProvider{
		client: &http.Client{Timeout: 5 * time.Second},
		apiURL: apiURL,
	}
}

func (p *httpRateProvider) GetTRXtoUSDT(ctx context.Context) (float64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.apiURL, nil)
	if err != nil {
		return 0, err
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return 0, fmt.Errorf("rate provider returned status %d", resp.StatusCode)
	}

	// Пример для API CoinGecko:
	// { "tron": { "usdt": 0.098 } }
	var data map[string]map[string]float64
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return 0, err
	}

	price, ok := data["tron"]["usdt"]
	if !ok {
		return 0, fmt.Errorf("no trx->usdt rate in response")
	}
	return price, nil
}
