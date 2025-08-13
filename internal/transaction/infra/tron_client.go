package infra

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Vovarama1992/go-goblin/internal/transaction/models"
	"github.com/Vovarama1992/go-goblin/internal/transaction/ports"
)

const sunPerTRX = 1_000_000.0

type TronHTTPClient struct {
	http   *http.Client
	rpcURL string
	apiKey string
}

func NewTronHTTPClient() *TronHTTPClient {
	return &TronHTTPClient{
		http:   &http.Client{Timeout: 10 * time.Second},
		rpcURL: envOr("TRON_RPC", "https://api.trongrid.io"),
		apiKey: os.Getenv("TRONGRID_API_KEY"),
	}
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// --- TronClient methods ---

func (c *TronHTTPClient) GetTransactionInfo(ctx context.Context, txid string) (*models.TransactionInfo, error) {
	var out struct {
		ID               string `json:"id"`
		BlockNumber      int64  `json:"blockNumber"`
		BlockTimestamp   int64  `json:"blockTimeStamp"`
		Fee              int64  `json:"fee"`
		EnergyUsageTotal int64  `json:"energy_usage_total"`
		Receipt          struct {
			Result string `json:"result"`
		} `json:"receipt"`
		Log []any `json:"log"`
	}

	if err := c.post(ctx, "/wallet/gettransactioninfobyid", map[string]any{"value": txid}, &out); err != nil {
		return nil, err
	}

	return &models.TransactionInfo{
		TxID:           out.ID,
		Status:         out.Receipt.Result,
		BlockNumber:    out.BlockNumber,
		BlockTimestamp: out.BlockTimestamp,
		FeeInTRX:       float64(out.Fee) / sunPerTRX,
		EnergyUsed:     out.EnergyUsageTotal,
		Logs:           out.Log,
	}, nil
}

func (c *TronHTTPClient) GetAccountResources(ctx context.Context, address string) (*models.AccountResources, error) {
	addrHex, err := base58ToHex41(address)
	if err != nil {
		return nil, err
	}

	var out struct {
		EnergyLimit int64 `json:"EnergyLimit"`
		EnergyUsed  int64 `json:"EnergyUsed"`
	}

	if err := c.post(ctx, "/wallet/getaccountresource", map[string]any{"address": addrHex}, &out); err != nil {
		return nil, err
	}

	return &models.AccountResources{
		EnergyLimit: out.EnergyLimit,
		EnergyUsed:  out.EnergyUsed,
	}, nil
}

func (c *TronHTTPClient) FreezeBalanceForEnergy(ctx context.Context, address, privateKey string, amountTRX float64) error {
	addrHex, err := base58ToHex41(address)
	if err != nil {
		return err
	}

	body := map[string]any{
		"owner_address":   addrHex,
		"frozen_balance":  int64(amountTRX * sunPerTRX),
		"frozen_duration": 3,
		"resource":        "ENERGY",
	}

	var out map[string]any
	return c.post(ctx, "/wallet/freezebalance", body, &out)
}

func (c *TronHTTPClient) SimulateTransferFee(ctx context.Context, fromAddr string, amount float64) (float64, error) {
	contractHex, err := base58ToHex41(USDTContractBase58)
	if err != nil {
		return 0, err
	}
	fromHex, err := base58ToHex41(fromAddr)
	if err != nil {
		return 0, err
	}

	param, err := abiTransferParams(fromAddr, amount) // симулируем "на себя"
	if err != nil {
		return 0, err
	}

	var out map[string]any
	err = c.post(ctx, "/wallet/triggersmartcontract", map[string]any{
		"contract_address":  contractHex,
		"function_selector": "transfer(address,uint256)",
		"parameter":         param,
		"owner_address":     fromHex,
		"call_value":        0,
		"fee_limit":         DefaultFeeLimitSun,
		"visible":           false,
	}, &out)
	if err != nil {
		return 0, err
	}

	if tx, ok := out["transaction"].(map[string]any); ok {
		if raw, ok := tx["raw_data"].(map[string]any); ok {
			switch v := raw["fee_limit"].(type) {
			case float64:
				return v / SunPerTRX, nil
			case json.Number:
				f, _ := v.Float64()
				return f / SunPerTRX, nil
			}
		}
	}
	return 0, fmt.Errorf("fee_limit not found in response")
}

func (c *TronHTTPClient) TransferUSDT(ctx context.Context, senderAddr, senderPK, recipientAddr string, amount float64) (*models.TransferResult, error) {
	// 1) Проверяем приватный ключ
	derived, err := deriveTronBase58FromPK(senderPK)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(derived, senderAddr) {
		return nil, fmt.Errorf("private key does not match sender address")
	}

	// 2) Собираем payload
	payload, err := buildTransferTxPayload(senderAddr, recipientAddr, amount)
	if err != nil {
		return nil, err
	}

	// 3) Вызываем triggerSmartContract
	var triggerResp struct {
		Transaction any `json:"transaction"`
	}
	if err := c.post(ctx, "/wallet/triggersmartcontract", payload, &triggerResp); err != nil {
		return nil, fmt.Errorf("triggerSmartContract: %w", err)
	}
	if triggerResp.Transaction == nil {
		return nil, fmt.Errorf("no transaction in trigger response")
	}

	// 4) Подписываем и бродкастим
	txid, err := signAndBroadcastTx(
		func(path string, in any, out any) error { return c.post(ctx, path, in, out) },
		triggerResp.Transaction,
		senderPK,
	)
	if err != nil {
		return nil, err
	}

	// 5) Возвращаем результат
	return &models.TransferResult{
		TxHash:      txid,
		Status:      "COMPLETED",
		TrackingURL: tronscanTxURL(txid),
		FeeInUSDT:   0, // можно дорассчитать позже
	}, nil
}

func (c *TronHTTPClient) post(ctx context.Context, path string, in any, out any) error {
	b, _ := json.Marshal(in)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.rpcURL+path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("TRON-PRO-API-KEY", c.apiKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		data, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("tron rpc %s status %d: %s", path, resp.StatusCode, string(data))
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

var _ ports.TronClient = (*TronHTTPClient)(nil)
