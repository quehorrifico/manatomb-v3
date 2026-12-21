package decks

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
)

func TestEngagementSort(t *testing.T) {
	for _, mode := range []string{"likes", "views", "forks"} {
		query, _ := buildPublicDeckListQuery(PublicDeckFilters{Sort: mode})
		if !strings.Contains(query, "ORDER BY "+mode+" DESC, d.published_at DESC NULLS LAST, d.id DESC") {
			t.Errorf("missing deterministic order for %s", mode)
		}
	}
}

func TestPublicEngagementPostgres(t *testing.T) {
	dsn := os.Getenv("MANATOMB_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	ctx := context.Background()
	// Run the production constraints against session-local fixture tables.
	_, err = db.Exec(`
 CREATE TEMP TABLE users(id BIGINT PRIMARY KEY);
 CREATE TEMP TABLE decks(id BIGINT PRIMARY KEY, user_id BIGINT, public_slug TEXT, is_public BOOLEAN);
 INSERT INTO users VALUES (1),(2);
 INSERT INTO decks VALUES (10,1,'shown',true),(11,1,'hidden',false);
 ` + strings.Replace(engagementSchema, "CREATE TABLE IF NOT EXISTS", "CREATE TEMP TABLE", 1))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, user int64
		slug     string
	}{{10, 1, "shown"}, {11, 2, "hidden"}} {
		if err := SetPublicLike(ctx, db, tc.slug, tc.user, true); err != sql.ErrNoRows {
			t.Fatalf("unexpected like result: %v", err)
		}
		if _, _, err := PublicEngagement(ctx, db, tc.id, tc.user, true); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := db.QueryRow("SELECT count(*) FROM public_deck_engagement").Scan(&n); err != nil || n != 0 {
		t.Fatalf("unexpected signals: %d, %v", n, err)
	}
	for i := 0; i < 2; i++ {
		if err := SetPublicLike(ctx, db, "shown", 2, true); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(addSignal, 10, 2, "fork"); err != nil {
			t.Fatal(err)
		}
		counts, liked, err := PublicEngagement(ctx, db, 10, 2, true)
		if err != nil || !liked || counts != (Engagement{Likes: 1, Views: 1, Forks: 1}) {
			t.Fatalf("counts=%v liked=%v err=%v", counts, liked, err)
		}
	}
	if err := SetPublicLike(ctx, db, "shown", 2, false); err != nil {
		t.Fatal(err)
	}
	counts, liked, err := PublicEngagement(ctx, db, 10, 0, true)
	if err != nil || liked || counts.Likes != 0 || counts.Views != 1 {
		t.Fatalf("guest: %v %v %v", counts, liked, err)
	}
}
