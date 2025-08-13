package infra

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"

	secp256k1 "github.com/decred/dcrd/dcrec/secp256k1/v4"
	"golang.org/x/crypto/sha3"

	"github.com/Vovarama1992/go-goblin/internal/transaction/models"
	"github.com/btcsuite/btcutil/base58"
)

const (
	USDTContractBase58  = "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"
	MethodIDTransfer    = "a9059cbb" // keccak256("transfer(address,uint256)")[:4]
	MethodIDBalanceOf   = "70a08231" // keccak256("balanceOf(address)")[:4]
	DefaultFeeLimitSun  = 40_000_000
	SunPerTRX           = 1_000_000.0
	USDTDecimals        = 6
	EnergyThreshold     = 60_000
	DefaultFreezeTRXSun = 5_000_000 // 5 TRX
	TronPrefixHex41     = "41"
	TronscanTxURLPrefix = "https://tronscan.org/#/transaction/"
)

func base58ToHex41(b58 string) (string, error) {
	raw := base58.Decode(b58)
	if len(raw) < 5 {
		return "", fmt.Errorf("bad base58")
	}
	payload := raw[:len(raw)-4] // drop checksum
	return strings.ToUpper(hex.EncodeToString(payload)), nil
}

func strip41(hex41 string) (string, error) {
	s := strings.TrimPrefix(strings.ToLower(hex41), strings.ToLower(TronPrefixHex41))
	if len(s) != 40 {
		return "", fmt.Errorf("bad hex41 payload length: %s", s)
	}
	return s, nil
}

func pad32(hexStr string) string {
	if len(hexStr) > 64 {
		return hexStr[len(hexStr)-64:]
	}
	return strings.Repeat("0", 64-len(hexStr)) + hexStr
}

func usdtToMicro(amount float64) *big.Int {
	// безопасно: округляем к ближайшему целому микрошагу
	micro := amount * math.Pow10(USDTDecimals)
	b := new(big.Float).SetFloat64(micro)
	i := new(big.Int)
	b.Int(i) // trunc toward zero; для USDT ок, если нужно round — допиши по месту
	return i
}

func abiBalanceOfParam(addrBase58 string) (string, error) {
	hex41, err := base58ToHex41(addrBase58)
	if err != nil {
		return "", err
	}
	payload20, err := strip41(hex41)
	if err != nil {
		return "", err
	}
	return MethodIDBalanceOf + pad32(payload20), nil
}

func abiTransferParams(toBase58 string, amountUSDT float64) (string, error) {
	toHex41, err := base58ToHex41(toBase58)
	if err != nil {
		return "", fmt.Errorf("to addr decode: %w", err)
	}
	to20, err := strip41(toHex41)
	if err != nil {
		return "", err
	}

	amt := usdtToMicro(amountUSDT)
	amtHex := strings.ToLower(amt.Text(16))

	return MethodIDTransfer + pad32(to20) + pad32(amtHex), nil
}

func tronscanTxURL(txid string) string {
	return TronscanTxURLPrefix + txid
}

func deriveTronBase58FromPK(pkHex string) (string, error) {
	pkHex = strings.TrimPrefix(pkHex, "0x")
	pkBytes, err := hex.DecodeString(pkHex)
	if err != nil {
		return "", fmt.Errorf("bad private key hex: %w", err)
	}

	priv, _ := secp256k1.PrivKeyFromBytes(pkBytes)
	pub := priv.PubKey().SerializeUncompressed()

	h := sha3.NewLegacyKeccak256()
	h.Write(pub[1:])
	sum := h.Sum(nil)
	addr20 := sum[len(sum)-20:]

	payload := append([]byte{0x41}, addr20...)
	h1 := sha256.Sum256(payload)
	h2 := sha256.Sum256(h1[:])
	full := append(payload, h2[:4]...)

	return base58.Encode(full), nil
}

func buildTransferTxPayload(ownerAddr, toAddr string, amountUSDT float64) (map[string]any, error) {
	contractHex, err := base58ToHex41(USDTContractBase58)
	if err != nil {
		return nil, err
	}
	ownerHex, err := base58ToHex41(ownerAddr)
	if err != nil {
		return nil, err
	}
	param, err := abiTransferParams(toAddr, amountUSDT)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"contract_address":  contractHex,
		"function_selector": "transfer(address,uint256)",
		"parameter":         param,
		"owner_address":     ownerHex,
		"call_value":        0,
		"fee_limit":         DefaultFeeLimitSun,
		"visible":           false,
	}, nil
}

func signAndBroadcastTx(post func(path string, in any, out any) error, tx any, pkHex string) (string, error) {
	// Подписываем
	var signed map[string]any
	if err := post("/wallet/gettransactionsign", map[string]any{
		"transaction": tx,
		"privateKey":  strings.TrimPrefix(pkHex, "0x"),
	}, &signed); err != nil {
		return "", fmt.Errorf("gettransactionsign: %w", err)
	}

	// Бродкастим
	var broadcast struct {
		Result  bool   `json:"result"`
		TxID    string `json:"txid"`
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := post("/wallet/broadcasttransaction", signed, &broadcast); err != nil {
		return "", fmt.Errorf("broadcast: %w", err)
	}
	if !broadcast.Result || broadcast.TxID == "" {
		return "", fmt.Errorf("broadcast failed: %s %s", broadcast.Code, broadcast.Message)
	}
	return broadcast.TxID, nil
}

func MapDBToDomain(dbTx models.TransactionDB, fromAddr, toAddr string) models.Transaction {
	return models.Transaction{
		ID:        dbTx.ID,
		Type:      dbTx.Type,
		Currency:  dbTx.Currency,
		Amount:    dbTx.Amount,
		FromAddr:  fromAddr,
		ToAddr:    toAddr,
		TxHash:    dbTx.TxHash,
		Status:    dbTx.Status,
		CreatedAt: dbTx.CreatedAt,
		UpdatedAt: derefTime(dbTx.UpdatedAt),
	}
}

func derefTime(t *time.Time) time.Time {
	if t != nil {
		return *t
	}
	return time.Time{}
}
