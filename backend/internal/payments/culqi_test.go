package payments

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCulqiCharge_201Without3DS(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/charges" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"chr_1","reference_code":"ref_1","outcome":{"type":"venta_exitosa"}}`))
	}))
	defer server.Close()

	client := NewCulqi(server.URL, "sk_test", false)
	charge, err := client.Charge(context.Background(), ChargeRequest{
		Amount:   1000,
		Currency: "PEN",
		Email:    "buyer@example.com",
		SourceID: "tkn_1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if charge.ID != "chr_1" || charge.Outcome != "venta_exitosa" {
		t.Fatalf("unexpected charge: %+v", charge)
	}
}

func TestCulqiCharge_200ReviewRequires3DS(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"action_code":"REVIEW"}`))
	}))
	defer server.Close()

	client := NewCulqi(server.URL, "sk_test", false)
	_, err := client.Charge(context.Background(), ChargeRequest{
		Amount:   1000,
		Currency: "PEN",
		Email:    "buyer@example.com",
		SourceID: "tkn_1",
	})
	if !errors.Is(err, Err3DSRequired) {
		t.Fatalf("expected Err3DSRequired, got %v", err)
	}
}

func TestCulqiCharge_SendsAntifraudAnd3DSParameters(t *testing.T) {
	var received map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("invalid body: %v", err)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"chr_2","outcome":{"type":"venta_exitosa"}}`))
	}))
	defer server.Close()

	client := NewCulqi(server.URL, "sk_test", false)
	_, err := client.Charge(context.Background(), ChargeRequest{
		Amount:      1000,
		Currency:    "PEN",
		Email:       "buyer@example.com",
		SourceID:    "tkn_1",
		DeviceID:    "device-1",
		FirstName:   "Ana",
		LastName:    "Perez",
		Phone:       "999999999",
		Address:     "Av. Siempre Viva 123",
		City:        "Miraflores",
		CountryCode: "PE",
		Authentication3DS: &Authentication3DS{
			ECI:                          "05",
			XID:                          "xid-1",
			CAVV:                         "cavv-1",
			ProtocolVersion:              "2.1.0",
			DirectoryServerTransactionID: "directory-1",
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	antifraud, ok := received["antifraud_details"].(map[string]any)
	if !ok {
		t.Fatalf("missing antifraud_details: %+v", received)
	}
	if antifraud["device_finger_print_id"] != "device-1" {
		t.Fatalf("unexpected device id: %+v", antifraud)
	}
	if antifraud["first_name"] != "Ana" || antifraud["country_code"] != "PE" {
		t.Fatalf("unexpected antifraud details: %+v", antifraud)
	}

	tds, ok := received["authentication_3DS"].(map[string]any)
	if !ok {
		t.Fatalf("missing authentication_3DS: %+v", received)
	}
	if tds["xid"] != "xid-1" || tds["directoryServerTransactionId"] != "directory-1" {
		t.Fatalf("unexpected 3DS parameters: %+v", tds)
	}
}

func TestCulqiCharge_400ReturnsChargeError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"user_message":"Tarjeta rechazada"}`))
	}))
	defer server.Close()

	client := NewCulqi(server.URL, "sk_test", false)
	_, err := client.Charge(context.Background(), ChargeRequest{
		Amount:   1000,
		Currency: "PEN",
		Email:    "buyer@example.com",
		SourceID: "tkn_1",
	})
	if !errors.Is(err, ErrChargeFailed) {
		t.Fatalf("expected ErrChargeFailed, got %v", err)
	}
}
