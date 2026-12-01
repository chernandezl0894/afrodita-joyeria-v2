package dynamo

import (
	"encoding/base64"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const (
	metaSK            = "META"
	entityProduct     = "PRODUCT"
	entityVariant     = "VARIANT"
	entityImage       = "IMAGE"
	entityBrand       = "BRAND"
	entityCategory    = "CATEGORY"
	entitySubcategory = "SUBCATEGORY"
)

type tagItem struct {
	ID   int64  `dynamodbav:"id"`
	Name string `dynamodbav:"name"`
	Slug string `dynamodbav:"slug"`
}

type productItem struct {
	PK               string            `dynamodbav:"pk"`
	SK               string            `dynamodbav:"sk"`
	Entity           string            `dynamodbav:"entity"`
	ID               int64             `dynamodbav:"id"`
	Name             string            `dynamodbav:"name"`
	Slug             string            `dynamodbav:"slug"`
	Description      string            `dynamodbav:"description"`
	ShortDescription string            `dynamodbav:"shortDescription,omitempty"`
	Material         string            `dynamodbav:"material,omitempty"`
	CareInstructions string            `dynamodbav:"careInstructions,omitempty"`
	SizeAndFit       string            `dynamodbav:"sizeAndFit,omitempty"`
	DeliveryInfo     string            `dynamodbav:"deliveryInfo,omitempty"`
	Status           string            `dynamodbav:"status"`
	BrandID          int64             `dynamodbav:"brandId"`
	CategoryID       int64             `dynamodbav:"categoryId"`
	SubcategoryID    int64             `dynamodbav:"subcategoryId"`
	Image            string            `dynamodbav:"image,omitempty"`
	ImageSizes       map[string]string `dynamodbav:"imageSizes,omitempty"`
	YoutubeVideoID   string            `dynamodbav:"youtubeVideoId,omitempty"`
	Tags             []tagItem         `dynamodbav:"tags,omitempty"`
	CreatedAt        string            `dynamodbav:"createdAt"`
	UpdatedAt        string            `dynamodbav:"updatedAt"`
	DeletedAt        string            `dynamodbav:"deletedAt,omitempty"`
}

type variantItem struct {
	PK             string            `dynamodbav:"pk"`
	SK             string            `dynamodbav:"sk"`
	Entity         string            `dynamodbav:"entity"`
	ID             int64             `dynamodbav:"id"`
	ProductID      int64             `dynamodbav:"productId"`
	SKU            string            `dynamodbav:"sku"`
	Price          int64             `dynamodbav:"price"`
	SalePrice      *int64            `dynamodbav:"salePrice,omitempty"`
	Color          string            `dynamodbav:"color,omitempty"`
	Hex            string            `dynamodbav:"hex,omitempty"`
	Size           string            `dynamodbav:"size,omitempty"`
	Image          string            `dynamodbav:"image,omitempty"`
	ImageSizes     map[string]string `dynamodbav:"imageSizes,omitempty"`
	StockOnHand    int               `dynamodbav:"stockOnHand"`
	StockAvailable int               `dynamodbav:"stockAvailable"`
	StockUpdatedAt string            `dynamodbav:"stockUpdatedAt,omitempty"`
	CreatedAt      string            `dynamodbav:"createdAt"`
	UpdatedAt      string            `dynamodbav:"updatedAt"`
	DeletedAt      string            `dynamodbav:"deletedAt,omitempty"`
}

type imageItem struct {
	PK        string            `dynamodbav:"pk"`
	SK        string            `dynamodbav:"sk"`
	Entity    string            `dynamodbav:"entity"`
	ID        string            `dynamodbav:"id"`
	ProductID int64             `dynamodbav:"productId"`
	VariantID *int64            `dynamodbav:"variantId,omitempty"`
	URL       string            `dynamodbav:"url"`
	Sizes     map[string]string `dynamodbav:"sizes,omitempty"`
	SortOrder int               `dynamodbav:"sortOrder"`
	IsPrimary bool              `dynamodbav:"isPrimary"`
	Alt       string            `dynamodbav:"alt,omitempty"`
	UpdatedAt string            `dynamodbav:"updatedAt"`
	DeletedAt string            `dynamodbav:"deletedAt,omitempty"`
}

type brandItem struct {
	PK         string            `dynamodbav:"pk"`
	SK         string            `dynamodbav:"sk"`
	Entity     string            `dynamodbav:"entity"`
	ID         int64             `dynamodbav:"id"`
	Name       string            `dynamodbav:"name"`
	Slug       string            `dynamodbav:"slug"`
	Image      string            `dynamodbav:"image,omitempty"`
	ImageSizes map[string]string `dynamodbav:"imageSizes,omitempty"`
	IsActive   bool              `dynamodbav:"isActive"`
	UpdatedAt  string            `dynamodbav:"updatedAt"`
	DeletedAt  string            `dynamodbav:"deletedAt,omitempty"`
}

type categoryItem struct {
	PK         string            `dynamodbav:"pk"`
	SK         string            `dynamodbav:"sk"`
	Entity     string            `dynamodbav:"entity"`
	ID         int64             `dynamodbav:"id"`
	Name       string            `dynamodbav:"name"`
	Slug       string            `dynamodbav:"slug"`
	Image      string            `dynamodbav:"image,omitempty"`
	ImageSizes map[string]string `dynamodbav:"imageSizes,omitempty"`
	IsActive   bool              `dynamodbav:"isActive"`
	UpdatedAt  string            `dynamodbav:"updatedAt"`
	DeletedAt  string            `dynamodbav:"deletedAt,omitempty"`
}

type subcategoryItem struct {
	PK         string            `dynamodbav:"pk"`
	SK         string            `dynamodbav:"sk"`
	Entity     string            `dynamodbav:"entity"`
	ID         int64             `dynamodbav:"id"`
	CategoryID int64             `dynamodbav:"categoryId"`
	Name       string            `dynamodbav:"name"`
	Slug       string            `dynamodbav:"slug"`
	Image      string            `dynamodbav:"image,omitempty"`
	ImageSizes map[string]string `dynamodbav:"imageSizes,omitempty"`
	IsActive   bool              `dynamodbav:"isActive"`
	UpdatedAt  string            `dynamodbav:"updatedAt"`
	DeletedAt  string            `dynamodbav:"deletedAt,omitempty"`
}

type pointerItem struct {
	PK        string `dynamodbav:"pk"`
	SK        string `dynamodbav:"sk"`
	Entity    string `dynamodbav:"entity"`
	ProductID int64  `dynamodbav:"productId"`
}

type slugItem struct {
	PK        string `dynamodbav:"pk"`
	SK        string `dynamodbav:"sk"`
	Entity    string `dynamodbav:"entity"`
	Slug      string `dynamodbav:"slug"`
	ProductID int64  `dynamodbav:"productId"`
}

type variantPointerItem struct {
	PK        string `dynamodbav:"pk"`
	SK        string `dynamodbav:"sk"`
	Entity    string `dynamodbav:"entity"`
	ProductID int64  `dynamodbav:"productId"`
	VariantID int64  `dynamodbav:"variantId"`
}

type syncStateItem struct {
	PK             string `dynamodbav:"pk"`
	SK             string `dynamodbav:"sk"`
	Resource       string `dynamodbav:"resource"`
	Cursor         string `dynamodbav:"cursor,omitempty"`
	Watermark      string `dynamodbav:"watermark,omitempty"`
	LastRunAt      string `dynamodbav:"lastRunAt,omitempty"`
	LastSuccessAt  string `dynamodbav:"lastSuccessAt,omitempty"`
	LastError      string `dynamodbav:"lastError,omitempty"`
	Status         string `dynamodbav:"status"`
	ItemsProcessed int    `dynamodbav:"itemsProcessed"`
}

type syncRunItem struct {
	PK         string `dynamodbav:"pk"`
	SK         string `dynamodbav:"sk"`
	Resource   string `dynamodbav:"resource"`
	StartedAt  string `dynamodbav:"startedAt"`
	FinishedAt string `dynamodbav:"finishedAt,omitempty"`
	Status     string `dynamodbav:"status"`
	Pages      int    `dynamodbav:"pages"`
	Items      int    `dynamodbav:"items"`
	Error      string `dynamodbav:"error,omitempty"`
	TTL        int64  `dynamodbav:"ttl,omitempty"`
}

func utc(value string) string {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return value
	}
	return t.UTC().Format(time.RFC3339)
}

func parseUTC(value string) time.Time {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}
	}
	return t.UTC()
}

func stringValue(av types.AttributeValue) string {
	if value, ok := av.(*types.AttributeValueMemberS); ok {
		return value.Value
	}
	return ""
}

func numberValue(av types.AttributeValue) int64 {
	if value, ok := av.(*types.AttributeValueMemberN); ok {
		parsed, _ := strconv.ParseInt(value.Value, 10, 64)
		return parsed
	}
	return 0
}

func encodeCursor(key map[string]types.AttributeValue) string {
	pk := stringValue(key["pk"])
	sk := stringValue(key["sk"])
	if pk == "" || sk == "" {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString([]byte(pk + "\x00" + sk))
}

func decodeCursor(cursor string) map[string]types.AttributeValue {
	if cursor == "" {
		return nil
	}
	decoded, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil
	}
	parts := strings.SplitN(string(decoded), "\x00", 2)
	if len(parts) != 2 {
		return nil
	}
	return map[string]types.AttributeValue{
		"pk": &types.AttributeValueMemberS{Value: parts[0]},
		"sk": &types.AttributeValueMemberS{Value: parts[1]},
	}
}

func productPK(id int64) string { return "PRODUCT#" + strconv.FormatInt(id, 10) }
func slugPK(slug string) string { return "SLUG#" + slug }
func variantPK(id int64) string { return "VARIANT#" + strconv.FormatInt(id, 10) }
func brandPK(id int64) string   { return "BRAND#" + strconv.FormatInt(id, 10) }

func variantSK(id int64) string { return "VARIANT#" + strconv.FormatInt(id, 10) }
func imageSK(id string) string  { return "IMAGE#" + id }
func productPointerSK(createdAt string, id int64) string {
	return "PRODUCT#" + createdAt + "#" + strconv.FormatInt(id, 10)
}
