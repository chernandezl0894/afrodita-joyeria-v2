package dynamo

import (
	"context"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/orders"
)

// OrdersRepository persists checkout orders in the orders table.
type OrdersRepository struct {
	db    *dynamodb.Client
	table string
}

func NewOrdersRepository(db *dynamodb.Client, table string) *OrdersRepository {
	return &OrdersRepository{db: db, table: table}
}

type orderCustomerItem struct {
	Name        string `dynamodbav:"name"`
	Email       string `dynamodbav:"email"`
	FirstName   string `dynamodbav:"firstName,omitempty"`
	LastName    string `dynamodbav:"lastName,omitempty"`
	Phone       string `dynamodbav:"phone,omitempty"`
	DocType     string `dynamodbav:"docType,omitempty"`
	DocNumber   string `dynamodbav:"docNumber,omitempty"`
	Observation string `dynamodbav:"observation,omitempty"`
}

type orderShippingItem struct {
	CountryID      int64  `dynamodbav:"countryId"`
	DepartmentID   int64  `dynamodbav:"departmentId"`
	ProvinceID     int64  `dynamodbav:"provinceId"`
	DistrictID     int64  `dynamodbav:"districtId"`
	DepartmentName string `dynamodbav:"departmentName,omitempty"`
	ProvinceName   string `dynamodbav:"provinceName,omitempty"`
	DistrictName   string `dynamodbav:"districtName,omitempty"`
	AddressLine    string `dynamodbav:"addressLine"`
	Reference      string `dynamodbav:"reference,omitempty"`
	Method         string `dynamodbav:"method,omitempty"`
	Cost           int64  `dynamodbav:"cost"`
}

type orderLineItem struct {
	VariantID int64  `dynamodbav:"variantId"`
	SKU       string `dynamodbav:"sku"`
	Name      string `dynamodbav:"name"`
	Image     string `dynamodbav:"image,omitempty"`
	Quantity  int    `dynamodbav:"quantity"`
	UnitPrice int64  `dynamodbav:"unitPrice"`
	LineTotal int64  `dynamodbav:"lineTotal"`
}

type orderItem struct {
	PK               string            `dynamodbav:"pk"`
	SK               string            `dynamodbav:"sk"`
	Entity           string            `dynamodbav:"entity"`
	ID               string            `dynamodbav:"id"`
	PublicToken      string            `dynamodbav:"publicToken"`
	Status           string            `dynamodbav:"status"`
	PaymentStatus    string            `dynamodbav:"paymentStatus"`
	Currency         string            `dynamodbav:"currency"`
	Subtotal         int64             `dynamodbav:"subtotal"`
	ShippingTotal    int64             `dynamodbav:"shippingTotal"`
	DiscountTotal    int64             `dynamodbav:"discountTotal"`
	GrandTotal       int64             `dynamodbav:"grandTotal"`
	Customer         orderCustomerItem `dynamodbav:"customer"`
	Shipping         orderShippingItem `dynamodbav:"shipping"`
	Items            []orderLineItem   `dynamodbav:"items,omitempty"`
	MainStoreOrderID string            `dynamodbav:"mainStoreOrderId,omitempty"`
	CulqiChargeID    string            `dynamodbav:"culqiChargeId,omitempty"`
	RefundID         string            `dynamodbav:"refundId,omitempty"`
	RefundedAt       string            `dynamodbav:"refundedAt,omitempty"`
	CreatedAt        string            `dynamodbav:"createdAt"`
	UpdatedAt        string            `dynamodbav:"updatedAt"`
	PlacedAt         string            `dynamodbav:"placedAt"`
	TTL              int64             `dynamodbav:"ttl,omitempty"`
}

func (r *OrdersRepository) Create(ctx context.Context, order orders.Order) error {
	item := orderToItem(order)
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return err
	}

	pointer := map[string]types.AttributeValue{
		"pk":      &types.AttributeValueMemberS{Value: "PUBLIC_TOKEN#" + order.PublicToken},
		"sk":      &types.AttributeValueMemberS{Value: metaSK},
		"entity":  &types.AttributeValueMemberS{Value: "ORDER_TOKEN"},
		"orderId": &types.AttributeValueMemberS{Value: order.ID},
	}

	_, err = r.db.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: []types.TransactWriteItem{
			{Put: &types.Put{
				TableName:           aws.String(r.table),
				Item:                av,
				ConditionExpression: aws.String("attribute_not_exists(pk)"),
			}},
			{Put: &types.Put{
				TableName:           aws.String(r.table),
				Item:                pointer,
				ConditionExpression: aws.String("attribute_not_exists(pk)"),
			}},
		},
	})
	return err
}

func (r *OrdersRepository) GetByID(ctx context.Context, id string) (orders.Order, error) {
	item, err := r.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:      aws.String(r.table),
		Key:            compositeKey("ORDER#"+id, metaSK),
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return orders.Order{}, err
	}
	if len(item.Item) == 0 {
		return orders.Order{}, orders.ErrNotFound
	}

	return orderFromItem(item.Item)
}

// ListStale returns pending or reserved orders older than the given cutoffs.
func (r *OrdersRepository) ListStale(ctx context.Context, pendingBefore, reservedBefore time.Time) ([]orders.Order, error) {
	stale := make([]orders.Order, 0)
	var startKey map[string]types.AttributeValue

	for {
		out, err := r.db.Scan(ctx, &dynamodb.ScanInput{
			TableName: aws.String(r.table),
			FilterExpression: aws.String(
				"#entity = :entity AND ((#status = :pending AND #createdAt < :pendingBefore) OR (#status = :reserved AND #createdAt < :reservedBefore))",
			),
			ExpressionAttributeNames: map[string]string{
				"#entity":    "entity",
				"#status":    "status",
				"#createdAt": "createdAt",
			},
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":entity":         &types.AttributeValueMemberS{Value: entityOrder},
				":pending":        &types.AttributeValueMemberS{Value: string(orders.StatusPendingPayment)},
				":reserved":       &types.AttributeValueMemberS{Value: string(orders.StatusReserved)},
				":pendingBefore":  &types.AttributeValueMemberS{Value: pendingBefore.UTC().Format(time.RFC3339)},
				":reservedBefore": &types.AttributeValueMemberS{Value: reservedBefore.UTC().Format(time.RFC3339)},
			},
			ExclusiveStartKey: startKey,
		})
		if err != nil {
			return nil, err
		}

		for _, item := range out.Items {
			order, err := orderFromItem(item)
			if err != nil {
				return nil, err
			}
			stale = append(stale, order)
		}

		if out.LastEvaluatedKey == nil {
			break
		}
		startKey = out.LastEvaluatedKey
	}

	return stale, nil
}

// ListSyncFailed returns paid orders that failed to sync before the cutoff.
func (r *OrdersRepository) ListSyncFailed(ctx context.Context, before time.Time) ([]orders.Order, error) {
	failed := make([]orders.Order, 0)
	var startKey map[string]types.AttributeValue

	for {
		out, err := r.db.Scan(ctx, &dynamodb.ScanInput{
			TableName:        aws.String(r.table),
			FilterExpression: aws.String("#entity = :entity AND #status = :status AND #updatedAt < :before"),
			ExpressionAttributeNames: map[string]string{
				"#entity":    "entity",
				"#status":    "status",
				"#updatedAt": "updatedAt",
			},
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":entity": &types.AttributeValueMemberS{Value: entityOrder},
				":status": &types.AttributeValueMemberS{Value: string(orders.StatusSyncFailed)},
				":before": &types.AttributeValueMemberS{Value: before.UTC().Format(time.RFC3339)},
			},
			ExclusiveStartKey: startKey,
		})
		if err != nil {
			return nil, err
		}

		for _, item := range out.Items {
			order, err := orderFromItem(item)
			if err != nil {
				return nil, err
			}
			failed = append(failed, order)
		}

		if out.LastEvaluatedKey == nil {
			break
		}
		startKey = out.LastEvaluatedKey
	}

	return failed, nil
}

func (r *OrdersRepository) GetByToken(ctx context.Context, token string) (orders.Order, error) {
	pointer, err := r.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:      aws.String(r.table),
		Key:            compositeKey("PUBLIC_TOKEN#"+token, metaSK),
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return orders.Order{}, err
	}
	if len(pointer.Item) == 0 {
		return orders.Order{}, orders.ErrNotFound
	}

	orderID := stringValue(pointer.Item["orderId"])
	item, err := r.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:      aws.String(r.table),
		Key:            compositeKey("ORDER#"+orderID, metaSK),
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return orders.Order{}, err
	}
	if len(item.Item) == 0 {
		return orders.Order{}, orders.ErrNotFound
	}

	return orderFromItem(item.Item)
}

func formatTimePtr(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}

func parseTimePtr(value string) *time.Time {
	if value == "" {
		return nil
	}
	parsed := parseUTC(value)
	return &parsed
}

func (r *OrdersRepository) Update(ctx context.Context, order orders.Order) error {
	item := orderToItem(order)
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return err
	}
	_, err = r.db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.table),
		Item:      av,
	})
	return err
}

func orderToItem(order orders.Order) orderItem {
	items := make([]orderLineItem, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, orderLineItem{
			VariantID: item.VariantID,
			SKU:       item.SKU,
			Name:      item.Name,
			Image:     item.Image,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
			LineTotal: item.LineTotal,
		})
	}

	var ttl int64
	switch order.Status {
	case orders.StatusPendingPayment:
		// Abandoned carts are transient; DynamoDB TTL and the cleanup Lambda both expire them.
		ttl = order.CreatedAt.Add(7 * 24 * time.Hour).Unix()
	case orders.StatusPaymentFailed:
		// Keep failed payments for 30 days for support/reconciliation, then let TTL remove them.
		base := order.UpdatedAt
		if base.IsZero() {
			base = order.CreatedAt
		}
		ttl = base.Add(30 * 24 * time.Hour).Unix()
	}

	return orderItem{
		PK:            "ORDER#" + order.ID,
		SK:            metaSK,
		Entity:        entityOrder,
		ID:            order.ID,
		PublicToken:   order.PublicToken,
		Status:        string(order.Status),
		PaymentStatus: order.PaymentStatus,
		Currency:      order.Currency,
		Subtotal:      order.Subtotal,
		ShippingTotal: order.ShippingTotal,
		DiscountTotal: order.DiscountTotal,
		GrandTotal:    order.GrandTotal,
		Customer: orderCustomerItem{
			Name:        strings.TrimSpace(order.Customer.FirstName + " " + order.Customer.LastName),
			Email:       order.Customer.Email,
			FirstName:   order.Customer.FirstName,
			LastName:    order.Customer.LastName,
			Phone:       order.Customer.Phone,
			DocType:     order.Customer.DocType,
			DocNumber:   order.Customer.DocNumber,
			Observation: order.Customer.Observation,
		},
		Shipping: orderShippingItem{
			CountryID:      order.Shipping.CountryID,
			DepartmentID:   order.Shipping.DepartmentID,
			ProvinceID:     order.Shipping.ProvinceID,
			DistrictID:     order.Shipping.DistrictID,
			DepartmentName: order.Shipping.DepartmentName,
			ProvinceName:   order.Shipping.ProvinceName,
			DistrictName:   order.Shipping.DistrictName,
			AddressLine:    order.Shipping.AddressLine,
			Reference:      order.Shipping.Reference,
			Method:         order.Shipping.Method,
			Cost:           order.Shipping.Cost,
		},
		Items:            items,
		MainStoreOrderID: order.MainStoreOrderID,
		CulqiChargeID:    order.CulqiChargeID,
		RefundID:         order.RefundID,
		RefundedAt:       formatTimePtr(order.RefundedAt),
		CreatedAt:        order.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:        order.UpdatedAt.UTC().Format(time.RFC3339),
		PlacedAt:         order.CreatedAt.UTC().Format(time.RFC3339),
		TTL:              ttl,
	}
}

func orderFromItem(item map[string]types.AttributeValue) (orders.Order, error) {
	var entry orderItem
	if err := attributevalue.UnmarshalMap(item, &entry); err != nil {
		return orders.Order{}, err
	}

	items := make([]orders.Item, 0, len(entry.Items))
	for _, item := range entry.Items {
		items = append(items, orders.Item{
			VariantID: item.VariantID,
			SKU:       item.SKU,
			Name:      item.Name,
			Image:     item.Image,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
			LineTotal: item.LineTotal,
		})
	}

	return orders.Order{
		ID:            entry.ID,
		PublicToken:   entry.PublicToken,
		Status:        orders.Status(entry.Status),
		PaymentStatus: entry.PaymentStatus,
		Currency:      entry.Currency,
		Subtotal:      entry.Subtotal,
		ShippingTotal: entry.ShippingTotal,
		DiscountTotal: entry.DiscountTotal,
		GrandTotal:    entry.GrandTotal,
		Customer: orders.Customer{
			Email:       entry.Customer.Email,
			FirstName:   entry.Customer.FirstName,
			LastName:    entry.Customer.LastName,
			Phone:       entry.Customer.Phone,
			DocType:     entry.Customer.DocType,
			DocNumber:   entry.Customer.DocNumber,
			Observation: entry.Customer.Observation,
		},
		Shipping: orders.Shipping{
			CountryID:      entry.Shipping.CountryID,
			DepartmentID:   entry.Shipping.DepartmentID,
			ProvinceID:     entry.Shipping.ProvinceID,
			DistrictID:     entry.Shipping.DistrictID,
			DepartmentName: entry.Shipping.DepartmentName,
			ProvinceName:   entry.Shipping.ProvinceName,
			DistrictName:   entry.Shipping.DistrictName,
			AddressLine:    entry.Shipping.AddressLine,
			Reference:      entry.Shipping.Reference,
			Method:         entry.Shipping.Method,
			Cost:           entry.Shipping.Cost,
		},
		Items:            items,
		MainStoreOrderID: entry.MainStoreOrderID,
		CulqiChargeID:    entry.CulqiChargeID,
		RefundID:         entry.RefundID,
		RefundedAt:       parseTimePtr(entry.RefundedAt),
		CreatedAt:        parseUTC(entry.CreatedAt),
		UpdatedAt:        parseUTC(entry.UpdatedAt),
	}, nil
}
