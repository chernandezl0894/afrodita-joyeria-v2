package ecshop

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestComplaintsClient_Create(t *testing.T) {
	var received ComplaintRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Complaints-Token") != "secret" {
			t.Fatalf("unexpected token: %q", r.Header.Get("X-Complaints-Token"))
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("invalid body: %v", err)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"data":{"uuid":"claim-1","source":"afrodita","claim_type":"claim"}}`))
	}))
	defer server.Close()

	client := NewComplaintsClient(server.URL, "secret", nil)
	result, err := client.Create(context.Background(), ComplaintRequest{
		CustomerName:    "Ana",
		CustomerEmail:   "buyer@example.com",
		ClaimType:       "claim",
		ClaimDetail:     "Detalle del reclamo",
		ClaimOrden:      "Solicitud del reclamo",
		Description:     "Descripción del caso",
		ReclaimedAmount: "99.00",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.UUID != "claim-1" || result.Source != "afrodita" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if received.Source != "afrodita" {
		t.Fatalf("expected source afrodita, got %q", received.Source)
	}
}

func TestComplaintsClient_UpstreamError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"message":"invalid"}`))
	}))
	defer server.Close()

	client := NewComplaintsClient(server.URL, "secret", nil)
	_, err := client.Create(context.Background(), ComplaintRequest{})
	var upstream *UpstreamError
	if !errors.As(err, &upstream) || upstream.Status != http.StatusUnprocessableEntity {
		t.Fatalf("expected UpstreamError 422, got %v", err)
	}
}

func TestComplaintsClient_NotConfigured(t *testing.T) {
	client := NewComplaintsClient("", "", nil)
	_, err := client.Create(context.Background(), ComplaintRequest{})
	if !errors.Is(err, ErrComplaintsNotConfigured) {
		t.Fatalf("expected ErrComplaintsNotConfigured, got %v", err)
	}
}
