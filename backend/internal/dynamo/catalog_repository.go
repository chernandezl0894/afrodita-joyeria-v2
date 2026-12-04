package dynamo

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/catalog"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
)

var errConditionFailed = errors.New("dynamo: condition failed")

type keyPair struct {
	PK string
	SK string
}

// CatalogRepository implements the catalog read model and the sync writer.
type CatalogRepository struct {
	db    *dynamodb.Client
	table string
}

func NewCatalogRepository(db *dynamodb.Client, table string) *CatalogRepository {
	return &CatalogRepository{db: db, table: table}
}

// --- Read side ---

func (r *CatalogRepository) GetProduct(ctx context.Context, id int64) (catalog.Product, error) {
	items, err := r.queryAll(ctx, productPK(id))
	if err != nil {
		return catalog.Product{}, err
	}
	return buildProduct(items)
}

func (r *CatalogRepository) GetProductBySlug(ctx context.Context, slug string) (catalog.Product, error) {
	item, err := r.getItem(ctx, slugPK(slug), metaSK)
	if err != nil {
		return catalog.Product{}, err
	}
	if item == nil {
		return catalog.Product{}, catalog.ErrNotFound
	}
	productID := numberValue(item["productId"])
	if productID == 0 {
		return catalog.Product{}, catalog.ErrNotFound
	}
	return r.GetProduct(ctx, productID)
}

func (r *CatalogRepository) GetVariant(ctx context.Context, id int64) (catalog.Variant, catalog.Product, error) {
	pointer, err := r.getItem(ctx, variantPK(id), metaSK)
	if err != nil {
		return catalog.Variant{}, catalog.Product{}, err
	}
	if pointer == nil {
		return catalog.Variant{}, catalog.Product{}, catalog.ErrNotFound
	}

	productID := numberValue(pointer["productId"])
	if productID == 0 {
		return catalog.Variant{}, catalog.Product{}, catalog.ErrNotFound
	}

	product, err := r.GetProduct(ctx, productID)
	if err != nil {
		return catalog.Variant{}, catalog.Product{}, err
	}

	for _, variant := range product.Variants {
		if variant.ID == id {
			return variant, product, nil
		}
	}

	return catalog.Variant{}, catalog.Product{}, catalog.ErrNotFound
}

func (r *CatalogRepository) ListProducts(
	ctx context.Context,
	listing catalog.Listing,
	limit int32,
	cursor string,
) ([]catalog.Product, string, error) {
	partition := listingPartition(listing)
	if partition == "" {
		return nil, "", nil
	}

	items, lastKey, err := r.queryPage(ctx, partition, limit, decodeCursor(cursor), false)
	if err != nil {
		return nil, "", err
	}

	products := make([]catalog.Product, 0, len(items))
	for _, item := range items {
		productID := numberValue(item["productId"])
		if productID == 0 {
			continue
		}
		product, err := r.GetProduct(ctx, productID)
		if errors.Is(err, catalog.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, "", err
		}
		products = append(products, product)
	}

	return products, encodeCursor(lastKey), nil
}

func (r *CatalogRepository) ListProductSitemap(ctx context.Context) ([]catalog.SitemapProduct, error) {
	items, err := r.queryAll(ctx, "PRODUCTS#published")
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(items))
	for _, item := range items {
		id := numberValue(item["productId"])
		if id > 0 {
			ids = append(ids, id)
		}
	}

	products := make([]catalog.SitemapProduct, 0, len(ids))
	for start := 0; start < len(ids); start += 100 {
		end := start + 100
		if end > len(ids) {
			end = len(ids)
		}

		pending := make([]map[string]types.AttributeValue, 0, end-start)
		for _, id := range ids[start:end] {
			pending = append(pending, compositeKey(productPK(id), metaSK))
		}

		for len(pending) > 0 {
			out, err := r.db.BatchGetItem(ctx, &dynamodb.BatchGetItemInput{
				RequestItems: map[string]types.KeysAndAttributes{
					r.table: {
						Keys:           pending,
						ConsistentRead: aws.Bool(true),
					},
				},
			})
			if err != nil {
				return nil, err
			}

			for _, item := range out.Responses[r.table] {
				var entry productItem
				if err := attributevalue.UnmarshalMap(item, &entry); err != nil {
					continue
				}
				if entry.Slug == "" {
					continue
				}
				products = append(products, catalog.SitemapProduct{
					Slug:      entry.Slug,
					UpdatedAt: parseUTC(entry.UpdatedAt),
				})
			}

			pending = out.UnprocessedKeys[r.table].Keys
		}
	}

	sort.Slice(products, func(i, j int) bool { return products[i].Slug < products[j].Slug })
	return products, nil
}

func (r *CatalogRepository) ListBrands(ctx context.Context) ([]catalog.Brand, error) {
	items, err := r.queryAll(ctx, "BRANDS")
	if err != nil {
		return nil, err
	}

	brands := make([]catalog.Brand, 0, len(items))
	for _, item := range items {
		var entry brandItem
		if err := attributevalue.UnmarshalMap(item, &entry); err != nil {
			continue
		}
		if !entry.IsActive {
			continue
		}
		brands = append(brands, catalog.Brand{
			ID:         entry.ID,
			Name:       entry.Name,
			Slug:       entry.Slug,
			Image:      entry.Image,
			ImageSizes: entry.ImageSizes,
			IsActive:   entry.IsActive,
			UpdatedAt:  parseUTC(entry.UpdatedAt),
		})
	}
	sort.Slice(brands, func(i, j int) bool { return brands[i].Name < brands[j].Name })
	return brands, nil
}

func (r *CatalogRepository) ListCategories(ctx context.Context) ([]catalog.Category, error) {
	items, err := r.queryAll(ctx, "CATEGORIES")
	if err != nil {
		return nil, err
	}

	categories := make([]catalog.Category, 0, len(items))
	for _, item := range items {
		var entry categoryItem
		if err := attributevalue.UnmarshalMap(item, &entry); err != nil {
			continue
		}
		if !entry.IsActive {
			continue
		}
		categories = append(categories, catalog.Category{
			ID:         entry.ID,
			Name:       entry.Name,
			Slug:       entry.Slug,
			Image:      entry.Image,
			ImageSizes: entry.ImageSizes,
			IsActive:   entry.IsActive,
			UpdatedAt:  parseUTC(entry.UpdatedAt),
		})
	}
	sort.Slice(categories, func(i, j int) bool { return categories[i].Name < categories[j].Name })
	return categories, nil
}

func (r *CatalogRepository) ListSubcategories(ctx context.Context, categoryID int64) ([]catalog.Subcategory, error) {
	partition := "SUBCATEGORIES"
	if categoryID > 0 {
		partition = "SUBCATEGORIES#" + strconv.FormatInt(categoryID, 10)
	}

	items, err := r.queryAll(ctx, partition)
	if err != nil {
		return nil, err
	}

	subcategories := make([]catalog.Subcategory, 0, len(items))
	for _, item := range items {
		var entry subcategoryItem
		if err := attributevalue.UnmarshalMap(item, &entry); err != nil {
			continue
		}
		if !entry.IsActive {
			continue
		}
		subcategories = append(subcategories, catalog.Subcategory{
			ID:         entry.ID,
			CategoryID: entry.CategoryID,
			Name:       entry.Name,
			Slug:       entry.Slug,
			Image:      entry.Image,
			ImageSizes: entry.ImageSizes,
			IsActive:   entry.IsActive,
			UpdatedAt:  parseUTC(entry.UpdatedAt),
		})
	}
	sort.Slice(subcategories, func(i, j int) bool { return subcategories[i].Name < subcategories[j].Name })
	return subcategories, nil
}

// --- Write side (sync) ---

func (r *CatalogRepository) UpsertBrand(ctx context.Context, brand mainstore.Brand) error {
	now := utc(brand.UpdatedAt)
	entity := brandItem{
		PK:         brandPK(brand.ID),
		SK:         metaSK,
		Entity:     entityBrand,
		ID:         brand.ID,
		Name:       brand.Name,
		Slug:       brand.Slug,
		Image:      brand.Image,
		ImageSizes: brand.ImageSizes,
		IsActive:   brand.IsActive,
		UpdatedAt:  now,
	}

	if brand.DeletedAt != nil || !brand.IsActive {
		return r.deleteEntity(ctx, entity.PK, "BRANDS", "BRAND#"+strconv.FormatInt(brand.ID, 10))
	}

	if err := r.putEntity(ctx, entity, now); err != nil {
		if errors.Is(err, errConditionFailed) {
			return nil
		}
		return err
	}

	listing := entity
	listing.PK = "BRANDS"
	listing.SK = "BRAND#" + strconv.FormatInt(brand.ID, 10)
	return r.putItem(ctx, listing)
}

func (r *CatalogRepository) UpsertCategory(ctx context.Context, category mainstore.Category) error {
	now := utc(category.UpdatedAt)
	entity := categoryItem{
		PK:         "CATEGORY#" + strconv.FormatInt(category.ID, 10),
		SK:         metaSK,
		Entity:     entityCategory,
		ID:         category.ID,
		Name:       category.Name,
		Slug:       category.Slug,
		Image:      category.Image,
		ImageSizes: category.ImageSizes,
		IsActive:   category.IsActive,
		UpdatedAt:  now,
	}

	if category.DeletedAt != nil || !category.IsActive {
		return r.deleteEntity(ctx, entity.PK, "CATEGORIES", "CATEGORY#"+strconv.FormatInt(category.ID, 10))
	}

	if err := r.putEntity(ctx, entity, now); err != nil {
		if errors.Is(err, errConditionFailed) {
			return nil
		}
		return err
	}

	listing := entity
	listing.PK = "CATEGORIES"
	listing.SK = "CATEGORY#" + strconv.FormatInt(category.ID, 10)
	return r.putItem(ctx, listing)
}

func (r *CatalogRepository) UpsertSubcategory(ctx context.Context, sub mainstore.Subcategory) error {
	now := utc(sub.UpdatedAt)
	entity := subcategoryItem{
		PK:         "SUBCATEGORY#" + strconv.FormatInt(sub.ID, 10),
		SK:         metaSK,
		Entity:     entitySubcategory,
		ID:         sub.ID,
		CategoryID: sub.CategoryID,
		Name:       sub.Name,
		Slug:       sub.Slug,
		Image:      sub.Image,
		ImageSizes: sub.ImageSizes,
		IsActive:   sub.IsActive,
		UpdatedAt:  now,
	}

	allListing := keyPair{PK: "SUBCATEGORIES", SK: "SUBCATEGORY#" + strconv.FormatInt(sub.ID, 10)}
	categoryListing := keyPair{
		PK: "SUBCATEGORIES#" + strconv.FormatInt(sub.CategoryID, 10),
		SK: "SUBCATEGORY#" + strconv.FormatInt(sub.ID, 10),
	}

	if sub.DeletedAt != nil || !sub.IsActive {
		return r.batchWrite(ctx, nil, []keyPair{
			{PK: entity.PK, SK: metaSK},
			allListing,
			categoryListing,
		})
	}

	if err := r.putEntity(ctx, entity, now); err != nil {
		if errors.Is(err, errConditionFailed) {
			return nil
		}
		return err
	}

	listing := entity
	listing.PK = allListing.PK
	listing.SK = allListing.SK
	if err := r.putItem(ctx, listing); err != nil {
		return err
	}

	listing.PK = categoryListing.PK
	listing.SK = categoryListing.SK
	return r.putItem(ctx, listing)
}

func (r *CatalogRepository) UpsertProduct(ctx context.Context, product mainstore.Product, categoryID int64) error {
	if product.DeletedAt != nil {
		return r.deleteProduct(ctx, product.ID)
	}

	now := utc(product.UpdatedAt)
	createdAt := utc(product.CreatedAt)
	if createdAt == "" {
		createdAt = now
	}

	oldItem, err := r.getItem(ctx, productPK(product.ID), metaSK)
	if err != nil {
		return err
	}

	tags := make([]tagItem, 0, len(product.Tags))
	for _, tag := range product.Tags {
		tags = append(tags, tagItem{ID: tag.ID, Name: tag.Name, Slug: tag.Slug})
	}

	entity := productItem{
		PK:               productPK(product.ID),
		SK:               metaSK,
		Entity:           entityProduct,
		ID:               product.ID,
		Name:             product.Name,
		Slug:             product.Slug,
		Description:      product.Description,
		ShortDescription: product.ShortDescription,
		Material:         product.Material,
		CareInstructions: product.CareInstructions,
		SizeAndFit:       product.SizeAndFit,
		DeliveryInfo:     product.DeliveryInfo,
		Status:           product.Status,
		BrandID:          product.BrandID,
		CategoryID:       categoryID,
		SubcategoryID:    product.SubcategoryID,
		Image:            product.Image,
		ImageSizes:       product.ImageSizes,
		YoutubeVideoID:   derefString(product.YoutubeVideoID),
		Tags:             tags,
		CreatedAt:        createdAt,
		UpdatedAt:        now,
	}

	if err := r.putEntity(ctx, entity, now); err != nil {
		if errors.Is(err, errConditionFailed) {
			return nil
		}
		return err
	}

	if oldItem != nil {
		var old productItem
		if err := attributevalue.UnmarshalMap(oldItem, &old); err == nil {
			r.deleteChangedPointers(ctx, old, entity)
		}
	}

	return r.putProductPointers(ctx, entity)
}

func (r *CatalogRepository) UpsertVariant(ctx context.Context, variant mainstore.Variant) error {
	if variant.DeletedAt != nil {
		return r.batchWrite(ctx, nil, []keyPair{
			{PK: productPK(variant.ProductID), SK: variantSK(variant.ID)},
			{PK: variantPK(variant.ID), SK: metaSK},
		})
	}

	now := utc(variant.UpdatedAt)
	expression, names, values := variantUpdate(variant, now)

	_, err := r.db.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 aws.String(r.table),
		Key:                       compositeKey(productPK(variant.ProductID), variantSK(variant.ID)),
		UpdateExpression:          aws.String(expression),
		ConditionExpression:       aws.String("attribute_not_exists(updatedAt) OR updatedAt <= :updatedAt"),
		ExpressionAttributeNames:  names,
		ExpressionAttributeValues: values,
	})
	if err != nil {
		var conditional *types.ConditionalCheckFailedException
		if errors.As(err, &conditional) {
			return nil
		}
		return err
	}

	return r.putItem(ctx, variantPointerItem{
		PK:        variantPK(variant.ID),
		SK:        metaSK,
		Entity:    entityVariant,
		ProductID: variant.ProductID,
		VariantID: variant.ID,
	})
}

// variantUpdate builds the DynamoDB update for a variant. It deliberately does
// not touch stockOnHand or stockAvailable: those fields belong to the inventory
// sync, and a catalog re-sync must never reset them to zero.
func variantUpdate(variant mainstore.Variant, updatedAt string) (string, map[string]string, map[string]types.AttributeValue) {
	set := []string{
		"#entity = :entity",
		"#id = :id",
		"#productId = :productId",
		"#sku = :sku",
		"#price = :price",
		"createdAt = if_not_exists(createdAt, :createdAt)",
		"updatedAt = :updatedAt",
	}
	remove := make([]string, 0, 6)

	names := map[string]string{
		"#entity":    "entity",
		"#id":        "id",
		"#productId": "productId",
		"#sku":       "sku",
		"#price":     "price",
	}
	values := map[string]types.AttributeValue{
		":entity":    &types.AttributeValueMemberS{Value: entityVariant},
		":id":        &types.AttributeValueMemberN{Value: strconv.FormatInt(variant.ID, 10)},
		":productId": &types.AttributeValueMemberN{Value: strconv.FormatInt(variant.ProductID, 10)},
		":sku":       &types.AttributeValueMemberS{Value: variant.SKU},
		":price":     &types.AttributeValueMemberN{Value: strconv.FormatInt(variant.Price, 10)},
		":createdAt": &types.AttributeValueMemberS{Value: utc(variant.CreatedAt)},
		":updatedAt": &types.AttributeValueMemberS{Value: updatedAt},
	}

	addOptionalString := func(placeholder, attribute, value string) {
		names[placeholder] = attribute
		valuePlaceholder := ":" + strings.TrimPrefix(placeholder, "#")
		if value == "" {
			remove = append(remove, placeholder)
			return
		}
		set = append(set, placeholder+" = "+valuePlaceholder)
		values[valuePlaceholder] = &types.AttributeValueMemberS{Value: value}
	}

	addOptionalString("#color", "color", derefString(variant.Color))
	addOptionalString("#hex", "hex", derefString(variant.Hex))
	addOptionalString("#size", "size", derefString(variant.Size))
	addOptionalString("#image", "image", variant.Image)

	names["#salePrice"] = "salePrice"
	if variant.SalePrice == nil {
		remove = append(remove, "#salePrice")
	} else {
		set = append(set, "#salePrice = :salePrice")
		values[":salePrice"] = &types.AttributeValueMemberN{Value: strconv.FormatInt(*variant.SalePrice, 10)}
	}

	names["#imageSizes"] = "imageSizes"
	if len(variant.ImageSizes) == 0 {
		remove = append(remove, "#imageSizes")
	} else {
		set = append(set, "#imageSizes = :imageSizes")
		if encoded, err := attributevalue.Marshal(variant.ImageSizes); err == nil {
			values[":imageSizes"] = encoded
		}
	}

	expression := "SET " + strings.Join(set, ", ")
	if len(remove) > 0 {
		expression += " REMOVE " + strings.Join(remove, ", ")
	}

	return expression, names, values
}

func (r *CatalogRepository) UpsertImage(ctx context.Context, image mainstore.VariantImage) error {
	pk := productPK(image.ProductID)
	sk := imageSK(image.ID)

	if image.DeletedAt != nil {
		return r.batchWrite(ctx, nil, []keyPair{{PK: pk, SK: sk}})
	}

	now := utc(image.UpdatedAt)
	entity := imageItem{
		PK:        pk,
		SK:        sk,
		Entity:    entityImage,
		ID:        image.ID,
		ProductID: image.ProductID,
		VariantID: image.VariantID,
		URL:       image.URL,
		Sizes:     image.Sizes,
		SortOrder: image.SortOrder,
		IsPrimary: image.IsPrimary,
		Alt:       derefString(image.Alt),
		UpdatedAt: now,
	}

	if err := r.putEntity(ctx, entity, now); err != nil {
		if errors.Is(err, errConditionFailed) {
			return nil
		}
		return err
	}
	return nil
}

func (r *CatalogRepository) ApplyInventory(ctx context.Context, inventory mainstore.Inventory) error {
	pointer, err := r.getItem(ctx, variantPK(inventory.VariantID), metaSK)
	if err != nil {
		return err
	}
	if pointer == nil {
		return nil
	}

	productID := numberValue(pointer["productId"])
	if productID == 0 {
		return nil
	}

	_, err = r.db.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(r.table),
		Key:       compositeKey(productPK(productID), variantSK(inventory.VariantID)),
		UpdateExpression: aws.String(
			"SET stockOnHand = :h, stockAvailable = :a, stockUpdatedAt = :t",
		),
		ConditionExpression: aws.String("attribute_exists(pk)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":h": &types.AttributeValueMemberN{Value: strconv.Itoa(inventory.StockOnHand)},
			":a": &types.AttributeValueMemberN{Value: strconv.Itoa(inventory.StockAvailable)},
			":t": &types.AttributeValueMemberS{Value: utc(inventory.UpdatedAt)},
		},
	})
	if err != nil {
		var conditional *types.ConditionalCheckFailedException
		if errors.As(err, &conditional) {
			return nil
		}
		return err
	}
	return nil
}

func (r *CatalogRepository) deleteProduct(ctx context.Context, id int64) error {
	items, err := r.queryAll(ctx, productPK(id))
	if err != nil {
		return err
	}

	deletes := make([]keyPair, 0, len(items)+6)
	var old productItem
	for _, item := range items {
		pk := stringValue(item["pk"])
		sk := stringValue(item["sk"])
		if pk != "" && sk != "" {
			deletes = append(deletes, keyPair{PK: pk, SK: sk})
		}
		if stringValue(item["entity"]) == entityProduct {
			_ = attributevalue.UnmarshalMap(item, &old)
		}
	}

	deletes = append(deletes, r.pointersFor(old)...)
	return r.batchWrite(ctx, nil, deletes)
}

func (r *CatalogRepository) deleteChangedPointers(ctx context.Context, old productItem, current productItem) {
	deletes := make([]keyPair, 0, 6)

	if old.Status != current.Status {
		deletes = append(deletes, productPointer("PRODUCTS#"+old.Status, old.CreatedAt, old.ID))
	}
	if old.CategoryID != current.CategoryID {
		deletes = append(deletes, productPointer("CATEGORY#"+strconv.FormatInt(old.CategoryID, 10), old.CreatedAt, old.ID))
	}
	if old.SubcategoryID != current.SubcategoryID {
		deletes = append(deletes, productPointer("SUBCATEGORY#"+strconv.FormatInt(old.SubcategoryID, 10), old.CreatedAt, old.ID))
	}
	if old.BrandID != current.BrandID {
		deletes = append(deletes, productPointer("BRAND#"+strconv.FormatInt(old.BrandID, 10), old.CreatedAt, old.ID))
	}
	if old.Slug != current.Slug {
		deletes = append(deletes, keyPair{PK: slugPK(old.Slug), SK: metaSK})
	}

	if len(deletes) > 0 {
		_ = r.batchWrite(ctx, nil, deletes)
	}
}

func (r *CatalogRepository) putProductPointers(ctx context.Context, product productItem) error {
	if product.Status == "" {
		return nil
	}

	pointers := []keyPair{
		productPointer("PRODUCTS#"+product.Status, product.CreatedAt, product.ID),
		productPointer("SUBCATEGORY#"+strconv.FormatInt(product.SubcategoryID, 10), product.CreatedAt, product.ID),
		productPointer("BRAND#"+strconv.FormatInt(product.BrandID, 10), product.CreatedAt, product.ID),
	}
	if product.CategoryID > 0 {
		pointers = append(pointers, productPointer("CATEGORY#"+strconv.FormatInt(product.CategoryID, 10), product.CreatedAt, product.ID))
	}

	writes := make([]any, 0, len(pointers)+1)
	for _, pointer := range pointers {
		if pointer.PK == "SUBCATEGORY#0" || pointer.PK == "BRAND#0" {
			continue
		}
		writes = append(writes, pointerItem{
			PK:        pointer.PK,
			SK:        pointer.SK,
			Entity:    entityProduct,
			ProductID: product.ID,
		})
	}
	writes = append(writes, slugItem{
		PK:        slugPK(product.Slug),
		SK:        metaSK,
		Entity:    "SLUG",
		Slug:      product.Slug,
		ProductID: product.ID,
	})

	return r.batchWrite(ctx, writes, nil)
}

func (r *CatalogRepository) pointersFor(product productItem) []keyPair {
	if product.ID == 0 {
		return nil
	}
	pointers := []keyPair{
		productPointer("PRODUCTS#"+product.Status, product.CreatedAt, product.ID),
		productPointer("SUBCATEGORY#"+strconv.FormatInt(product.SubcategoryID, 10), product.CreatedAt, product.ID),
		productPointer("BRAND#"+strconv.FormatInt(product.BrandID, 10), product.CreatedAt, product.ID),
		{PK: slugPK(product.Slug), SK: metaSK},
	}
	if product.CategoryID > 0 {
		pointers = append(pointers, productPointer("CATEGORY#"+strconv.FormatInt(product.CategoryID, 10), product.CreatedAt, product.ID))
	}
	return pointers
}

func productPointer(partition, createdAt string, id int64) keyPair {
	return keyPair{PK: partition, SK: productPointerSK(createdAt, id)}
}

// --- Low level helpers ---

func (r *CatalogRepository) putEntity(ctx context.Context, item any, updatedAt string) error {
	return r.putItemWithCondition(
		ctx,
		item,
		"attribute_not_exists(updatedAt) OR updatedAt <= :incoming",
		map[string]types.AttributeValue{":incoming": &types.AttributeValueMemberS{Value: updatedAt}},
	)
}

func (r *CatalogRepository) putItem(ctx context.Context, item any) error {
	return r.putItemWithCondition(ctx, item, "", nil)
}

func (r *CatalogRepository) putItemWithCondition(
	ctx context.Context,
	item any,
	condition string,
	values map[string]types.AttributeValue,
) error {
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("dynamo: marshal item: %w", err)
	}

	input := &dynamodb.PutItemInput{TableName: aws.String(r.table), Item: av}
	if condition != "" {
		input.ConditionExpression = aws.String(condition)
		input.ExpressionAttributeValues = values
	}

	if _, err := r.db.PutItem(ctx, input); err != nil {
		var conditional *types.ConditionalCheckFailedException
		if errors.As(err, &conditional) {
			return errConditionFailed
		}
		return err
	}
	return nil
}

func (r *CatalogRepository) deleteEntity(ctx context.Context, pk, listingPK, listingSK string) error {
	return r.batchWrite(ctx, nil, []keyPair{
		{PK: pk, SK: metaSK},
		{PK: listingPK, SK: listingSK},
	})
}

func (r *CatalogRepository) getItem(ctx context.Context, pk, sk string) (map[string]types.AttributeValue, error) {
	out, err := r.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:      aws.String(r.table),
		Key:            compositeKey(pk, sk),
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return nil, err
	}
	if len(out.Item) == 0 {
		return nil, nil
	}
	return out.Item, nil
}

func (r *CatalogRepository) queryAll(ctx context.Context, pk string) ([]map[string]types.AttributeValue, error) {
	var items []map[string]types.AttributeValue
	var startKey map[string]types.AttributeValue

	for {
		page, lastKey, err := r.queryPage(ctx, pk, 0, startKey, true)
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

func (r *CatalogRepository) queryPage(
	ctx context.Context,
	pk string,
	limit int32,
	startKey map[string]types.AttributeValue,
	forward bool,
) ([]map[string]types.AttributeValue, map[string]types.AttributeValue, error) {
	input := &dynamodb.QueryInput{
		TableName:              aws.String(r.table),
		KeyConditionExpression: aws.String("pk = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: pk},
		},
		ScanIndexForward: aws.Bool(forward),
	}
	if limit > 0 {
		input.Limit = aws.Int32(limit)
	}
	if startKey != nil {
		input.ExclusiveStartKey = startKey
	}

	out, err := r.db.Query(ctx, input)
	if err != nil {
		return nil, nil, err
	}
	return out.Items, out.LastEvaluatedKey, nil
}

func (r *CatalogRepository) batchWrite(ctx context.Context, puts []any, deletes []keyPair) error {
	requests := make([]types.WriteRequest, 0, len(puts)+len(deletes))
	for _, put := range puts {
		av, err := attributevalue.MarshalMap(put)
		if err != nil {
			return fmt.Errorf("dynamo: marshal batch item: %w", err)
		}
		requests = append(requests, types.WriteRequest{PutRequest: &types.PutRequest{Item: av}})
	}
	for _, del := range deletes {
		requests = append(requests, types.WriteRequest{
			DeleteRequest: &types.DeleteRequest{Key: compositeKey(del.PK, del.SK)},
		})
	}

	for len(requests) > 0 {
		chunk := requests
		if len(chunk) > 25 {
			chunk = chunk[:25]
		}
		requests = requests[len(chunk):]

		pending := chunk
		for attempt := 0; attempt < 3 && len(pending) > 0; attempt++ {
			out, err := r.db.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{
				RequestItems: map[string][]types.WriteRequest{r.table: pending},
			})
			if err != nil {
				return err
			}
			pending = out.UnprocessedItems[r.table]
		}
		if len(pending) > 0 {
			return fmt.Errorf("dynamo: %d unprocessed batch items", len(pending))
		}
	}
	return nil
}

func buildProduct(items []map[string]types.AttributeValue) (catalog.Product, error) {
	var product catalog.Product
	found := false

	for _, item := range items {
		switch stringValue(item["entity"]) {
		case entityProduct:
			var entry productItem
			if err := attributevalue.UnmarshalMap(item, &entry); err != nil {
				return catalog.Product{}, err
			}
			tags := make([]catalog.Tag, 0, len(entry.Tags))
			for _, tag := range entry.Tags {
				tags = append(tags, catalog.Tag{ID: tag.ID, Name: tag.Name, Slug: tag.Slug})
			}
			product.ID = entry.ID
			product.Name = entry.Name
			product.Slug = entry.Slug
			product.Description = entry.Description
			product.ShortDescription = entry.ShortDescription
			product.Material = entry.Material
			product.CareInstructions = entry.CareInstructions
			product.SizeAndFit = entry.SizeAndFit
			product.DeliveryInfo = entry.DeliveryInfo
			product.Status = entry.Status
			product.BrandID = entry.BrandID
			product.CategoryID = entry.CategoryID
			product.SubcategoryID = entry.SubcategoryID
			product.Image = entry.Image
			product.ImageSizes = entry.ImageSizes
			product.YoutubeVideoID = entry.YoutubeVideoID
			product.Tags = tags
			product.CreatedAt = parseUTC(entry.CreatedAt)
			product.UpdatedAt = parseUTC(entry.UpdatedAt)
			found = true
		case entityVariant:
			var entry variantItem
			if err := attributevalue.UnmarshalMap(item, &entry); err != nil {
				continue
			}
			product.Variants = append(product.Variants, catalog.Variant{
				ID:             entry.ID,
				ProductID:      entry.ProductID,
				SKU:            entry.SKU,
				Price:          entry.Price,
				SalePrice:      entry.SalePrice,
				Color:          entry.Color,
				Hex:            entry.Hex,
				Size:           entry.Size,
				Image:          entry.Image,
				ImageSizes:     entry.ImageSizes,
				StockOnHand:    entry.StockOnHand,
				StockAvailable: entry.StockAvailable,
				UpdatedAt:      parseUTC(entry.UpdatedAt),
			})
		case entityImage:
			var entry imageItem
			if err := attributevalue.UnmarshalMap(item, &entry); err != nil {
				continue
			}
			product.Images = append(product.Images, catalog.Image{
				ID:        entry.ID,
				URL:       entry.URL,
				Sizes:     entry.Sizes,
				SortOrder: entry.SortOrder,
				IsPrimary: entry.IsPrimary,
				Alt:       entry.Alt,
				VariantID: entry.VariantID,
			})
		}
	}

	if !found {
		return catalog.Product{}, catalog.ErrNotFound
	}

	sort.Slice(product.Variants, func(i, j int) bool { return product.Variants[i].ID < product.Variants[j].ID })
	sort.Slice(product.Images, func(i, j int) bool {
		if product.Images[i].SortOrder == product.Images[j].SortOrder {
			return product.Images[i].ID < product.Images[j].ID
		}
		return product.Images[i].SortOrder < product.Images[j].SortOrder
	})

	return product, nil
}

func listingPartition(listing catalog.Listing) string {
	switch listing.Kind {
	case catalog.ListingPublished:
		return "PRODUCTS#published"
	case catalog.ListingCategory:
		return "CATEGORY#" + listing.ID
	case catalog.ListingSubcategory:
		return "SUBCATEGORY#" + listing.ID
	case catalog.ListingBrand:
		return "BRAND#" + listing.ID
	default:
		return ""
	}
}

func compositeKey(pk, sk string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"pk": &types.AttributeValueMemberS{Value: pk},
		"sk": &types.AttributeValueMemberS{Value: sk},
	}
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
