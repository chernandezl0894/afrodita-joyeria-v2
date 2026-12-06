package dynamo

import (
	"context"
	"sort"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/admin"
)

const entityOrder = "ORDER"

// AdminRepository provides read-only admin queries.
type AdminRepository struct {
	db           *dynamodb.Client
	catalogTable string
	ordersTable  string
	syncTable    string
}

func NewAdminRepository(db *dynamodb.Client, catalogTable, ordersTable, syncTable string) *AdminRepository {
	return &AdminRepository{
		db:           db,
		catalogTable: catalogTable,
		ordersTable:  ordersTable,
		syncTable:    syncTable,
	}
}

func (r *AdminRepository) Dashboard(ctx context.Context) (admin.Dashboard, error) {
	products, err := r.count(ctx, r.catalogTable, "entity = :e AND sk = :sk", map[string]types.AttributeValue{
		":e":  stringAttr(entityProduct),
		":sk": stringAttr(metaSK),
	})
	if err != nil {
		return admin.Dashboard{}, err
	}

	variants, err := r.count(ctx, r.catalogTable, "entity = :e AND begins_with(sk, :sk)", map[string]types.AttributeValue{
		":e":  stringAttr(entityVariant),
		":sk": stringAttr("VARIANT#"),
	})
	if err != nil {
		return admin.Dashboard{}, err
	}

	orders, err := r.count(ctx, r.ordersTable, "entity = :e", map[string]types.AttributeValue{
		":e": stringAttr(entityOrder),
	})
	if err != nil {
		return admin.Dashboard{}, err
	}

	report, err := r.SyncReport(ctx)
	if err != nil {
		return admin.Dashboard{}, err
	}

	recentRuns := report.Runs
	if len(recentRuns) > 10 {
		recentRuns = recentRuns[:10]
	}

	return admin.Dashboard{
		Products:   products,
		Variants:   variants,
		Orders:     orders,
		Sync:       report.States,
		RecentRuns: recentRuns,
	}, nil
}

func (r *AdminRepository) ListInventory(ctx context.Context, limit int32, cursor string) ([]admin.InventoryRow, string, error) {
	items, lastKey, err := r.scanPage(
		ctx,
		r.catalogTable,
		"entity = :e AND begins_with(sk, :sk)",
		nil,
		map[string]types.AttributeValue{
			":e":  stringAttr(entityVariant),
			":sk": stringAttr("VARIANT#"),
		},
		limit,
		decodeCursor(cursor),
	)
	if err != nil {
		return nil, "", err
	}

	variants := make([]variantItem, 0, len(items))
	productIDs := make([]int64, 0, len(items))
	for _, item := range items {
		var entry variantItem
		if err := attributevalue.UnmarshalMap(item, &entry); err != nil {
			continue
		}
		variants = append(variants, entry)
		productIDs = append(productIDs, entry.ProductID)
	}

	products, err := r.productMetaMap(ctx, productIDs)
	if err != nil {
		return nil, "", err
	}

	rows := make([]admin.InventoryRow, 0, len(variants))
	for _, variant := range variants {
		meta := products[variant.ProductID]
		rows = append(rows, admin.InventoryRow{
			ProductID:      variant.ProductID,
			ProductName:    meta.Name,
			ProductSlug:    meta.Slug,
			VariantID:      variant.ID,
			SKU:            variant.SKU,
			Price:          variant.Price,
			StockOnHand:    variant.StockOnHand,
			StockAvailable: variant.StockAvailable,
		})
	}

	return rows, encodeCursor(lastKey), nil
}

func (r *AdminRepository) ListOrders(ctx context.Context, limit int32, cursor, status string) ([]admin.OrderRow, string, error) {
	filter := "entity = :e"
	names := map[string]string(nil)
	values := map[string]types.AttributeValue{":e": stringAttr(entityOrder)}
	if status != "" {
		filter += " AND #status = :status"
		names = map[string]string{"#status": "status"}
		values[":status"] = stringAttr(status)
	}

	items, lastKey, err := r.scanPage(
		ctx,
		r.ordersTable,
		filter,
		names,
		values,
		limit,
		decodeCursor(cursor),
	)
	if err != nil {
		return nil, "", err
	}

	rows := make([]admin.OrderRow, 0, len(items))
	for _, item := range items {
		var entry orderRecord
		if err := attributevalue.UnmarshalMap(item, &entry); err != nil {
			continue
		}
		customer := entry.Customer.Name
		if customer == "" {
			customer = entry.Customer.Email
		}
		rows = append(rows, admin.OrderRow{
			ID:            entry.ID,
			Status:        entry.Status,
			PaymentStatus: entry.PaymentStatus,
			Customer:      customer,
			GrandTotal:    entry.GrandTotal,
			PlacedAt:      parseUTC(entry.PlacedAt),
		})
	}

	return rows, encodeCursor(lastKey), nil
}

func (r *AdminRepository) SyncReport(ctx context.Context) (admin.SyncReport, error) {
	stateItems, err := r.scanAll(
		ctx,
		r.syncTable,
		"sk = :s",
		map[string]types.AttributeValue{":s": stringAttr("STATE")},
	)
	if err != nil {
		return admin.SyncReport{}, err
	}

	runItems, err := r.scanAll(
		ctx,
		r.syncTable,
		"begins_with(pk, :p)",
		map[string]types.AttributeValue{":p": stringAttr("SYNCRUN#")},
	)
	if err != nil {
		return admin.SyncReport{}, err
	}

	states := make([]admin.SyncState, 0, len(stateItems))
	for _, item := range stateItems {
		var entry syncStateItem
		if err := attributevalue.UnmarshalMap(item, &entry); err != nil {
			continue
		}
		states = append(states, admin.SyncState{
			Resource:      entry.Resource,
			Status:        entry.Status,
			LastRunAt:     entry.LastRunAt,
			LastSuccessAt: entry.LastSuccessAt,
			LastError:     entry.LastError,
			Items:         entry.ItemsProcessed,
		})
	}
	sort.Slice(states, func(i, j int) bool { return states[i].Resource < states[j].Resource })

	runs := make([]admin.SyncRun, 0, len(runItems))
	for _, item := range runItems {
		var entry syncRunItem
		if err := attributevalue.UnmarshalMap(item, &entry); err != nil {
			continue
		}
		runs = append(runs, admin.SyncRun{
			Resource:   entry.Resource,
			Status:     entry.Status,
			StartedAt:  entry.StartedAt,
			FinishedAt: entry.FinishedAt,
			Items:      entry.Items,
			Error:      entry.Error,
		})
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].StartedAt > runs[j].StartedAt })

	return admin.SyncReport{States: states, Runs: runs}, nil
}

type orderCustomerRecord struct {
	Name  string `dynamodbav:"name"`
	Email string `dynamodbav:"email"`
}

type orderRecord struct {
	PK            string              `dynamodbav:"pk"`
	SK            string              `dynamodbav:"sk"`
	Entity        string              `dynamodbav:"entity"`
	ID            string              `dynamodbav:"id"`
	Status        string              `dynamodbav:"status"`
	PaymentStatus string              `dynamodbav:"paymentStatus"`
	GrandTotal    int64               `dynamodbav:"grandTotal"`
	Customer      orderCustomerRecord `dynamodbav:"customer"`
	PlacedAt      string              `dynamodbav:"placedAt"`
}

func (r *AdminRepository) count(
	ctx context.Context,
	table string,
	filter string,
	values map[string]types.AttributeValue,
) (int, error) {
	out, err := r.db.Scan(ctx, &dynamodb.ScanInput{
		TableName:                 aws.String(table),
		FilterExpression:          aws.String(filter),
		ExpressionAttributeValues: values,
		Select:                    types.SelectCount,
	})
	if err != nil {
		return 0, err
	}
	return int(out.Count), nil
}

func (r *AdminRepository) scanPage(
	ctx context.Context,
	table string,
	filter string,
	names map[string]string,
	values map[string]types.AttributeValue,
	limit int32,
	startKey map[string]types.AttributeValue,
) ([]map[string]types.AttributeValue, map[string]types.AttributeValue, error) {
	input := &dynamodb.ScanInput{
		TableName:                 aws.String(table),
		FilterExpression:          aws.String(filter),
		ExpressionAttributeValues: values,
	}
	if len(names) > 0 {
		input.ExpressionAttributeNames = names
	}
	if limit > 0 {
		input.Limit = aws.Int32(limit)
	}
	if startKey != nil {
		input.ExclusiveStartKey = startKey
	}

	out, err := r.db.Scan(ctx, input)
	if err != nil {
		return nil, nil, err
	}
	return out.Items, out.LastEvaluatedKey, nil
}

func (r *AdminRepository) scanAll(
	ctx context.Context,
	table string,
	filter string,
	values map[string]types.AttributeValue,
) ([]map[string]types.AttributeValue, error) {
	var items []map[string]types.AttributeValue
	var startKey map[string]types.AttributeValue

	for {
		page, lastKey, err := r.scanPage(ctx, table, filter, nil, values, 0, startKey)
		if err != nil {
			return nil, err
		}
		items = append(items, page...)
		if len(lastKey) == 0 {
			break
		}
		startKey = lastKey
	}

	return items, nil
}

func (r *AdminRepository) productMetaMap(ctx context.Context, ids []int64) (map[int64]productItem, error) {
	result := make(map[int64]productItem, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	seen := make(map[int64]struct{}, len(ids))
	unique := make([]int64, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}

	for start := 0; start < len(unique); start += 100 {
		end := start + 100
		if end > len(unique) {
			end = len(unique)
		}

		pending := make([]map[string]types.AttributeValue, 0, end-start)
		for _, id := range unique[start:end] {
			pending = append(pending, compositeKey(productPK(id), metaSK))
		}

		for len(pending) > 0 {
			out, err := r.db.BatchGetItem(ctx, &dynamodb.BatchGetItemInput{
				RequestItems: map[string]types.KeysAndAttributes{
					r.catalogTable: {
						Keys:           pending,
						ConsistentRead: aws.Bool(true),
					},
				},
			})
			if err != nil {
				return nil, err
			}

			for _, item := range out.Responses[r.catalogTable] {
				var entry productItem
				if err := attributevalue.UnmarshalMap(item, &entry); err != nil {
					continue
				}
				result[entry.ID] = entry
			}

			pending = out.UnprocessedKeys[r.catalogTable].Keys
		}
	}

	return result, nil
}

func stringAttr(value string) types.AttributeValue {
	return &types.AttributeValueMemberS{Value: value}
}
