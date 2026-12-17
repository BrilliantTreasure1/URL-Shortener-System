package application

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
)

type genCall struct {
	count  int
	length int
}

type mockCodeGenerator struct {
	perCall [][]string
	errAt   int
	err     error
	calls   []genCall
}

func (m *mockCodeGenerator) Generate(count, length int) ([]string, error) {
	m.calls = append(m.calls, genCall{count: count, length: length})
	i := len(m.calls)
	if m.errAt == i {
		return nil, m.err
	}
	if i <= len(m.perCall) {
		return m.perCall[i-1], nil
	}
	out := make([]string, count)
	for j := range out {
		out[j] = fmt.Sprintf("c%d_%d", i, j)
	}
	return out, nil
}

type mockGenerateRepo struct {
	inserted    []int64
	insertErrAt int
	insertErr   error
	batches     [][]string
}

func (m *mockGenerateRepo) InsertAvailableBatch(ctx context.Context, codes []string) (int64, error) {
	m.batches = append(m.batches, codes)
	i := len(m.batches)
	if m.insertErrAt == i {
		return 0, m.insertErr
	}
	if i <= len(m.inserted) {
		return m.inserted[i-1], nil
	}
	return int64(len(codes)), nil
}

func (m *mockGenerateRepo) CountAvailable(ctx context.Context) (int64, error) {
	return 0, nil
}

func TestGeneratePoolUseCaseGenerate(t *testing.T) {
	genErr := errors.New("boom")
	insertErr := errors.New("db down")

	tests := []struct {
		name string

		count  int
		length int
		batch  int
		gen    *mockCodeGenerator
		repo   *mockGenerateRepo

		wantErr       string
		wantBatches   int
		wantGenerated int
		wantInserted  int64
		wantSkipped   int64
		wantGenCalls  []genCall
		wantRepoCalls int
	}{
		{
			name: "batches 25 by 10", count: 25, length: 6, batch: 10,
			gen: &mockCodeGenerator{}, repo: &mockGenerateRepo{},
			wantBatches: 3, wantGenerated: 25, wantInserted: 25,
			wantGenCalls: []genCall{{10, 6}, {10, 6}, {5, 6}}, wantRepoCalls: 3,
		},
		{
			name: "zero count", count: 0, length: 6, batch: 10,
			gen: &mockCodeGenerator{}, repo: &mockGenerateRepo{},
		},
		{
			name: "negative count", count: -1, length: 6, batch: 10,
			gen: &mockCodeGenerator{}, repo: &mockGenerateRepo{},
			wantErr: "count cannot be negative",
		},
		{
			name: "zero length", count: 10, length: 0, batch: 10,
			gen: &mockCodeGenerator{}, repo: &mockGenerateRepo{},
			wantErr: "length must be positive",
		},
		{
			name: "zero batch size", count: 10, length: 6, batch: 0,
			gen: &mockCodeGenerator{}, repo: &mockGenerateRepo{},
			wantErr: "batch size must be positive",
		},
		{
			name: "generator error", count: 10, length: 6, batch: 5,
			gen: &mockCodeGenerator{errAt: 1, err: genErr}, repo: &mockGenerateRepo{},
			wantErr:      "generate codes: boom",
			wantGenCalls: []genCall{{5, 6}},
		},
		{
			name: "insert error on second batch", count: 4, length: 6, batch: 2,
			gen:           &mockCodeGenerator{},
			repo:          &mockGenerateRepo{insertErrAt: 2, insertErr: insertErr},
			wantErr:       "insert batch: db down",
			wantGenCalls:  []genCall{{2, 6}, {2, 6}},
			wantRepoCalls: 2,
		},
		{
			name: "partial insert counts as skipped", count: 4, length: 6, batch: 2,
			gen: &mockCodeGenerator{}, repo: &mockGenerateRepo{inserted: []int64{2, 1}},
			wantBatches: 2, wantGenerated: 4, wantInserted: 3, wantSkipped: 1,
			wantGenCalls:  []genCall{{2, 6}, {2, 6}},
			wantRepoCalls: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewGeneratePoolUseCase(tt.gen, tt.repo).Generate(
				context.Background(), tt.count, tt.length, tt.batch,
			)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error %q, got nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Fatalf("expected error %q, got %q", tt.wantErr, err.Error())
				}
				if got != nil {
					t.Fatalf("expected nil result on error, got %+v", got)
				}
			} else {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				if got == nil {
					t.Fatal("expected result, got nil")
				}
				if got.Batches != tt.wantBatches {
					t.Errorf("expected batches %d, got %d", tt.wantBatches, got.Batches)
				}
				if got.Generated != tt.wantGenerated {
					t.Errorf("expected generated %d, got %d", tt.wantGenerated, got.Generated)
				}
				if got.Inserted != tt.wantInserted {
					t.Errorf("expected inserted %d, got %d", tt.wantInserted, got.Inserted)
				}
				if got.Skipped != tt.wantSkipped {
					t.Errorf("expected skipped %d, got %d", tt.wantSkipped, got.Skipped)
				}
			}

			if !reflect.DeepEqual(tt.gen.calls, tt.wantGenCalls) {
				t.Errorf("expected generator calls %v, got %v", tt.wantGenCalls, tt.gen.calls)
			}
			if len(tt.repo.batches) != tt.wantRepoCalls {
				t.Errorf("expected %d insert calls, got %d", tt.wantRepoCalls, len(tt.repo.batches))
			}
		})
	}
}
