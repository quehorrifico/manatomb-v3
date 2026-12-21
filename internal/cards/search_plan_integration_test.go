package cards

import (
	"context"
	"database/sql"
	"os"
	"testing"
)

// Exercise actual PostgreSQL pagination, including multiple printings per
// oracle card and printing filters that must match the same printing.
func TestCardSearchCountPostgres(t *testing.T) {
	url := os.Getenv("MANATOMB_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires a disposable PostgreSQL database")
	}
	db, err := sql.Open("postgres", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	ctx := context.Background()
	if err := EnsureCardsTable(ctx, db); err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `
		CREATE TEMP TABLE oracle_cards (LIKE public.oracle_cards INCLUDING DEFAULTS INCLUDING GENERATED);
		CREATE TEMP TABLE card_prints (LIKE public.card_prints INCLUDING DEFAULTS INCLUDING GENERATED);
		INSERT INTO oracle_cards (oracle_id, name, layout, type_line) VALUES
			('00000000-0000-0000-0000-000000000001', 'Test Alpha', 'normal', 'Creature'),
			('00000000-0000-0000-0000-000000000002', 'Test Beta', 'normal', 'Creature'),
			('00000000-0000-0000-0000-000000000003', 'Test Gamma', 'normal', 'Creature'),
			('00000000-0000-0000-0000-000000000004', 'Test Delta', 'normal', 'Creature');
		INSERT INTO card_prints (scryfall_id, oracle_id, name, set_code, collector_number, rarity, released_at) VALUES
			('10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001', 'Test Alpha', 'tst', '1', 'rare', '2025-01-01'),
			('10000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-000000000001', 'Test Alpha', 'tst', '2', 'rare', '2026-01-01'),
			('10000000-0000-0000-0000-000000000003', '00000000-0000-0000-0000-000000000002', 'Test Beta', 'tst', '3', 'rare', '2025-01-01'),
			('10000000-0000-0000-0000-000000000004', '00000000-0000-0000-0000-000000000003', 'Test Gamma', 'tst', '4', 'common', '2025-01-01'),
			('10000000-0000-0000-0000-000000000005', '00000000-0000-0000-0000-000000000003', 'Test Gamma', 'other', '1', 'rare', '2025-01-01');
	`)
	if err != nil {
		t.Fatal(err)
	}

	// Counting without printing filters must include cards without a default print.
	all, err := SearchCardsWithOutcome(ctx, db, CardSearchParams{Layout: "normal", Limit: 1})
	if err != nil || all.Total != 4 || all.TotalPages != 4 {
		t.Fatalf("ordinary search = %+v, %v", all, err)
	}
	params := CardSearchParams{
		Query: "Test", SetQuery: "tst", Rarity: "rare",
		Limit: 1, Sort: "alphabetical", SortDirection: "asc",
	}
	first, err := SearchCardsWithOutcome(ctx, db, params)
	if err != nil || first.Total != 2 || first.TotalPages != 2 || len(first.Cards) != 1 ||
		first.Cards[0].ID != "10000000-0000-0000-0000-000000000002" {
		t.Fatalf("first page = %+v, %v", first, err)
	}
	params.Page = 99
	last, err := SearchCardsWithOutcome(ctx, db, params)
	if err != nil || last.Total != 2 || last.Page != 2 || len(last.Cards) != 1 ||
		last.Cards[0].Name != "Test Beta" {
		t.Fatalf("last page = %+v, %v", last, err)
	}
	params.SetQuery = "missing"
	empty, err := SearchCardsWithOutcome(ctx, db, params)
	if err != nil || empty.Total != 0 || empty.TotalPages != 0 || len(empty.Cards) != 0 {
		t.Fatalf("empty page = %+v, %v", empty, err)
	}
}
