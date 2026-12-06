package controlcenter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"free9ja/api/internal/db"
	"free9ja/api/internal/db/queries"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

type Service struct {
	queries *queries.Queries
	rdb     *redis.Client
}

func NewService(q *queries.Queries, rdb *redis.Client) *Service {
	return &Service{
		queries: q,
		rdb:     rdb,
	}
}

// Makes the Redis key name for one user's access.
func (s *Service) accessCacheKey(userID int64, partyID int16, electionGroupID int32) string {
	return fmt.Sprintf("%s%d:party:%d:eg:%d", db.RedisControlCenterAccess, userID, partyID, electionGroupID)
}

// GetUserAccess returns a user's control-center access row for a party and election group, using Redis cache first.
func (s *Service) GetUserAccess(ctx context.Context, userID int64, partyID int16, electionGroupID int32) (*queries.GetControlCenterAccessByUserPartyAndElectionGroupRow, error) {
	if userID <= 0 || partyID <= 0 || electionGroupID <= 0 {
		return nil, errors.New("user_id, party_id, and election_group_id must be positive")
	}

	// Check Redis cache first.
	if cached, err := s.rdb.Get(ctx, s.accessCacheKey(userID, partyID, electionGroupID)).Bytes(); err == nil {
		var row queries.GetControlCenterAccessByUserPartyAndElectionGroupRow
		if jsonErr := json.Unmarshal(cached, &row); jsonErr == nil {
			return &row, nil
		}
	}

	// If not in Redis, ask the database.
	row, err := s.queries.GetControlCenterAccessByUserPartyAndElectionGroup(ctx, queries.GetControlCenterAccessByUserPartyAndElectionGroupParams{
		UserID:          userID,
		PartyID:         partyID,
		ElectionGroupID: electionGroupID,
	})
	if err != nil {
		// No row means this user has no access.
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	// Save it in Redis for next time.
	if jsonBytes, mErr := json.Marshal(row); mErr == nil {
		_ = s.rdb.Set(ctx, s.accessCacheKey(userID, partyID, electionGroupID), jsonBytes, db.RedisSevenDaysTTL).Err()
	}

	return &row, nil
}
