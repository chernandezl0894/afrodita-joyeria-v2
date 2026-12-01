package dynamo

import (
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/orders"
)

func TestOrderRoundTripKeepsShippingNames(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	order := orders.Order{
		ID:            "order-1",
		PublicToken:   "token-1",
		Status:        orders.StatusSynced,
		PaymentStatus: "paid",
		Currency:      "PEN",
		Subtotal:      19000,
		ShippingTotal: 1000,
		GrandTotal:    20000,
		Customer:      orders.Customer{Email: "buyer@example.com"},
		Shipping: orders.Shipping{
			CountryID:      1,
			DepartmentID:   40,
			ProvinceID:     128,
			DistrictID:     1,
			DepartmentName: "Lima",
			ProvinceName:   "Lima",
			DistrictName:   "Miraflores",
			AddressLine:    "Av. Test 123",
			Reference:      "Frente al parque",
			Method:         "delivery",
			Cost:           1000,
		},
		Items:     []orders.Item{{VariantID: 1, SKU: "SKU-1", Quantity: 1, UnitPrice: 19000, LineTotal: 19000}},
		CreatedAt: now,
		UpdatedAt: now,
	}

	av, err := attributevalue.MarshalMap(orderToItem(order))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	decoded, err := orderFromItem(av)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	if decoded.Shipping.DepartmentName != "Lima" ||
		decoded.Shipping.ProvinceName != "Lima" ||
		decoded.Shipping.DistrictName != "Miraflores" {
		t.Fatalf("shipping names lost: %+v", decoded.Shipping)
	}
}
