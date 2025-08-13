package infra

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Vovarama1992/go-goblin/internal/wallet/ports"
	"github.com/btcsuite/btcutil/base58"
	secp256k1 "github.com/decred/dcrd/dcrec/secp256k1/v4"
	"golang.org/x/crypto/sha3"
)

const sunPerTRX = 1_000_000.0

type TronWebLikeClient struct {
	http   *http.Client
	rpcURL string
	apiKey string
}

func NewTronWebLikeClient() *TronWebLikeClient {
	return &TronWebLikeClient{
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

// --- адреса/ключи как TronWeb.createAccount() (оффлайн) ---
func (c *TronWebLikeClient) CreateAccount(_ context.Context) (address string, privateKey string, err error) {
	priv, err := secp256k1.GeneratePrivateKey()
	if err != nil {
		return "", "", err
	}
	pub := priv.PubKey().SerializeUncompressed() // 65 bytes: 0x04 + X + Y

	// keccak256(pub[1:]) → последние 20 байт
	d := sha3.NewLegacyKeccak256()
	d.Write(pub[1:])
	sum := d.Sum(nil)
	addr20 := sum[len(sum)-20:] // 20 bytes

	// Tron payload: 0x41 + addr20
	payload := append([]byte{0x41}, addr20...)

	// base58check
	h1 := sha256.Sum256(payload)
	h2 := sha256.Sum256(h1[:])
	check := h2[:4]
	full := append(payload, check...)
	addr58 := base58.Encode(full)

	return addr58, hex.EncodeToString(priv.Serialize()), nil
}

// --- TRX balance через /wallet/getaccount (как TronWeb.trx.getBalance) ---
func (c *TronWebLikeClient) GetTRXBalance(ctx context.Context, base58Addr string) (float64, error) {
	addrHex, err := base58ToHex41(base58Addr)
	if err != nil {
		return 0, err
	}
	body := map[string]any{"address": addrHex, "visible": false}
	var out struct {
		Balance *int64 `json:"balance"`
	}
	if err := c.post(ctx, "/wallet/getaccount", body, &out); err != nil {
		return 0, err
	}
	if out.Balance == nil {
		return 0, nil
	}
	return float64(*out.Balance) / sunPerTRX, nil
}

// --- USDT (TRC20) balance через /wallet/triggerconstantcontract: balanceOf(address) ---
func (c *TronWebLikeClient) GetUSDTBalance(ctx context.Context, base58Addr string) (float64, error) {
	// контракт USDT (mainnet)
	const usdtBase58 = "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"
	contractHex, err := base58ToHex41(usdtBase58)
	if err != nil {
		return 0, fmt.Errorf("contract base58->hex: %w", err)
	}
	ownerHex, err := base58ToHex41(base58Addr)
	if err != nil {
		return 0, fmt.Errorf("owner base58->hex: %w", err)
	}

	// 4-байтный метод id для balanceOf(address)
	methodID := "70a08231" // keccak256("balanceOf(address)")[:4]
	// адрес в ABI-параметре: без префикса 41 (только 20 байт), паддинг до 32 байт
	ownerNo41 := strings.TrimPrefix(ownerHex, "41")
	if len(ownerNo41) != 40 {
		return 0, fmt.Errorf("bad owner hex len: %s", ownerNo41)
	}
	parameter := methodID + strings.Repeat("0", 24*2) + ownerNo41 // 24 байта нулей + 20 байт адрес

	body := map[string]any{
		"owner_address":     ownerHex,
		"contract_address":  contractHex,
		"function_selector": "balanceOf(address)",
		"parameter":         parameter,
		"visible":           false,
	}

	var out struct {
		ConstantResult []string `json:"constant_result"` // массив hex-строк (без 0x), big-endian uint
	}
	if err := c.post(ctx, "/wallet/triggerconstantcontract", body, &out); err != nil {
		return 0, err
	}
	if len(out.ConstantResult) == 0 {
		return 0, nil
	}
	// значение — uint256 в hex; у USDT 6 знаков после запятой
	rawHex := out.ConstantResult[0]
	if rawHex == "" {
		return 0, nil
	}
	// обрежем ведущие нули
	rawHex = strings.TrimLeft(rawHex, "0")
	if rawHex == "" {
		return 0, nil
	}
	// перевести в десятичную строку можно big.Int, но нам хватит деления на 1e6 после парсинга
	bi := new(big.Int)
	if _, ok := bi.SetString(rawHex, 16); !ok {
		return 0, fmt.Errorf("bad hex %q", rawHex)
	}
	// bi / 1e6
	flt, _ := new(big.Rat).SetFrac(bi, big.NewInt(1_000_000)).Float64()
	return flt, nil
}

func (c *TronWebLikeClient) post(ctx context.Context, path string, in any, out any) error {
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

func base58ToHex41(b58 string) (string, error) {
	raw := base58.Decode(b58)
	if len(raw) < 5 {
		return "", fmt.Errorf("bad base58")
	}
	// откидываем 4 байта checksum
	payload := raw[:len(raw)-4]
	// проверка чексуммы (по желанию)
	return strings.ToUpper(hex.EncodeToString(payload)), nil
}

var _ ports.TronClient = (*TronWebLikeClient)(nil)
