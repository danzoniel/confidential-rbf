package chain

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestSidecarClientEncryptUint64_Success(t *testing.T) {
	contractAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	userAddr := common.HexToAddress("0x2222222222222222222222222222222222222222")
	const amount uint64 = 1234567890

	expectedHandleBytes := bytes.Repeat([]byte{0xab}, 32)
	expectedProofBytes := []byte{0xde, 0xad, 0xbe, 0xef, 0x01, 0x02}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/encrypt" {
			t.Fatalf("expected /encrypt, got %s", r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Fatalf("expected application/json Content-Type, got %q", ct)
		}

		var body struct {
			ContractAddress string `json:"contractAddress"`
			UserAddress     string `json:"userAddress"`
			Amount          string `json:"amount"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode request JSON: %v", err)
		}

		if body.ContractAddress != contractAddr.Hex() {
			t.Fatalf("contractAddress = %q, want %q", body.ContractAddress, contractAddr.Hex())
		}
		if body.UserAddress != userAddr.Hex() {
			t.Fatalf("userAddress = %q, want %q", body.UserAddress, userAddr.Hex())
		}
		if body.Amount != "1234567890" {
			t.Fatalf("amount = %q, want %q", body.Amount, "1234567890")
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"handle":     "0x" + hex.EncodeToString(expectedHandleBytes),
			"inputProof": "0x" + hex.EncodeToString(expectedProofBytes),
		})
	}))
	defer srv.Close()

	client := NewSidecarClient(srv.URL)
	handle, proof, err := client.EncryptUint64(context.Background(), contractAddr, userAddr, amount)
	if err != nil {
		t.Fatalf("EncryptUint64 returned unexpected error: %v", err)
	}

	if !bytes.Equal(handle[:], expectedHandleBytes) {
		t.Fatalf("handle = %x, want %x", handle[:], expectedHandleBytes)
	}
	if !bytes.Equal(proof, expectedProofBytes) {
		t.Fatalf("proof = %x, want %x", proof, expectedProofBytes)
	}
}

func TestSidecarClientEncryptUint64_Non200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"Encryption failed"}`))
	}))
	defer srv.Close()

	client := NewSidecarClient(srv.URL)
	_, _, err := client.EncryptUint64(
		context.Background(),
		common.HexToAddress("0x1111111111111111111111111111111111111111"),
		common.HexToAddress("0x2222222222222222222222222222222222222222"),
		5000000,
	)
	if err == nil {
		t.Fatal("expected error for HTTP 500 response, got nil")
	}
}

func TestSidecarClientEncryptUint64_InvalidResponse(t *testing.T) {
	validHandle := "0x" + strings.Repeat("aa", 32)
	validProof := "0xdeadbeef"

	tests := []struct {
		name string
		body string
	}{
		{
			name: "malformed json",
			body: `{not-json`,
		},
		{
			name: "handle too short",
			body: `{"handle":"0x1234","inputProof":"` + validProof + `"}`,
		},
		{
			name: "handle too long",
			body: `{"handle":"0x` + strings.Repeat("aa", 33) + `","inputProof":"` + validProof + `"}`,
		},
		{
			name: "handle invalid hex",
			body: `{"handle":"0x` + strings.Repeat("zz", 32) + `","inputProof":"` + validProof + `"}`,
		},
		{
			name: "inputProof invalid hex",
			body: `{"handle":"` + validHandle + `","inputProof":"0xzzzz"}`,
		},
		{
			name: "inputProof empty",
			body: `{"handle":"` + validHandle + `","inputProof":"0x"}`,
		},
		{
			name: "inputProof missing",
			body: `{"handle":"` + validHandle + `","inputProof":""}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			client := NewSidecarClient(srv.URL)
			_, _, err := client.EncryptUint64(
				context.Background(),
				common.HexToAddress("0x1111111111111111111111111111111111111111"),
				common.HexToAddress("0x2222222222222222222222222222222222222222"),
				100,
			)
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
