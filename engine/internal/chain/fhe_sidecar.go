package chain

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

const (
	defaultSidecarTimeout = 30 * time.Second
	maxSidecarRespBytes   = 1 << 20 // 1 MiB
)

// SidecarClient calls the Node/TS @zama-fhe/relayer-sdk HTTP encryption sidecar.
type SidecarClient struct {
	baseURL    string
	httpClient *http.Client
}

type encryptRequest struct {
	ContractAddress string `json:"contractAddress"`
	UserAddress     string `json:"userAddress"`
	Amount          string `json:"amount"`
}

type encryptResponse struct {
	Handle     string `json:"handle"`
	InputProof string `json:"inputProof"`
}

// NewSidecarClient creates a SidecarClient targeting baseURL (e.g. "http://127.0.0.1:8081").
func NewSidecarClient(baseURL string) *SidecarClient {
	return &SidecarClient{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		httpClient: &http.Client{
			Timeout: defaultSidecarTimeout,
		},
	}
}

// EncryptUint64 requests a Zama fhEVM encrypted externalEuint64 handle and input proof
// for the given contract and user address.
func (c *SidecarClient) EncryptUint64(
	ctx context.Context,
	contractAddr common.Address,
	userAddr common.Address,
	amount uint64,
) ([32]byte, []byte, error) {
	var zeroHandle [32]byte
	if c == nil || c.baseURL == "" {
		return zeroHandle, nil, errors.New("sidecar client base URL is not configured")
	}

	payload := encryptRequest{
		ContractAddress: contractAddr.Hex(),
		UserAddress:     userAddr.Hex(),
		Amount:          strconv.FormatUint(amount, 10),
	}
	reqBody, err := json.Marshal(payload)
	if err != nil {
		return zeroHandle, nil, fmt.Errorf("failed to marshal sidecar encrypt request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/encrypt", bytes.NewReader(reqBody))
	if err != nil {
		return zeroHandle, nil, fmt.Errorf("failed to create sidecar request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return zeroHandle, nil, fmt.Errorf("sidecar /encrypt request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxSidecarRespBytes))
	if err != nil {
		return zeroHandle, nil, fmt.Errorf("failed to read sidecar response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return zeroHandle, nil, fmt.Errorf("sidecar /encrypt returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var parsed encryptResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return zeroHandle, nil, fmt.Errorf("failed to decode sidecar response JSON: %w", err)
	}

	handleBytes, err := decodeHexBytes(parsed.Handle)
	if err != nil {
		return zeroHandle, nil, fmt.Errorf("invalid sidecar handle hex: %w", err)
	}
	if len(handleBytes) != 32 {
		return zeroHandle, nil, fmt.Errorf("invalid sidecar handle length: got %d bytes, want 32", len(handleBytes))
	}

	proofBytes, err := decodeHexBytes(parsed.InputProof)
	if err != nil {
		return zeroHandle, nil, fmt.Errorf("invalid sidecar inputProof hex: %w", err)
	}
	if len(proofBytes) == 0 {
		return zeroHandle, nil, errors.New("sidecar inputProof is empty")
	}

	var handle [32]byte
	copy(handle[:], handleBytes)
	return handle, proofBytes, nil
}

func decodeHexBytes(raw string) ([]byte, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("empty hex string")
	}
	if strings.HasPrefix(trimmed, "0x") || strings.HasPrefix(trimmed, "0X") {
		trimmed = trimmed[2:]
	}
	if trimmed == "" {
		return nil, errors.New("empty hex payload")
	}
	return hex.DecodeString(trimmed)
}
