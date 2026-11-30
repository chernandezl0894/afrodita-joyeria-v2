package dynamo

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/oklog/ulid/v2"

	syncjob "github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/sync"
)

// SyncRepository persists sync state and run history.
type SyncRepository struct {
	db    *dynamodb.Client
	table string
}

func NewSyncRepository(db *dynamodb.Client, table string) *SyncRepository {
	return &SyncRepository{db: db, table: table}
}

func (r *SyncRepository) GetState(ctx context.Context, resource string) (syncjob.State, error) {
	out, err := r.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.table),
		Key: compositeKey(
			"SYNC#"+resource,
			"STATE",
		),
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return syncjob.State{}, err
	}
	if len(out.Item) == 0 {
		return syncjob.State{Resource: resource}, nil
	}

	var item syncStateItem
	if err := attributevalue.UnmarshalMap(out.Item, &item); err != nil {
		return syncjob.State{}, err
	}

	return syncjob.State{
		Resource:       item.Resource,
		Cursor:         item.Cursor,
		Watermark:      item.Watermark,
		LastRunAt:      item.LastRunAt,
		LastSuccessAt:  item.LastSuccessAt,
		LastError:      item.LastError,
		Status:         item.Status,
		ItemsProcessed: item.ItemsProcessed,
	}, nil
}

func (r *SyncRepository) SaveState(ctx context.Context, state syncjob.State) error {
	return r.put(ctx, syncStateItem{
		PK:             "SYNC#" + state.Resource,
		SK:             "STATE",
		Resource:       state.Resource,
		Cursor:         state.Cursor,
		Watermark:      state.Watermark,
		LastRunAt:      state.LastRunAt,
		LastSuccessAt:  state.LastSuccessAt,
		LastError:      state.LastError,
		Status:         state.Status,
		ItemsProcessed: state.ItemsProcessed,
	})
}

func (r *SyncRepository) SaveRun(ctx context.Context, run syncjob.Run) error {
	id := ulid.Make().String()
	return r.put(ctx, syncRunItem{
		PK:         "SYNCRUN#" + id,
		SK:         "META",
		Resource:   run.Resource,
		StartedAt:  run.StartedAt,
		FinishedAt: run.FinishedAt,
		Status:     run.Status,
		Pages:      run.Pages,
		Items:      run.Items,
		Error:      run.Error,
		TTL:        time.Now().Add(30 * 24 * time.Hour).Unix(),
	})
}

func (r *SyncRepository) put(ctx context.Context, item any) error {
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

// Repository combines the catalog reader/writer and the sync state store.
type Repository struct {
	*CatalogRepository
	*SyncRepository
}

func NewRepository(db *dynamodb.Client, catalogTable, syncTable string) *Repository {
	return &Repository{
		CatalogRepository: NewCatalogRepository(db, catalogTable),
		SyncRepository:    NewSyncRepository(db, syncTable),
	}
}
