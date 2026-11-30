package sync

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
)

type fakeStateRepo struct {
	states []State
	runs   []Run
	getErr error
}

func (f *fakeStateRepo) GetState(_ context.Context, resource string) (State, error) {
	if f.getErr != nil {
		return State{}, f.getErr
	}
	return State{Resource: resource}, nil
}

func (f *fakeStateRepo) SaveState(_ context.Context, state State) error {
	f.states = append(f.states, state)
	return nil
}

func (f *fakeStateRepo) SaveRun(_ context.Context, run Run) error {
	f.runs = append(f.runs, run)
	return nil
}

func TestSyncResource_SinglePageSavesSuccess(t *testing.T) {
	repo := &fakeStateRepo{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	now := func() time.Time { return time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC) }

	fetch := func(_ context.Context, _ string, _ *string, _ int) ([]int64, mainstore.PageMeta, error) {
		return []int64{1, 2, 3}, mainstore.PageMeta{HasMore: false}, nil
	}

	var upserted []int64
	upsert := func(_ context.Context, item int64) error {
		upserted = append(upserted, item)
		return nil
	}

	started := time.Date(2026, 11, 30, 11, 0, 0, 0, time.UTC)
	err := syncResource(context.Background(), repo, logger, now, 200, "products", started, fetch, upsert)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(upserted) != 3 {
		t.Fatalf("expected 3 upserts, got %d", len(upserted))
	}
	if len(repo.states) != 1 || repo.states[0].Status != "success" {
		t.Fatalf("unexpected states: %+v", repo.states)
	}
	if repo.states[0].Watermark != "2026-11-30T11:00:00Z" {
		t.Fatalf("unexpected watermark: %s", repo.states[0].Watermark)
	}
	if len(repo.runs) != 1 || repo.runs[0].Items != 3 {
		t.Fatalf("unexpected runs: %+v", repo.runs)
	}
}

func TestSyncResource_WalksCursorPages(t *testing.T) {
	repo := &fakeStateRepo{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	now := func() time.Time { return time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC) }

	next := "page-2"
	first := true
	fetch := func(_ context.Context, _ string, cursor *string, _ int) ([]int64, mainstore.PageMeta, error) {
		if first {
			first = false
			if cursor != nil {
				t.Fatalf("first page should not have cursor")
			}
			return []int64{1}, mainstore.PageMeta{HasMore: true, NextCursor: &next}, nil
		}
		if cursor == nil || *cursor != "page-2" {
			t.Fatalf("expected page-2 cursor, got %v", cursor)
		}
		return []int64{2}, mainstore.PageMeta{HasMore: false}, nil
	}

	upsert := func(_ context.Context, _ int64) error { return nil }

	err := syncResource(context.Background(), repo, logger, now, 200, "variants", time.Now().UTC(), fetch, upsert)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repo.runs) != 1 || repo.runs[0].Pages != 2 {
		t.Fatalf("expected 2 pages, got %+v", repo.runs)
	}
}

func TestSyncResource_FetchErrorSavesFailure(t *testing.T) {
	repo := &fakeStateRepo{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	now := func() time.Time { return time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC) }

	fetch := func(_ context.Context, _ string, _ *string, _ int) ([]int64, mainstore.PageMeta, error) {
		return nil, mainstore.PageMeta{}, mainstore.ErrUnavailable
	}
	upsert := func(_ context.Context, _ int64) error { return nil }

	err := syncResource(context.Background(), repo, logger, now, 200, "inventory", time.Now().UTC(), fetch, upsert)
	if !errors.Is(err, mainstore.ErrUnavailable) {
		t.Fatalf("expected ErrUnavailable, got %v", err)
	}
	if len(repo.runs) != 1 || repo.runs[0].Status != "failed" {
		t.Fatalf("expected failed run, got %+v", repo.runs)
	}
	if len(repo.states) != 1 || repo.states[0].Status != "failed" {
		t.Fatalf("expected failed state, got %+v", repo.states)
	}
}
