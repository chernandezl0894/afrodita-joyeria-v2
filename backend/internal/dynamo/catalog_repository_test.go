package dynamo

import (
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
)

func attrS(value string) types.AttributeValue { return &types.AttributeValueMemberS{Value: value} }

func attrN(value string) types.AttributeValue { return &types.AttributeValueMemberN{Value: value} }

func TestBuildProductIncludesVariantsAndImages(t *testing.T) {
	// Images come before META in DynamoDB SK order; this guards against
	// overwriting previously collected images when the product item is read.
	items := []map[string]types.AttributeValue{
		{
			"pk": attrS("PRODUCT#1"), "sk": attrS("IMAGE#image-1"), "entity": attrS("IMAGE"),
			"id": attrS("image-1"), "productId": attrN("1"), "url": attrS("https://example.test/a.png"),
			"sizes":     &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{"original": attrS("https://example.test/a.png")}},
			"sortOrder": attrN("0"), "isPrimary": &types.AttributeValueMemberBOOL{Value: true},
			"updatedAt": attrS("2026-01-02T00:00:00Z"),
		},
		{
			"pk": attrS("PRODUCT#1"), "sk": attrS("META"), "entity": attrS("PRODUCT"),
			"id": attrN("1"), "name": attrS("Anillo"), "slug": attrS("anillo"),
			"description": attrS("desc"), "status": attrS("published"),
			"brandId": attrN("6"), "categoryId": attrN("10"), "subcategoryId": attrN("11"),
			"createdAt": attrS("2026-01-01T00:00:00Z"), "updatedAt": attrS("2026-01-02T00:00:00Z"),
		},
		{
			"pk": attrS("PRODUCT#1"), "sk": attrS("VARIANT#2"), "entity": attrS("VARIANT"),
			"id": attrN("2"), "productId": attrN("1"), "sku": attrS("SKU-1"),
			"price": attrN("19000"), "stockOnHand": attrN("3"), "stockAvailable": attrN("3"),
			"createdAt": attrS("2026-01-01T00:00:00Z"), "updatedAt": attrS("2026-01-02T00:00:00Z"),
		},
	}

	product, err := buildProduct(items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if product.ID != 1 || product.Slug != "anillo" {
		t.Fatalf("unexpected product: %+v", product)
	}
	if len(product.Variants) != 1 || product.Variants[0].SKU != "SKU-1" {
		t.Fatalf("unexpected variants: %+v", product.Variants)
	}
	if len(product.Images) != 1 || product.Images[0].URL != "https://example.test/a.png" {
		t.Fatalf("unexpected images: %+v", product.Images)
	}
}

func TestVariantUpdateDoesNotTouchStock(t *testing.T) {
	created := "2026-01-01T00:00:00Z"
	updated := "2026-01-02T00:00:00Z"
	salePrice := int64(9000)
	variant := mainstore.Variant{
		ID:         2,
		ProductID:  1,
		SKU:        "SKU-1",
		Price:      10000,
		SalePrice:  &salePrice,
		ImageSizes: map[string]string{"small": "https://example.test/small.webp"},
		CreatedAt:  created,
		UpdatedAt:  updated,
	}

	expression, _, values := variantUpdate(variant, utc(updated))

	if strings.Contains(strings.ToLower(expression), "stock") {
		t.Fatalf("variant update must not touch stock: %s", expression)
	}
	if _, ok := values[":stockAvailable"]; ok {
		t.Fatal("variant update must not set stockAvailable")
	}
	if !strings.Contains(expression, "#salePrice = :salePrice") {
		t.Fatalf("expected sale price in update: %s", expression)
	}
	if !strings.Contains(expression, "#imageSizes = :imageSizes") {
		t.Fatalf("expected image sizes in update: %s", expression)
	}
	if !strings.Contains(expression, "if_not_exists(createdAt, :createdAt)") {
		t.Fatalf("expected createdAt to be preserved: %s", expression)
	}
}
