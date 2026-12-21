package decks

import (
	"context"
	"database/sql"
)

// One signal per account, even across refreshes or repeated copies. No guest
// identifiers, timestamps or references to the user's private copies.
const engagementSchema = `
 CREATE TABLE IF NOT EXISTS public_deck_engagement (
   deck_id BIGINT NOT NULL REFERENCES decks(id) ON DELETE CASCADE,
   kind TEXT NOT NULL CHECK (kind IN ('like','view','fork')),
   user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
   PRIMARY KEY (deck_id, kind, user_id)
 );
 CREATE INDEX IF NOT EXISTS public_deck_engagement_user_idx ON public_deck_engagement(user_id)`

type Engagement struct {
	Likes, Views, Forks int64
}

const addSignal = `
 INSERT INTO public_deck_engagement(deck_id, kind, user_id)
 SELECT id, $3, $2 FROM decks
 WHERE id=$1 AND is_public AND user_id<>$2
 ON CONFLICT DO NOTHING`

func SetPublicLike(ctx context.Context, db *sql.DB, slug string, userID int64, liked bool) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM decks WHERE public_slug=$1 AND is_public AND user_id<>$2 FOR SHARE`, NormalizePublicSlug(slug), userID).Scan(&id)
	if err != nil {
		return err
	}
	if liked {
		_, err = tx.ExecContext(ctx, addSignal, id, userID, "like")
	} else {
		_, err = tx.ExecContext(ctx, `DELETE FROM public_deck_engagement WHERE deck_id=$1 AND user_id=$2 AND kind='like'`, id, userID)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func PublicEngagement(ctx context.Context, db *sql.DB, deckID, viewerID int64, recordView bool) (Engagement, bool, error) {
	var counts Engagement
	var liked bool
	if recordView && viewerID > 0 {
		if _, err := db.ExecContext(ctx, addSignal, deckID, viewerID, "view"); err != nil {
			return counts, false, err
		}
	}
	err := db.QueryRowContext(ctx, `
 SELECT count(*) FILTER (WHERE kind='like'), count(*) FILTER (WHERE kind='view'),
 count(*) FILTER (WHERE kind='fork'), count(*) FILTER (WHERE kind='like' AND e.user_id=$2)>0
 FROM public_deck_engagement e JOIN decks d ON d.id=e.deck_id
 WHERE e.deck_id=$1 AND d.is_public`, deckID, viewerID).Scan(&counts.Likes, &counts.Views, &counts.Forks, &liked)
	return counts, liked, err
}
