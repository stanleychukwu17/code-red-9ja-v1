package seedservice

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"

	"free9ja/api/internal/constants"
	"free9ja/api/internal/db"
	"free9ja/api/internal/db/queries"
	authservice "free9ja/api/internal/service/auth"
	bodiesservice "free9ja/api/internal/service/bodies"
	electionsservice "free9ja/api/internal/service/elections"
	partiesservice "free9ja/api/internal/service/parties"
	usersservice "free9ja/api/internal/service/users"
	"free9ja/api/internal/utils"
	"free9ja/api/internal/worker"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/sync/errgroup"
)

type SeedService struct {
	queries          *queries.Queries
	pool             *pgxpool.Pool
	rdb              *redis.Client
	taskDistributor  worker.TaskDistributor
	authService      *authservice.AuthService
	bodiesService    *bodiesservice.BodiesService
	usersService     *usersservice.UsersService
	partiesService   *partiesservice.PartiesService
	electionsService *electionsservice.ElectionsService
}

func NewSeedService(
	q *queries.Queries,
	pool *pgxpool.Pool,
	rdb *redis.Client,
	taskDistributor worker.TaskDistributor,
	authService *authservice.AuthService,
	bodiesService *bodiesservice.BodiesService,
	usersService *usersservice.UsersService,
	partiesService *partiesservice.PartiesService,
	electionsService *electionsservice.ElectionsService,
) *SeedService {
	return &SeedService{
		queries:          q,
		pool:             pool,
		rdb:              rdb,
		taskDistributor:  taskDistributor,
		authService:      authService,
		bodiesService:    bodiesService,
		usersService:     usersService,
		partiesService:   partiesService,
		electionsService: electionsService,
	}
}

// SeedUsers registers a batch of new users from a seed request.
// It handles password hashing, database insertion, generates fake IDs, caches user details in Redis,
// and optionally appends user verification badges (e.g., for politicians).
// SeedUsers registers a batch of new users from a seed request using high-throughput batching.
// It pre-computes password hashes, caches country data in-memory, executes chunked pgx.Batch transactions,
// populates secondary tables (more_info, verifications, phones, badges) in a pipelined batch,
// and bulk-updates Redis registration mappings.
func (s *SeedService) SeedUsers(ctx context.Context, users []SeedUserRequest) (string, error) {
	if len(users) == 0 {
		return "No users provided to seed", nil
	}

	// 1. Precompute bcrypt hashes for distinct passwords in the batch.
	passwordHashes := make(map[string]string)
	for i := range users {
		pwd := users[i].Password
		if _, exists := passwordHashes[pwd]; !exists {
			hashed, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
			if err != nil {
				return "", fmt.Errorf("failed to hash password for seed users: %w", err)
			}
			passwordHashes[pwd] = string(hashed)
		}
	}

	// 2. In-memory cache for country data to eliminate redundant DB/Redis round-trips during phone validation.
	countryCache := make(map[int16]queries.GetCountryByIDRow)

	// In-memory cache for party chapters across tiers (national, state, lga, ward)
	nationalChapters := make(map[int16]int32)
	stateChapters := make(map[string]int32)
	lgaChapters := make(map[string]int32)
	wardChapters := make(map[string]int32)

	chapRows, chapErr := s.pool.Query(ctx, `SELECT id, party_id, chapter_type, state_id, lga_id, ward_id FROM party_chapters`)
	if chapErr == nil {
		for chapRows.Next() {
			var cid int32
			var pid int16
			var cType string
			var sid *int16
			var lid *int32
			var wid *int32
			if err := chapRows.Scan(&cid, &pid, &cType, &sid, &lid, &wid); err == nil {
				switch cType {
				case "national":
					nationalChapters[pid] = cid
				case "state":
					if sid != nil {
						stateChapters[fmt.Sprintf("%d:%d", pid, *sid)] = cid
					}
				case "lga":
					if lid != nil {
						lgaChapters[fmt.Sprintf("%d:%d", pid, *lid)] = cid
					}
				case "ward":
					if wid != nil {
						wardChapters[fmt.Sprintf("%d:%d", pid, *wid)] = cid
					}
				}
			}
		}
		chapRows.Close()
	}

	// Pre-seed any party chapters required by the incoming users batch that do not yet exist
	{
		// Composite keys for state, LGA, and ward chapter lookups
		type stPair struct{ pid, sid int16 }
		type lgaPair struct {
			pid int16
			lid int32
		}
		type wardPair struct {
			pid int16
			wid int32
		}

		// Track missing chapters to insert
		missingNat := make(map[int16]struct{})
		missingState := make(map[stPair]struct{})
		missingLga := make(map[lgaPair]struct{})
		missingWard := make(map[wardPair]struct{})

		// Identify missing chapters across users in the batch
		for _, u := range users {
			if u.PartyID == nil || *u.PartyID <= 0 {
				continue
			}
			pID := *u.PartyID

			// National chapter
			if _, ok := nationalChapters[pID]; !ok {
				missingNat[pID] = struct{}{}
			}

			// State chapter
			if u.CurrentState > 0 {
				stKey := fmt.Sprintf("%d:%d", pID, u.CurrentState)
				if _, ok := stateChapters[stKey]; !ok {
					missingState[stPair{pid: pID, sid: u.CurrentState}] = struct{}{}
				}
			}

			// LGA chapter
			if u.CurrentLga != nil && *u.CurrentLga > 0 {
				lgaKey := fmt.Sprintf("%d:%d", pID, *u.CurrentLga)
				if _, ok := lgaChapters[lgaKey]; !ok {
					missingLga[lgaPair{pid: pID, lid: *u.CurrentLga}] = struct{}{}
				}
			}

			// Ward chapter
			if u.CurrentWard != nil && *u.CurrentWard > 0 {
				wardKey := fmt.Sprintf("%d:%d", pID, *u.CurrentWard)
				if _, ok := wardChapters[wardKey]; !ok {
					missingWard[wardPair{pid: pID, wid: *u.CurrentWard}] = struct{}{}
				}
			}
		}

		if len(missingNat) > 0 || len(missingState) > 0 || len(missingLga) > 0 || len(missingWard) > 0 {
			chapTx, err := s.pool.Begin(ctx)
			if err == nil {
				chapBatch := &pgx.Batch{}

				// Queue missing national chapters
				for pID := range missingNat {
					chapBatch.Queue(`
						INSERT INTO party_chapters (party_id, chapter_type, country_id)
						VALUES ($1, 'national', $2)
						ON CONFLICT (party_id, country_id) WHERE chapter_type = 'national'
						DO UPDATE SET party_id = EXCLUDED.party_id
						RETURNING id, party_id
					`, pID, constants.NigeriaCountryID)
				}

				// Queue missing state chapters
				for pair := range missingState {
					chapBatch.Queue(`
						INSERT INTO party_chapters (party_id, chapter_type, state_id)
						VALUES ($1, 'state', $2)
						ON CONFLICT (party_id, state_id) WHERE chapter_type = 'state'
						DO UPDATE SET party_id = EXCLUDED.party_id
						RETURNING id, party_id, state_id
					`, pair.pid, pair.sid)
				}

				// Queue missing LGA chapters
				for pair := range missingLga {
					chapBatch.Queue(`
						INSERT INTO party_chapters (party_id, chapter_type, state_id, lga_id)
						SELECT $1, 'lga', l.state_id, l.id
						FROM lgas l WHERE l.id = $2
						ON CONFLICT (party_id, lga_id) WHERE chapter_type = 'lga'
						DO UPDATE SET party_id = EXCLUDED.party_id
						RETURNING id, party_id, lga_id
					`, pair.pid, pair.lid)
				}

				// Queue missing ward chapters
				for pair := range missingWard {
					chapBatch.Queue(`
						INSERT INTO party_chapters (party_id, chapter_type, state_id, lga_id, ward_id)
						SELECT $1, 'ward', w.state_id, w.lga_id, w.id
						FROM wards w WHERE w.id = $2
						ON CONFLICT (party_id, ward_id) WHERE chapter_type = 'ward'
						DO UPDATE SET party_id = EXCLUDED.party_id
						RETURNING id, party_id, ward_id
					`, pair.pid, pair.wid)
				}

				// Execute batch and update in-memory chapter caches
				br := chapTx.SendBatch(ctx, chapBatch)
				for range missingNat {
					var id int32
					var pid int16
					if err := br.QueryRow().Scan(&id, &pid); err == nil {
						nationalChapters[pid] = id
					}
				}
				for range missingState {
					var id int32
					var pid int16
					var sid int16
					if err := br.QueryRow().Scan(&id, &pid, &sid); err == nil {
						stateChapters[fmt.Sprintf("%d:%d", pid, sid)] = id
					}
				}
				for range missingLga {
					var id int32
					var pid int16
					var lid int32
					if err := br.QueryRow().Scan(&id, &pid, &lid); err == nil {
						lgaChapters[fmt.Sprintf("%d:%d", pid, lid)] = id
					}
				}
				for range missingWard {
					var id int32
					var pid int16
					var wid int32
					if err := br.QueryRow().Scan(&id, &pid, &wid); err == nil {
						wardChapters[fmt.Sprintf("%d:%d", pid, wid)] = id
					}
				}
				_ = br.Close()
				_ = chapTx.Commit(ctx)
			}
		}
	}

	// preparedUser holds validated and pre-parsed fields (DOB, normalized phone numbers)
	// paired with the raw request. This avoids re-parsing/re-validating across multiple batch
	// stages and ensures invalid data fails fast before database transactions are opened.
	type preparedUser struct {
		user           SeedUserRequest
		dob            time.Time
		formattedPhone string
		phoneCode      string
		rawPhoneInput  string
	}

	// 3. Process in chunks of 500 records per transaction
	const batchSize = 500
	totalInserted := 0
	for i := 0; i < len(users); i += batchSize {
		end := i + batchSize
		if end > len(users) {
			end = len(users)
		}
		chunkRaw := users[i:end]

		// Prepare user data for this chunk
		chunk := make([]preparedUser, 0, len(chunkRaw))
		for _, u := range chunkRaw {
			dob, err := time.Parse(time.DateOnly, u.DateOfBirth)
			if err != nil {
				return "", fmt.Errorf("invalid dob format for user %s: %w", u.Email, err)
			}

			var formattedPhone, rawPhoneInput, phoneCode string
			if u.Phone != nil && *u.Phone != "" {
				rawPhoneInput = *u.Phone
				c, exists := countryCache[u.CurrentCountry]
				if !exists {
					fetched, err := s.bodiesService.CheckCountry(ctx, u.CurrentCountry)
					if err != nil {
						return "", fmt.Errorf("failed to fetch country for user %s: %w", u.Email, err)
					}
					countryCache[u.CurrentCountry] = fetched
					c = fetched
				}
				phoneCode = c.Phonecode
				fp, err := utils.ValidatePhoneForCountry(rawPhoneInput, c.Iso2)
				if err != nil {
					return "", fmt.Errorf("invalid phone for user %s: %w", u.Email, err)
				}
				formattedPhone = fp
			}

			chunk = append(chunk, preparedUser{
				user:           u,
				dob:            dob,
				formattedPhone: formattedPhone,
				phoneCode:      phoneCode,
				rawPhoneInput:  rawPhoneInput,
			})
		}

		// Begin transaction for chunk
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			return "", fmt.Errorf("failed to begin batch transaction: %w", err)
		}

		// Stage A: Primary batch - bulk insert into users table returning ID
		userBatch := &pgx.Batch{}
		for _, prepUser := range chunk {
			u := prepUser.user
			hashed := passwordHashes[u.Password]

			var usernameVal pgtype.Text
			if u.Username != nil {
				usernameVal = utils.PgTextFromString(strings.ToLower(strings.TrimSpace(*u.Username)))
			}
			middleNameVal := utils.PgTextFromPtr(u.MiddleName)
			phoneVal := utils.PgTextFromString(prepUser.formattedPhone)

			accountStatus := u.AccountStatus
			if accountStatus == "" {
				accountStatus = "active"
			}

			var partyIDVal pgtype.Int2
			if u.PartyID != nil && *u.PartyID > 0 {
				partyIDVal = utils.PgInt2FromPtrNullable(u.PartyID)
			}
			hasVerifications := u.VerificationTypeID != nil || len(u.VerificationTypeIDs) > 0
			isVerifiedVal := (u.IsVerified && hasVerifications) || u.IsPolitician

			userBatch.Queue(`
				INSERT INTO users (
					email, avatar, phone, username, password_hash, last_name, first_name, middle_name,
					gender, date_of_birth, current_country, current_state, current_city, current_lga,
					current_ward, polling_unit_id,
					state_of_origin, account_status, party_id, is_politician, is_verified
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
				ON CONFLICT (email) DO NOTHING
				RETURNING id
			`,
				strings.ToLower(strings.TrimSpace(u.Email)),
				u.Avatar,
				phoneVal,
				usernameVal,
				hashed,
				u.LastName,
				u.FirstName,
				middleNameVal,
				u.Gender,
				prepUser.dob,
				u.CurrentCountry,
				u.CurrentState,
				u.CurrentCity,
				u.CurrentLga,
				u.CurrentWard,
				u.PollingUnitID,
				u.StateOfOrigin,
				accountStatus,
				partyIDVal,
				u.IsPolitician,
				isVerifiedVal,
			)
		}

		userBatchResults := tx.SendBatch(ctx, userBatch)
		type insertedUserMeta struct {
			id             int64
			user           SeedUserRequest
			formattedPhone string
			phoneCode      string
			rawPhoneInput  string
		}
		var inserted []insertedUserMeta

		// Read back generated IDs from the primary batch
		// and collect metadata for newly inserted users (skipping any existing email conflicts).
		for _, prepUser := range chunk {
			var newID int64
			err := userBatchResults.QueryRow().Scan(&newID)
			if err != nil {
				if err == pgx.ErrNoRows {
					// User already existed via email ON CONFLICT DO NOTHING, skip
					continue
				}
				userBatchResults.Close()
				_ = tx.Rollback(ctx)
				return "", fmt.Errorf("failed inserting user %s: %w", prepUser.user.Email, err)
			}
			inserted = append(inserted, insertedUserMeta{
				id:             newID,
				user:           prepUser.user,
				formattedPhone: prepUser.formattedPhone,
				phoneCode:      prepUser.phoneCode,
				rawPhoneInput:  prepUser.rawPhoneInput,
			})
		}
		if err := userBatchResults.Close(); err != nil {
			_ = tx.Rollback(ctx)
			return "", fmt.Errorf("failed closing user batch: %w", err)
		}

		// Stage B: Secondary batch for related tables
		if len(inserted) > 0 {
			secBatch := &pgx.Batch{}
			for _, insertedUser := range inserted {
				// 1. Insert phone number (if formattedPhone is present)
				if insertedUser.formattedPhone != "" {
					secBatch.Queue(`
						INSERT INTO users_phone_numbers (user_id, phone, phonecode, raw_input, on_whatsapp, is_default)
						VALUES ($1, $2, $3, $4, false, true)
						ON CONFLICT (phone) DO NOTHING
					`, insertedUser.id, insertedUser.formattedPhone, insertedUser.phoneCode, insertedUser.rawPhoneInput)
				}

				// 2. Verification badges (supports multiple verification IDs)
				verTypeIDs := make(map[int16]struct{})
				if insertedUser.user.IsVerified {
					for _, vid := range insertedUser.user.VerificationTypeIDs {
						if vid > 0 {
							verTypeIDs[vid] = struct{}{}
						}
					}
					if insertedUser.user.VerificationTypeID != nil && *insertedUser.user.VerificationTypeID > 0 {
						verTypeIDs[*insertedUser.user.VerificationTypeID] = struct{}{}
					}
				}
				if insertedUser.user.IsPolitician {
					// Politician badge (verification_type_id = 4)
					verTypeIDs[4] = struct{}{}
				}

				for vid := range verTypeIDs {
					secBatch.Queue(`
						INSERT INTO pages_verified (page_type, page_id, verification_type_id)
						VALUES ($1, $2, $3)
						ON CONFLICT (page_type, page_id, verification_type_id)
						DO UPDATE SET verified_at = CURRENT_TIMESTAMP
					`, db.PageTypeUser, insertedUser.id, vid)
				}

				// 3. Multi-tier Party Membership Enrollment down to Ward level
				if insertedUser.user.PartyID != nil && *insertedUser.user.PartyID > 0 {
					pID := *insertedUser.user.PartyID

					// 3a. National Chapter
					if natID := nationalChapters[pID]; natID > 0 {
						secBatch.Queue(`
							INSERT INTO party_membership (user_id, party_id, chapter_id, status)
							VALUES ($1, $2, $3, 'active')
							ON CONFLICT (user_id, party_id, chapter_id) DO NOTHING
						`, insertedUser.id, pID, natID)
						secBatch.Queue(`
							INSERT INTO party_follows (user_id, party_id, chapter_id)
							VALUES ($1, $2, $3)
							ON CONFLICT (user_id, party_id, chapter_id) DO NOTHING
						`, insertedUser.id, pID, natID)
					}

					// 3b. State Chapter
					if insertedUser.user.CurrentState > 0 {
						stKey := fmt.Sprintf("%d:%d", pID, insertedUser.user.CurrentState)
						if stID := stateChapters[stKey]; stID > 0 {
							secBatch.Queue(`
								INSERT INTO party_membership (user_id, party_id, chapter_id, status)
								VALUES ($1, $2, $3, 'active')
								ON CONFLICT (user_id, party_id, chapter_id) DO NOTHING
							`, insertedUser.id, pID, stID)
							secBatch.Queue(`
								INSERT INTO party_follows (user_id, party_id, chapter_id)
								VALUES ($1, $2, $3)
								ON CONFLICT (user_id, party_id, chapter_id) DO NOTHING
							`, insertedUser.id, pID, stID)
						}
					}

					// 3c. LGA Chapter
					if insertedUser.user.CurrentLga != nil && *insertedUser.user.CurrentLga > 0 {
						lgaKey := fmt.Sprintf("%d:%d", pID, *insertedUser.user.CurrentLga)
						if lgaCID := lgaChapters[lgaKey]; lgaCID > 0 {
							secBatch.Queue(`
								INSERT INTO party_membership (user_id, party_id, chapter_id, status)
								VALUES ($1, $2, $3, 'active')
								ON CONFLICT (user_id, party_id, chapter_id) DO NOTHING
							`, insertedUser.id, pID, lgaCID)
							secBatch.Queue(`
								INSERT INTO party_follows (user_id, party_id, chapter_id)
								VALUES ($1, $2, $3)
								ON CONFLICT (user_id, party_id, chapter_id) DO NOTHING
							`, insertedUser.id, pID, lgaCID)
						}
					}

					// 3d. Ward Chapter
					if insertedUser.user.CurrentWard != nil && *insertedUser.user.CurrentWard > 0 {
						wardKey := fmt.Sprintf("%d:%d", pID, *insertedUser.user.CurrentWard)
						if wardCID := wardChapters[wardKey]; wardCID > 0 {
							secBatch.Queue(`
								INSERT INTO party_membership (user_id, party_id, chapter_id, status)
								VALUES ($1, $2, $3, 'active')
								ON CONFLICT (user_id, party_id, chapter_id) DO NOTHING
							`, insertedUser.id, pID, wardCID)
							secBatch.Queue(`
								INSERT INTO party_follows (user_id, party_id, chapter_id)
								VALUES ($1, $2, $3)
								ON CONFLICT (user_id, party_id, chapter_id) DO NOTHING
							`, insertedUser.id, pID, wardCID)
						}
					}

					// 4. Party Position Assignment (if user has a leadership position)
					if insertedUser.user.Position != nil {
						pos := insertedUser.user.Position
						var targetChapterID int32
						var badgeID int16

						switch strings.ToLower(strings.TrimSpace(pos.Level)) {
						case "national":
							targetChapterID = nationalChapters[pID]
							badgeID = 12 // national_official_verified
						case "state":
							if insertedUser.user.CurrentState > 0 {
								stKey := fmt.Sprintf("%d:%d", pID, insertedUser.user.CurrentState)
								targetChapterID = stateChapters[stKey]
							}
							badgeID = 14 // state_official_verified
						case "lga":
							if insertedUser.user.CurrentLga != nil && *insertedUser.user.CurrentLga > 0 {
								lgaKey := fmt.Sprintf("%d:%d", pID, *insertedUser.user.CurrentLga)
								targetChapterID = lgaChapters[lgaKey]
							}
							badgeID = 15 // lga_official_verified
						}

						if targetChapterID > 0 && pos.PositionID > 0 {
							secBatch.Queue(`
								INSERT INTO party_position_assignments (
									party_id, chapter_id, position_id, user_id, appointment_type, status, tenure_start
								) VALUES ($1, $2, $3, $4, 'substantive', 'active', CURRENT_DATE)
								ON CONFLICT (chapter_id, position_id, user_id) WHERE status = 'active' DO NOTHING
							`, pID, targetChapterID, pos.PositionID, insertedUser.id)

							if badgeID > 0 {
								secBatch.Queue(`
									INSERT INTO pages_verified (page_type, page_id, verification_type_id)
									VALUES ('user', $1, $2)
									ON CONFLICT (page_type, page_id, verification_type_id)
									DO UPDATE SET verified_at = CURRENT_TIMESTAMP
								`, insertedUser.id, badgeID)
							}
						}
					}
				}
			}

			// Send the secondary batch pipeline to Postgres
			secBatchResults := tx.SendBatch(ctx, secBatch)

			// Drain and check execution status for each queued statement
			for j := 0; j < secBatch.Len(); j++ {
				if _, err := secBatchResults.Exec(); err != nil {
					secBatchResults.Close()
					_ = tx.Rollback(ctx)
					return "", fmt.Errorf("failed executing secondary batch: %w", err)
				}
			}

			// Ensure the batch reader is closed and the connection pipeline is cleanly reset
			if err := secBatchResults.Close(); err != nil {
				_ = tx.Rollback(ctx)
				return "", fmt.Errorf("failed closing secondary batch: %w", err)
			}
		}

		// Commit transaction for this chunk of records
		if err := tx.Commit(ctx); err != nil {
			return "", fmt.Errorf("failed to commit batch transaction: %w", err)
		}

		totalInserted += len(inserted)
	}

	return fmt.Sprintf("Users seeded successfully (%d created)", totalInserted), nil
}

// SeedAdmins assigns system-wide admin roles, as well as party admin and super party admin roles to existing users.
// For party roles, it first joins the user to the specified party.
// All role assignments are processed concurrently.
func (s *SeedService) SeedAdmins(ctx context.Context, req SeedAdminsRequest) (string, error) {
	eg, ctx := errgroup.WithContext(ctx)
	eg.SetLimit(25)

	// system admin who assigns
	systemAdminID := int64(1)

	// Process super admins
	for _, superAdminID := range req.SuperAdmins {
		eg.Go(func() error {
			// get the fake id for the user
			fakeIDData, err := s.queries.GetFakeIDByUserID(ctx, superAdminID)
			if err != nil {
				return fmt.Errorf("failed to fetch fake ID for super admin %d: %w", superAdminID, err)
			}
			fakeID := fakeIDData.Int64

			// assign super_admin role
			err = s.usersService.AssignUserRole(ctx, superAdminID, fakeID, "super_admin", systemAdminID)
			if err != nil {
				return fmt.Errorf("failed to assign super_admin role to user %d: %w", superAdminID, err)
			}
			fmt.Println("assigned super_admin to id", superAdminID)
			return nil
		})
	}

	// Process system admins
	for _, adminID := range req.Admins {
		eg.Go(func() error {
			// get the fake id for the user
			fakeIDData, err := s.queries.GetFakeIDByUserID(ctx, adminID)
			if err != nil {
				return fmt.Errorf("failed to fetch fake ID for user %d: %w", adminID, err)
			}
			fakeID := fakeIDData.Int64

			// assign admin role
			err = s.usersService.AssignUserRole(ctx, adminID, fakeID, "admin", systemAdminID)
			if err != nil {
				return fmt.Errorf("failed to assign admin role to user %d: %w", adminID, err)
			}
			fmt.Println("assigned admin to id", adminID)
			return nil
		})
	}

	// Process party admins
	for _, partyMap := range req.Parties {
		for _, partyData := range partyMap {
			partyID := partyData.ID

			// Process party_admin
			for _, pAdminID := range partyData.PartyAdmin {
				eg.Go(func() error {
					// get the fake id for the user
					fakeIDData, err := s.queries.GetFakeIDByUserID(ctx, pAdminID)
					if err != nil {
						return fmt.Errorf("failed to fetch fake ID for party admin %d: %w", pAdminID, err)
					}
					fakeID := fakeIDData.Int64

					// Check user details: if user is affiliated with a different party, leave it first
					user, err := s.usersService.GetUserByFakeID(ctx, fakeID)
					if err == nil && user.PartyID.Valid && user.PartyID.Int16 > 0 && user.PartyID.Int16 != partyID {
						_ = s.partiesService.LeaveParty(ctx, user.PartyID.Int16, 0, pAdminID, fakeID)
					}

					// join party
					err = s.partiesService.JoinParty(ctx, partiesservice.JoinPartyParams{
						PartyID: partyID, ChapterType: "national", UserID: pAdminID, UserFID: fakeID,
					})
					if err != nil {
						return fmt.Errorf("failed to join party for user %d: %w", pAdminID, err)
					}

					// assign role
					err = s.usersService.AssignUserRole(ctx, pAdminID, fakeID, "party_admin", systemAdminID)
					if err != nil {
						return fmt.Errorf("failed to assign party_admin role to user %d: %w", pAdminID, err)
					}
					fmt.Println("assigned party_admin to id", pAdminID)
					return nil
				})
			}

			// Process super_party_admin
			for _, spAdminID := range partyData.SuperPartyAdmin {
				eg.Go(func() error {
					// get the fake id for the user
					fakeIDData, err := s.queries.GetFakeIDByUserID(ctx, spAdminID)
					if err != nil {
						return fmt.Errorf("failed to fetch fake ID for super party admin %d: %w", spAdminID, err)
					}
					fakeID := fakeIDData.Int64

					// Check user details: if user is affiliated with a different party, leave it first
					user, err := s.usersService.GetUserByFakeID(ctx, fakeID)
					if err == nil && user.PartyID.Valid && user.PartyID.Int16 > 0 && user.PartyID.Int16 != partyID {
						_ = s.partiesService.LeaveParty(ctx, user.PartyID.Int16, 0, spAdminID, fakeID)
					}

					// join party
					err = s.partiesService.JoinParty(ctx, partiesservice.JoinPartyParams{
						PartyID: partyID, ChapterType: "national", UserID: spAdminID, UserFID: fakeID,
					})
					if err != nil {
						return fmt.Errorf("failed to join party for user %d: %w", spAdminID, err)
					}

					// assign super_party_admin role
					err = s.usersService.AssignUserRole(ctx, spAdminID, fakeID, "super_party_admin", systemAdminID)
					if err != nil {
						return fmt.Errorf("failed to assign super_party_admin role to user %d: %w", spAdminID, err)
					}
					fmt.Println("assigned super_party_admin to id", spAdminID)
					return nil
				})
			}
		}
	}

	// wait for all goroutines to finish
	if err := eg.Wait(); err != nil {
		return "", err
	}

	return "Admins seeded successfully", nil
}

// FlushRedis removes all application cache keys matching the defined Redis prefixes in db.AllRedisPrefixes.
// It safely scans keys in batches and deletes them using Redis pipelines for optimal performance without blocking the Redis server.
func (s *SeedService) FlushRedis(ctx context.Context) (string, error) {
	var totalDeleted int64

	// 1. Loop through every key prefix defined in db.AllRedisPrefixes (e.g. "user:info:", "register:email_otp:", "countries:all")
	for _, prefix := range db.AllRedisPrefixes {
		// 2. Build the matching pattern for Redis:
		// If the prefix ends with a colon (e.g. "user:info:"), add a wildcard "*" -> "user:info:*" to match all user keys.
		// If it's an exact key name (e.g. "countries:all"), match that exact key.
		pattern := prefix
		if strings.HasSuffix(prefix, ":") {
			pattern = prefix + "*"
		}

		var keys []string

		// 3. Use SCAN instead of KEYS:
		// Redis KEYS command blocks the entire Redis server until complete.
		// SCAN uses a non-blocking cursor, retrieving keys in chunks of 500 without locking Redis.
		iter := s.rdb.Scan(ctx, 0, pattern, 500).Iterator()

		for iter.Next(ctx) {
			keys = append(keys, iter.Val())

			// 4. Batch Deletion with Pipeline:
			// Once we accumulate 500 keys in memory, send a single batch (Pipeline) to Redis.
			// Pipeline queues up all DEL commands and sends them in 1 network round-trip instead of 500 separate network requests.
			if len(keys) >= 500 {
				pipe := s.rdb.Pipeline()
				for _, k := range keys {
					pipe.Del(ctx, k)
				}
				cmds, err := pipe.Exec(ctx)
				if err != nil && err != redis.Nil {
					return "", fmt.Errorf("failed to delete keys for pattern %s: %w", pattern, err)
				}
				totalDeleted += int64(len(cmds))
				keys = keys[:0] // reset slice for next batch while preserving allocated memory
			}
		}

		// Check if there was an error during scanning
		if err := iter.Err(); err != nil {
			return "", fmt.Errorf("failed scanning pattern %s: %w", pattern, err)
		}

		// 5. Delete any remaining leftover keys in the current prefix batch (e.g., if there were 42 keys left)
		if len(keys) > 0 {
			pipe := s.rdb.Pipeline()
			for _, k := range keys {
				pipe.Del(ctx, k)
			}
			cmds, err := pipe.Exec(ctx)
			if err != nil && err != redis.Nil {
				return "", fmt.Errorf("failed to delete remaining keys for pattern %s: %w", pattern, err)
			}
			totalDeleted += int64(len(cmds))
		}
	}

	return fmt.Sprintf("Redis cache cleared successfully (%d keys deleted)", totalDeleted), nil
}

// SeedElectionGroups inserts or updates election groups from seed requests.
// It is idempotent (ON CONFLICT on name), invalidates Redis election group caches,
// and enqueues background tasks to seed the geographic stats skeleton.
func (s *SeedService) SeedElectionGroups(ctx context.Context, groups []SeedElectionGroupRequest) ([]queries.ElectionGroup, error) {
	if len(groups) == 0 {
		return nil, nil
	}

	var results []queries.ElectionGroup

	for _, g := range groups {
		name := strings.TrimSpace(g.Name)
		if name == "" {
			return nil, fmt.Errorf("election group name cannot be empty")
		}

		// Parse date (YYYY-MM-DD or RFC3339)
		rawDate := strings.TrimSpace(g.ElectionDate)
		electionDate, err := time.Parse("2006-01-02", rawDate)
		if err != nil {
			electionDate, err = time.Parse(time.RFC3339, rawDate)
			if err != nil {
				return nil, fmt.Errorf("invalid election_date %q for group %q: %w (expected YYYY-MM-DD)", rawDate, name, err)
			}
		}

		// Check if an active election group already exists on this election date
		var eg queries.ElectionGroup
		err = s.pool.QueryRow(ctx, `
			SELECT id, fake_id, name, election_date, active, created_at, updated_at
			FROM election_groups
			WHERE election_date = $1 AND active = true
			ORDER BY id ASC
			LIMIT 1
		`, utils.PgDateFromTime(electionDate)).Scan(
			&eg.ID,
			&eg.FakeID,
			&eg.Name,
			&eg.ElectionDate,
			&eg.Active,
			&eg.CreatedAt,
			&eg.UpdatedAt,
		)
		if err == nil {
			// Reuse existing active group on this date without creating a new one
			results = append(results, eg)
			continue
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("failed checking active election group for date %s: %w", rawDate, err)
		}

		// No active group exists on this date, create a new one
		err = s.pool.QueryRow(ctx, `
			INSERT INTO election_groups (name, election_date)
			VALUES ($1, $2)
			ON CONFLICT (name) DO UPDATE
			SET election_date = EXCLUDED.election_date,
			    active = true,
			    updated_at = NOW()
			RETURNING id, fake_id, name, election_date, active, created_at, updated_at
		`, name, utils.PgDateFromTime(electionDate)).Scan(
			&eg.ID,
			&eg.FakeID,
			&eg.Name,
			&eg.ElectionDate,
			&eg.Active,
			&eg.CreatedAt,
			&eg.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create election group %q: %w", name, err)
		}

		// Invalidate Redis caches
		if s.rdb != nil {
			s.rdb.Del(ctx, db.RedisElectionGroupsAll, db.RedisElectionGroupsActive)
			s.rdb.Del(ctx, fmt.Sprintf("%s%d", db.RedisElectionGroupByID, eg.ID))
		}

		results = append(results, eg)
	}

	return results, nil
}

// SetElectionGroupDateToToday updates the election_date for an election group and all of its
// associated child elections to today in Lagos calendar time, and flushes related Redis caches.
func (s *SeedService) SetElectionGroupDateToToday(ctx context.Context, electionGroupID int32, dateStr string) (*SetElectionGroupTodayResponse, error) {
	if electionGroupID <= 0 {
		return nil, fmt.Errorf("invalid election_group_id: %d (must be greater than 0)", electionGroupID)
	}

	targetDate := utils.LagosDate(time.Now())
	if dateStr != "" {
		parsed, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return nil, fmt.Errorf("invalid date %q (expected YYYY-MM-DD): %w", dateStr, err)
		}
		targetDate = parsed
	}
	todayPg := utils.PgDateFromTime(targetDate)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Fetch target election group
	var eg queries.ElectionGroup
	err = tx.QueryRow(ctx, `
		SELECT id, fake_id, name, election_date, active, created_at, updated_at
		FROM election_groups
		WHERE id = $1
	`, electionGroupID).Scan(
		&eg.ID,
		&eg.FakeID,
		&eg.Name,
		&eg.ElectionDate,
		&eg.Active,
		&eg.CreatedAt,
		&eg.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("election group with ID %d not found", electionGroupID)
		}
		return nil, fmt.Errorf("failed to fetch election group: %w", err)
	}

	// Update election group scheduled date
	_, err = tx.Exec(ctx, `
		UPDATE election_groups
		SET election_date = $1, updated_at = NOW()
		WHERE id = $2
	`, todayPg, electionGroupID)
	if err != nil {
		return nil, fmt.Errorf("failed to update election group date: %w", err)
	}

	// Fetch child election IDs for cache invalidation
	var electionIDs []int32
	rows, err := tx.Query(ctx, `SELECT id FROM elections WHERE election_group_id = $1`, electionGroupID)
	if err == nil {
		for rows.Next() {
			var electionID int32
			if err := rows.Scan(&electionID); err == nil {
				electionIDs = append(electionIDs, electionID)
			}
		}
		rows.Close()
	}

	// Cascade update to all child elections
	tag, err := tx.Exec(ctx, `
		UPDATE elections
		SET election_date = $1, updated_at = NOW()
		WHERE election_group_id = $2
	`, todayPg, electionGroupID)
	if err != nil {
		return nil, fmt.Errorf("failed to update child elections: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Invalidate Redis caches
	if s.rdb != nil {
		keysToDel := []string{
			db.RedisElectionGroupsAll,
			db.RedisElectionGroupsActive,
			fmt.Sprintf("%s%d", db.RedisElectionGroupByID, electionGroupID),
			fmt.Sprintf("%s%d", db.RedisElectionGroupInstances, electionGroupID),
			fmt.Sprintf("%s%d", db.RedisElectionGroupByFakeID, eg.FakeID.Int64),
		}

		for _, electionID := range electionIDs {
			keysToDel = append(keysToDel,
				fmt.Sprintf("%s%d", db.RedisElectionByID, electionID),
				fmt.Sprintf("%s%d", db.RedisElectionCandidates, electionID),
			)
		}
		_ = s.rdb.Del(ctx, keysToDel...).Err()
	}

	return &SetElectionGroupTodayResponse{
		ElectionGroupID:       eg.ID,
		ElectionGroupName:     eg.Name,
		PreviousElectionDate:  eg.ElectionDate.Time.Format("2006-01-02"),
		NewElectionDate:       targetDate.Format("2006-01-02"),
		UpdatedElectionsCount: tag.RowsAffected(),
	}, nil
}

// SeedElectionInstances creates election instances across offices and scopes idempotently and concurrently using goroutines.
func (s *SeedService) SeedElectionInstances(ctx context.Context, instances []SeedElectionInstanceRequest) (string, error) {
	if len(instances) == 0 {
		return "No election instances provided", nil
	}

	g, gCtx := errgroup.WithContext(ctx)
	var totalCreated atomic.Int64

	for _, item := range instances {
		g.Go(func() error {
			rawDate := strings.TrimSpace(item.ElectionDate)
			electionDate, err := time.Parse("2006-01-02", rawDate)
			if err != nil {
				electionDate, err = time.Parse(time.RFC3339, rawDate)
				if err != nil {
					return fmt.Errorf("invalid election_date %q for office %d: %w (expected YYYY-MM-DD)", rawDate, item.OfficeID, err)
				}
			}

			// Find the active election group for this election date
			var electionGroupID int32
			err = s.pool.QueryRow(gCtx, `
				SELECT id
				FROM election_groups
				WHERE election_date = $1 AND active = true
				ORDER BY id ASC
				LIMIT 1
			`, utils.PgDateFromTime(electionDate)).Scan(&electionGroupID)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return fmt.Errorf("no active election group found for election date %s (office ID %d)", rawDate, item.OfficeID)
				}
				return fmt.Errorf("failed checking active election group for date %s: %w", rawDate, err)
			}

			scope := strings.ToLower(strings.TrimSpace(item.Scope))
			switch scope {
			case "nationwide":
				var exists bool
				err := s.pool.QueryRow(gCtx, `
					SELECT EXISTS (
						SELECT 1 FROM elections
						WHERE election_group_id = $1 AND office_id = $2 AND scope = 'nationwide'
					)
				`, electionGroupID, item.OfficeID).Scan(&exists)
				if err != nil {
					return fmt.Errorf("failed checking existing nationwide election: %w", err)
				}
				if !exists {
					if _, err := s.electionsService.CreateNationwideElection(gCtx, item.OfficeID, electionGroupID); err != nil {
						return fmt.Errorf("failed creating nationwide election for office %d: %w", item.OfficeID, err)
					}
					totalCreated.Add(1)
				}

			case "state":
				rows, err := s.pool.Query(gCtx, `
					SELECT state_id FROM elections
					WHERE election_group_id = $1 AND office_id = $2 AND state_id IS NOT NULL
				`, electionGroupID, item.OfficeID)
				if err != nil {
					return fmt.Errorf("failed querying existing state elections: %w", err)
				}
				existing := make(map[int16]bool)
				for rows.Next() {
					var sid int16
					if err := rows.Scan(&sid); err == nil {
						existing[sid] = true
					}
				}
				rows.Close()

				var missing []int16
				for _, sid := range item.StateIDs {
					if !existing[sid] {
						missing = append(missing, sid)
					}
				}
				if len(missing) > 0 {
					count, err := s.electionsService.CreateStateElection(gCtx, item.OfficeID, electionGroupID, missing)
					if err != nil {
						return fmt.Errorf("failed creating state elections for office %d: %w", item.OfficeID, err)
					}
					totalCreated.Add(int64(count))
				}

			case "senatorial-district":
				rows, err := s.pool.Query(gCtx, `
					SELECT senatorial_district_id FROM elections
					WHERE election_group_id = $1 AND office_id = $2 AND senatorial_district_id IS NOT NULL
				`, electionGroupID, item.OfficeID)
				if err != nil {
					return fmt.Errorf("failed querying existing senatorial district elections: %w", err)
				}
				existing := make(map[int32]bool)
				for rows.Next() {
					var did int32
					if err := rows.Scan(&did); err == nil {
						existing[did] = true
					}
				}
				rows.Close()

				var missing []int32
				for _, did := range item.SenatorialDistrictIDs {
					if !existing[did] {
						missing = append(missing, did)
					}
				}
				if len(missing) > 0 {
					count, err := s.electionsService.CreateSenatorialDistrictElection(gCtx, item.OfficeID, electionGroupID, missing)
					if err != nil {
						return fmt.Errorf("failed creating senatorial district elections for office %d: %w", item.OfficeID, err)
					}
					totalCreated.Add(int64(count))
				}

			case "federal-constituency":
				rows, err := s.pool.Query(gCtx, `
					SELECT federal_constituency_id FROM elections
					WHERE election_group_id = $1 AND office_id = $2 AND federal_constituency_id IS NOT NULL
				`, electionGroupID, item.OfficeID)
				if err != nil {
					return fmt.Errorf("failed querying existing federal constituency elections: %w", err)
				}
				existing := make(map[int32]bool)
				for rows.Next() {
					var federalConstituencyID int32
					if err := rows.Scan(&federalConstituencyID); err == nil {
						existing[federalConstituencyID] = true
					}
				}
				rows.Close()

				var missing []int32
				for _, federalConstituencyID := range item.FederalConstituencyIDs {
					if !existing[federalConstituencyID] {
						missing = append(missing, federalConstituencyID)
					}
				}
				if len(missing) > 0 {
					count, err := s.electionsService.CreateFederalConstituencyElection(gCtx, item.OfficeID, electionGroupID, missing)
					if err != nil {
						return fmt.Errorf("failed creating federal constituency elections for office %d: %w", item.OfficeID, err)
					}
					totalCreated.Add(int64(count))
				}

			case "state-constituency":
				rows, err := s.pool.Query(gCtx, `
					SELECT state_constituency_id FROM elections
					WHERE election_group_id = $1 AND office_id = $2 AND state_constituency_id IS NOT NULL
				`, electionGroupID, item.OfficeID)
				if err != nil {
					return fmt.Errorf("failed querying existing state constituency elections: %w", err)
				}
				existing := make(map[int32]bool)
				for rows.Next() {
					var stateConstituencyID int32
					if err := rows.Scan(&stateConstituencyID); err == nil {
						existing[stateConstituencyID] = true
					}
				}
				rows.Close()

				var missing []int32
				for _, stateConstituencyID := range item.StateConstituencyIDs {
					if !existing[stateConstituencyID] {
						missing = append(missing, stateConstituencyID)
					}
				}
				if len(missing) > 0 {
					count, err := s.electionsService.CreateStateConstituencyElection(gCtx, item.OfficeID, electionGroupID, missing)
					if err != nil {
						return fmt.Errorf("failed creating state constituency elections for office %d: %w", item.OfficeID, err)
					}
					totalCreated.Add(int64(count))
				}

			default:
				return fmt.Errorf("unsupported scope %q for office ID %d", item.Scope, item.OfficeID)
			}

			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return "", err
	}

	return fmt.Sprintf("Successfully seeded election instances (%d newly created)", totalCreated.Load()), nil
}

func (p *CandidateProfile) toSeedUserRequest() SeedUserRequest {
	verFIDs := []int16{4} // default to politician_verified (4)
	if len(p.VerificationTypeIDs) > 0 {
		verFIDs = p.VerificationTypeIDs
	} else if p.VerificationTypeID != nil && *p.VerificationTypeID > 0 {
		verFIDs = []int16{*p.VerificationTypeID}
	}

	var midName *string
	if p.MiddleName != nil && strings.TrimSpace(*p.MiddleName) != "" {
		trimmed := strings.TrimSpace(*p.MiddleName)
		midName = &trimmed
	}

	var phone *string
	if p.Phone != nil && strings.TrimSpace(*p.Phone) != "" {
		trimmed := strings.TrimSpace(*p.Phone)
		phone = &trimmed
	}

	var username *string
	if p.Username != nil && strings.TrimSpace(*p.Username) != "" {
		trimmed := strings.TrimSpace(*p.Username)
		username = &trimmed
	}

	var verFID *int16
	if len(verFIDs) > 0 {
		verFID = &verFIDs[0]
	}

	return SeedUserRequest{
		Num:                 p.Num,
		Email:               p.Email,
		Avatar:              p.Avatar,
		Phone:               phone,
		Username:            username,
		Password:            "password",
		LastName:            p.LastName,
		FirstName:           p.FirstName,
		MiddleName:          midName,
		Gender:              p.Gender,
		DateOfBirth:         p.DateOfBirth,
		CurrentCountry:      p.CurrentCountry,
		CurrentState:        p.CurrentState,
		CurrentLga:          p.CurrentLga,
		CurrentWard:         p.CurrentWard,
		CurrentCity:         p.CurrentCity,
		PollingUnitID:       p.PollingUnitID,
		StateOfOrigin:       p.StateOfOrigin,
		PartyID:             &p.PartyID,
		AccountStatus:       "placeholder",
		IsVerified:          true,
		VerificationTypeID:  verFID,
		VerificationTypeIDs: verFIDs,
		IsPolitician:        true,
	}
}

// resolveUserIDsByEmails looks up user IDs for all given emails in a single batch query.
func (s *SeedService) resolveUserIDsByEmails(ctx context.Context, emails []string) (map[string]int64, error) {
	if len(emails) == 0 {
		return make(map[string]int64), nil
	}

	cleanEmails := make([]string, 0, len(emails))
	seen := make(map[string]bool, len(emails))
	for _, em := range emails {
		cleaned := strings.ToLower(strings.TrimSpace(em))
		if cleaned != "" && !seen[cleaned] {
			seen[cleaned] = true
			cleanEmails = append(cleanEmails, cleaned)
		}
	}

	rows, err := s.pool.Query(ctx, `SELECT id, email FROM users WHERE email = ANY($1)`, cleanEmails)
	if err != nil {
		return nil, fmt.Errorf("failed fetching user IDs for candidates: %w", err)
	}
	defer rows.Close()

	userMap := make(map[string]int64, len(cleanEmails))
	for rows.Next() {
		var id int64
		var em string
		if err := rows.Scan(&id, &em); err == nil {
			userMap[strings.ToLower(em)] = id
		}
	}

	return userMap, nil
}

// batchInsertCandidateTickets performs batched upserts into election_candidates, deduplicating
// by (election_id, party_id) to avoid PostgreSQL ON CONFLICT row conflicts within the same statement.
func (s *SeedService) batchInsertCandidateTickets(ctx context.Context, tickets []candidateTicketMeta) (int, error) {
	if len(tickets) == 0 {
		return 0, nil
	}

	// Deduplicate by (electionID, partyID) to prevent "ON CONFLICT DO UPDATE cannot affect row a second time"
	ticketMap := make(map[string]candidateTicketMeta, len(tickets))
	for _, t := range tickets {
		key := fmt.Sprintf("%d:%d", t.electionID, t.partyID)
		ticketMap[key] = t
	}
	uniqueTickets := make([]candidateTicketMeta, 0, len(ticketMap))
	for _, t := range ticketMap {
		uniqueTickets = append(uniqueTickets, t)
	}

	const chunkSize = 500
	totalInserted := 0

	for i := 0; i < len(uniqueTickets); i += chunkSize {
		end := i + chunkSize
		if end > len(uniqueTickets) {
			end = len(uniqueTickets)
		}
		chunk := uniqueTickets[i:end]

		tx, err := s.pool.Begin(ctx)
		if err != nil {
			return totalInserted, fmt.Errorf("failed to begin transaction: %w", err)
		}

		batch := &pgx.Batch{}
		for _, t := range chunk {
			var rmVal pgtype.Int8
			if t.runningMateID != nil && *t.runningMateID > 0 {
				rmVal = pgtype.Int8{Int64: *t.runningMateID, Valid: true}
			}

			batch.Queue(`
				INSERT INTO election_candidates (
					election_id,
					election_group_id,
					candidate_id,
					running_mate_id,
					party_id
				)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (election_id, party_id) DO UPDATE SET
					candidate_id = EXCLUDED.candidate_id,
					running_mate_id = EXCLUDED.running_mate_id,
					updated_at = NOW()
			`, t.electionID, t.electionGroupID, t.candidateID, rmVal, t.partyID)
		}

		br := tx.SendBatch(ctx, batch)
		for range chunk {
			ct, err := br.Exec()
			if err != nil {
				br.Close()
				_ = tx.Rollback(ctx)
				return totalInserted, fmt.Errorf("failed inserting candidate ticket: %w", err)
			}
			totalInserted += int(ct.RowsAffected())
		}
		if err := br.Close(); err != nil {
			_ = tx.Rollback(ctx)
			return totalInserted, fmt.Errorf("failed closing batch results: %w", err)
		}

		if err := tx.Commit(ctx); err != nil {
			return totalInserted, fmt.Errorf("failed committing batch: %w", err)
		}
	}

	return totalInserted, nil
}

// SeedPresidentialCandidates seeds presidential candidate tickets (candidate + running mate) into elections.
func (s *SeedService) SeedPresidentialCandidates(ctx context.Context, items []PresidentialCandidateRequest) (string, error) {
	if len(items) == 0 {
		return "No presidential candidates provided", nil
	}

	// 1. Gather all user requests for candidates and running mates
	userRequests := make([]SeedUserRequest, 0, len(items)*2)
	emails := make([]string, 0, len(items)*2)

	for i := range items {
		ticket := &items[i]

		userRequests = append(userRequests, ticket.Candidate.toSeedUserRequest())
		emails = append(emails, ticket.Candidate.Email)

		if ticket.RunningMate != nil {
			userRequests = append(userRequests, ticket.RunningMate.toSeedUserRequest())
			emails = append(emails, ticket.RunningMate.Email)
		}
	}

	// 2. Create/upsert user accounts using existing optimized SeedUsers pipeline
	if _, err := s.SeedUsers(ctx, userRequests); err != nil {
		return "", fmt.Errorf("failed seeding candidate user accounts: %w", err)
	}

	// 3. Resolve user IDs from database
	userMap, err := s.resolveUserIDsByEmails(ctx, emails)
	if err != nil {
		return "", err
	}

	// 4. Fetch the nationwide presidential election instance
	var electionID, electionGroupID int32
	err = s.pool.QueryRow(ctx, `
		SELECT id, election_group_id
		FROM elections
		WHERE office_id = 1 AND scope = 'nationwide'
		ORDER BY id DESC
		LIMIT 1
	`).Scan(&electionID, &electionGroupID)
	if err != nil {
		return "", fmt.Errorf("nationwide presidential election not found (please seed election instances first): %w", err)
	}

	// 5. Construct candidate tickets
	tickets := make([]candidateTicketMeta, 0, len(items))
	for _, ticket := range items {
		candID, ok := userMap[strings.ToLower(ticket.Candidate.Email)]
		if !ok || candID <= 0 {
			return "", fmt.Errorf("user ID not found for candidate %s", ticket.Candidate.Email)
		}

		var rmID *int64
		if ticket.RunningMate != nil {
			if id, exists := userMap[strings.ToLower(ticket.RunningMate.Email)]; exists && id > 0 {
				rmID = &id
			}
		}

		tickets = append(tickets, candidateTicketMeta{
			electionID:      electionID,
			electionGroupID: electionGroupID,
			candidateID:     candID,
			runningMateID:   rmID,
			partyID:         ticket.PartyID,
		})
	}

	// 6. Batch insert tickets
	inserted, err := s.batchInsertCandidateTickets(ctx, tickets)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Successfully seeded presidential candidate tickets (%d tickets created/updated)", inserted), nil
}

// SeedGovernorshipCandidates seeds governorship candidate tickets (candidate + running mate) into state elections.
func (s *SeedService) SeedGovernorshipCandidates(ctx context.Context, items []GovernorshipCandidateRequest) (string, error) {
	if len(items) == 0 {
		return "No governorship candidates provided", nil
	}

	// 1. Gather all user requests for candidates and running mates
	userRequests := make([]SeedUserRequest, 0, len(items)*2)
	emails := make([]string, 0, len(items)*2)

	for i := range items {
		ticket := &items[i]

		userRequests = append(userRequests, ticket.Candidate.toSeedUserRequest())
		emails = append(emails, ticket.Candidate.Email)

		if ticket.RunningMate != nil {
			userRequests = append(userRequests, ticket.RunningMate.toSeedUserRequest())
			emails = append(emails, ticket.RunningMate.Email)
		}
	}

	// 2. Create/upsert user accounts
	if _, err := s.SeedUsers(ctx, userRequests); err != nil {
		return "", fmt.Errorf("failed seeding governorship candidate accounts: %w", err)
	}

	// 3. Resolve user IDs
	userMap, err := s.resolveUserIDsByEmails(ctx, emails)
	if err != nil {
		return "", err
	}

	// 4. Fetch state elections (office_id = 13)
	rows, err := s.pool.Query(ctx, `
		SELECT id, election_group_id, state_id
		FROM elections
		WHERE office_id = 13 AND scope = 'state' AND state_id IS NOT NULL
	`)
	if err != nil {
		return "", fmt.Errorf("failed fetching state elections: %w", err)
	}
	defer rows.Close()

	stateElectionMap := make(map[int16]electionTargetMeta)
	for rows.Next() {
		var electionID, electionGroupID int32
		var stateID int16
		if err := rows.Scan(&electionID, &electionGroupID, &stateID); err == nil {
			stateElectionMap[stateID] = electionTargetMeta{electionID: electionID, electionGroupID: electionGroupID}
		}
	}
	rows.Close()

	// 5. Construct candidate tickets
	tickets := make([]candidateTicketMeta, 0, len(items))
	for _, ticket := range items {
		target, ok := stateElectionMap[ticket.StateID]
		if !ok {
			return "", fmt.Errorf("state election not found for state_id %d (please seed election instances first)", ticket.StateID)
		}

		candID, ok := userMap[strings.ToLower(ticket.Candidate.Email)]
		if !ok || candID <= 0 {
			return "", fmt.Errorf("user ID not found for candidate %s", ticket.Candidate.Email)
		}

		var rmID *int64
		if ticket.RunningMate != nil {
			if id, exists := userMap[strings.ToLower(ticket.RunningMate.Email)]; exists && id > 0 {
				rmID = &id
			}
		}

		tickets = append(tickets, candidateTicketMeta{
			electionID:      target.electionID,
			electionGroupID: target.electionGroupID,
			candidateID:     candID,
			runningMateID:   rmID,
			partyID:         ticket.PartyID,
		})
	}

	// 6. Batch insert tickets
	inserted, err := s.batchInsertCandidateTickets(ctx, tickets)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Successfully seeded governorship candidate tickets (%d tickets created/updated)", inserted), nil
}

// SeedSenateCandidates seeds senatorial candidates into district elections.
func (s *SeedService) SeedSenateCandidates(ctx context.Context, items []SenateCandidateRequest) (string, error) {
	if len(items) == 0 {
		return "No senatorial candidates provided", nil
	}

	userRequests := make([]SeedUserRequest, 0, len(items))
	emails := make([]string, 0, len(items))

	for i := range items {
		userRequests = append(userRequests, items[i].toSeedUserRequest())
		emails = append(emails, items[i].Email)
	}

	if _, err := s.SeedUsers(ctx, userRequests); err != nil {
		return "", fmt.Errorf("failed seeding senatorial candidate accounts: %w", err)
	}

	userMap, err := s.resolveUserIDsByEmails(ctx, emails)
	if err != nil {
		return "", err
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, election_group_id, senatorial_district_id
		FROM elections
		WHERE office_id = 21 AND scope = 'senatorial-district' AND senatorial_district_id IS NOT NULL
	`)
	if err != nil {
		return "", fmt.Errorf("failed fetching senatorial district elections: %w", err)
	}
	defer rows.Close()

	districtElectionMap := make(map[int32]electionTargetMeta)
	for rows.Next() {
		var electionID, electionGroupID, districtID int32
		if err := rows.Scan(&electionID, &electionGroupID, &districtID); err == nil {
			districtElectionMap[districtID] = electionTargetMeta{electionID: electionID, electionGroupID: electionGroupID}
		}
	}
	rows.Close()

	tickets := make([]candidateTicketMeta, 0, len(items))
	for _, item := range items {
		target, ok := districtElectionMap[item.SenatorialDistrictID]
		if !ok {
			return "", fmt.Errorf("election not found for senatorial district %d", item.SenatorialDistrictID)
		}

		candID, ok := userMap[strings.ToLower(item.Email)]
		if !ok || candID <= 0 {
			return "", fmt.Errorf("user ID not found for candidate %s", item.Email)
		}

		tickets = append(tickets, candidateTicketMeta{
			electionID:      target.electionID,
			electionGroupID: target.electionGroupID,
			candidateID:     candID,
			runningMateID:   nil,
			partyID:         item.PartyID,
		})
	}

	inserted, err := s.batchInsertCandidateTickets(ctx, tickets)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Successfully seeded senatorial candidates (%d candidates created/updated)", inserted), nil
}

// SeedHouseOfRepsCandidates seeds federal constituency candidates into House of Representatives elections.
func (s *SeedService) SeedHouseOfRepsCandidates(ctx context.Context, items []HouseOfRepsCandidateRequest) (string, error) {
	if len(items) == 0 {
		return "No house of representatives candidates provided", nil
	}

	userRequests := make([]SeedUserRequest, 0, len(items))
	emails := make([]string, 0, len(items))

	for i := range items {
		userRequests = append(userRequests, items[i].toSeedUserRequest())
		emails = append(emails, items[i].Email)
	}

	if _, err := s.SeedUsers(ctx, userRequests); err != nil {
		return "", fmt.Errorf("failed seeding house of reps candidate accounts: %w", err)
	}

	userMap, err := s.resolveUserIDsByEmails(ctx, emails)
	if err != nil {
		return "", err
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, election_group_id, federal_constituency_id
		FROM elections
		WHERE office_id = 22 AND scope = 'federal-constituency' AND federal_constituency_id IS NOT NULL
	`)
	if err != nil {
		return "", fmt.Errorf("failed fetching federal constituency elections: %w", err)
	}
	defer rows.Close()

	fcElectionMap := make(map[int32]electionTargetMeta)
	for rows.Next() {
		var electionID, electionGroupID, federalConstituencyID int32
		if err := rows.Scan(&electionID, &electionGroupID, &federalConstituencyID); err == nil {
			fcElectionMap[federalConstituencyID] = electionTargetMeta{electionID: electionID, electionGroupID: electionGroupID}
		}
	}
	rows.Close()

	tickets := make([]candidateTicketMeta, 0, len(items))
	for _, item := range items {
		target, ok := fcElectionMap[item.FederalConstituencyID]
		if !ok {
			return "", fmt.Errorf("election not found for federal constituency %d", item.FederalConstituencyID)
		}

		candID, ok := userMap[strings.ToLower(item.Email)]
		if !ok || candID <= 0 {
			return "", fmt.Errorf("user ID not found for candidate %s", item.Email)
		}

		tickets = append(tickets, candidateTicketMeta{
			electionID:      target.electionID,
			electionGroupID: target.electionGroupID,
			candidateID:     candID,
			runningMateID:   nil,
			partyID:         item.PartyID,
		})
	}

	inserted, err := s.batchInsertCandidateTickets(ctx, tickets)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Successfully seeded house of representatives candidates (%d candidates created/updated)", inserted), nil
}

// SeedStateAssemblyCandidates seeds state constituency candidates into House of Assembly elections.
func (s *SeedService) SeedStateAssemblyCandidates(ctx context.Context, items []StateAssemblyCandidateRequest) (string, error) {
	if len(items) == 0 {
		return "No state assembly candidates provided", nil
	}

	// 1. Collect candidate user requests and emails
	userRequests := make([]SeedUserRequest, 0, len(items))
	emails := make([]string, 0, len(items))

	for i := range items {
		userRequests = append(userRequests, items[i].toSeedUserRequest())
		emails = append(emails, items[i].Email)
	}

	// 2. Create/upsert candidate user accounts
	if _, err := s.SeedUsers(ctx, userRequests); err != nil {
		return "", fmt.Errorf("failed seeding state assembly candidate accounts: %w", err)
	}

	// 3. Resolve database user IDs for candidates
	userMap, err := s.resolveUserIDsByEmails(ctx, emails)
	if err != nil {
		return "", err
	}

	// 4. Fetch elections mapped by state constituency ID
	rows, err := s.pool.Query(ctx, `
		SELECT id, election_group_id, state_constituency_id
		FROM elections
		WHERE office_id = 23 AND scope = 'state-constituency' AND state_constituency_id IS NOT NULL
	`)
	if err != nil {
		return "", fmt.Errorf("failed fetching state constituency elections: %w", err)
	}
	defer rows.Close()

	scElectionMap := make(map[int32]electionTargetMeta)
	for rows.Next() {
		var electionID, electionGroupID, stateConstituencyID int32
		if err := rows.Scan(&electionID, &electionGroupID, &stateConstituencyID); err == nil {
			scElectionMap[stateConstituencyID] = electionTargetMeta{electionID: electionID, electionGroupID: electionGroupID}
		}
	}
	rows.Close()

	// 5. Construct candidate tickets
	tickets := make([]candidateTicketMeta, 0, len(items))
	for _, item := range items {
		target, ok := scElectionMap[item.StateConstituencyID]
		if !ok {
			return "", fmt.Errorf("election not found for state constituency %d", item.StateConstituencyID)
		}

		candID, ok := userMap[strings.ToLower(item.Email)]
		if !ok || candID <= 0 {
			return "", fmt.Errorf("user ID not found for candidate %s", item.Email)
		}

		tickets = append(tickets, candidateTicketMeta{
			electionID:      target.electionID,
			electionGroupID: target.electionGroupID,
			candidateID:     candID,
			runningMateID:   nil,
			partyID:         item.PartyID,
		})
	}

	// 6. Batch insert tickets
	inserted, err := s.batchInsertCandidateTickets(ctx, tickets)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Successfully seeded state house of assembly candidates (%d candidates created/updated)", inserted), nil
}

// SeedPartyLeadership seeds national party leadership into party_position_assignments,
// creates user accounts for new leaders, and assigns the national_official_verified badge (12).
func (s *SeedService) SeedPartyLeadership(ctx context.Context, items []SeedPartyLeaderItem) (string, error) {
	if len(items) == 0 {
		return "No party leadership items provided", nil
	}

	// Separate new users and seed them via existing optimized SeedUsers pipeline
	userRequests := make([]SeedUserRequest, 0, len(items))
	for _, item := range items {
		if (item.TypeOfAccount == "new" || item.TypeOfAccount == "") && item.User != nil {
			req := item.User.toSeedUserRequest()
			req.PartyID = &item.PartyID
			userRequests = append(userRequests, req)
		}
	}

	if len(userRequests) > 0 {
		if _, err := s.SeedUsers(ctx, userRequests); err != nil {
			return "", fmt.Errorf("failed creating leadership user accounts: %w", err)
		}
	}

	// Fetch national chapters for parties
	chapterRows, err := s.pool.Query(ctx, `
		SELECT party_id, id 
		FROM party_chapters 
		WHERE chapter_type = 'national'
	`)
	if err != nil {
		return "", fmt.Errorf("failed fetching national party chapters: %w", err)
	}
	defer chapterRows.Close()

	nationalChapters := make(map[int16]int32)
	for chapterRows.Next() {
		var pid int16
		var cid int32
		if err := chapterRows.Scan(&pid, &cid); err == nil {
			nationalChapters[pid] = cid
		}
	}
	chapterRows.Close()

	// Resolve user IDs for all leaders (both new and existing)
	usernames := make([]string, 0, len(items))
	for _, item := range items {
		if item.TypeOfAccount == "existing" && item.ExistingUsername != "" {
			usernames = append(usernames, strings.ToLower(strings.TrimSpace(item.ExistingUsername)))
		} else if item.User != nil && item.User.Username != nil && strings.TrimSpace(*item.User.Username) != "" {
			usernames = append(usernames, strings.ToLower(strings.TrimSpace(*item.User.Username)))
		}
	}

	userMap := make(map[string]int64)
	if len(usernames) > 0 {
		rows, err := s.pool.Query(ctx, `
			SELECT id, LOWER(username) 
			FROM users 
			WHERE LOWER(username) = ANY($1)
		`, usernames)
		if err != nil {
			return "", fmt.Errorf("failed resolving user IDs for party leaders: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var uid int64
			var uname string
			if err := rows.Scan(&uid, &uname); err == nil && uname != "" {
				userMap[uname] = uid
			}
		}
		rows.Close()
	}

	// Pre-fetch existing active assignments to ensure complete idempotency
	// and prevent trigger 'trg_check_party_position_occupants' exceptions on re-runs.
	assignRows, err := s.pool.Query(ctx, `
		SELECT chapter_id, position_id, user_id 
		FROM party_position_assignments 
		WHERE status = 'active'
	`)
	if err != nil {
		return "", fmt.Errorf("failed fetching existing party position assignments: %w", err)
	}
	defer assignRows.Close()

	existingAssignments := make(map[string]bool)
	for assignRows.Next() {
		var cid, posID int32
		var uid int64
		if err := assignRows.Scan(&cid, &posID, &uid); err == nil {
			existingAssignments[fmt.Sprintf("%d:%d:%d", cid, posID, uid)] = true
		}
	}
	assignRows.Close()

	// Prepare assignments and badges
	type newAssignment struct {
		partyID    int16
		chapterID  int32
		positionID int32
		userID     int64
	}

	var assignmentsToInsert []newAssignment
	allLeaderUserIDs := make([]int64, 0, len(items))
	seenUserIDs := make(map[int64]bool)

	// Build assignment records now that all user accounts exist and user IDs are resolved
	for _, item := range items {
		// Look up the party's national chapter
		chapterID, ok := nationalChapters[item.PartyID]
		if !ok {
			return "", fmt.Errorf("national chapter not found for party ID %d", item.PartyID)
		}

		// Resolve user ID for existing or newly created account by username
		var userID int64
		if item.TypeOfAccount == "existing" {
			uname := strings.ToLower(strings.TrimSpace(item.ExistingUsername))
			userID = userMap[uname]
			if userID <= 0 {
				return "", fmt.Errorf("candidate account '%s' not found for party %d position %s; please ensure candidate seeds are run first", uname, item.PartyID, item.PositionName)
			}
		} else if item.User != nil {
			if item.User.Username != nil && strings.TrimSpace(*item.User.Username) != "" {
				userID = userMap[strings.ToLower(strings.TrimSpace(*item.User.Username))]
			}
			if userID <= 0 {
				return "", fmt.Errorf("user ID not found for party leader %s (%s)", item.User.FirstName+" "+item.User.LastName, item.PositionName)
			}
		}

		// Collect unique user IDs to grant official badges
		if userID > 0 && !seenUserIDs[userID] {
			seenUserIDs[userID] = true
			allLeaderUserIDs = append(allLeaderUserIDs, userID)
		}

		// Prevent duplicate assignments (from DB or within this batch)
		assignKey := fmt.Sprintf("%d:%d:%d", chapterID, item.PositionID, userID)
		if !existingAssignments[assignKey] {
			assignmentsToInsert = append(assignmentsToInsert, newAssignment{
				partyID:    item.PartyID,
				chapterID:  chapterID,
				positionID: item.PositionID,
				userID:     userID,
			})

			// Mark as tracked so duplicate items within the same request payload don't conflict
			existingAssignments[assignKey] = true
		}
	}

	// Execute batch inserts in a database transaction
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("failed beginning transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Insert new assignments
	if len(assignmentsToInsert) > 0 {
		batch := &pgx.Batch{}
		for _, a := range assignmentsToInsert {
			batch.Queue(`
				INSERT INTO party_position_assignments (
					party_id, chapter_id, position_id, user_id, appointment_type, status, tenure_start
				) VALUES ($1, $2, $3, $4, 'substantive', 'active', CURRENT_DATE)
			`, a.partyID, a.chapterID, a.positionID, a.userID)
		}

		br := tx.SendBatch(ctx, batch)
		// Read and verify execution results for each queued insert statement
		for range assignmentsToInsert {
			if _, err := br.Exec(); err != nil {
				br.Close()
				return "", fmt.Errorf("failed inserting party position assignment: %w", err)
			}
		}
		if err := br.Close(); err != nil {
			return "", fmt.Errorf("failed closing batch results: %w", err)
		}
	}

	// Grant badge 12 (national_official_verified) in pages_verified
	if len(allLeaderUserIDs) > 0 {
		badgeBatch := &pgx.Batch{}
		for _, uid := range allLeaderUserIDs {
			badgeBatch.Queue(`
				INSERT INTO pages_verified (page_type, page_id, verification_type_id)
				VALUES ('user', $1, 12)
				ON CONFLICT (page_type, page_id, verification_type_id)
				DO UPDATE SET verified_at = CURRENT_TIMESTAMP
			`, uid)
		}
		br := tx.SendBatch(ctx, badgeBatch)
		// Read and verify execution results for each queued badge insert
		for range allLeaderUserIDs {
			if _, err := br.Exec(); err != nil {
				br.Close()
				return "", fmt.Errorf("failed granting national official verified badge: %w", err)
			}
		}
		if err := br.Close(); err != nil {
			return "", fmt.Errorf("failed closing badge batch: %w", err)
		}

		// Update users.has_role = true
		if _, err := tx.Exec(ctx, `UPDATE users SET has_role = true WHERE id = ANY($1)`, allLeaderUserIDs); err != nil {
			return "", fmt.Errorf("failed updating users has_role: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("failed committing transaction: %w", err)
	}

	// Invalidate relevant party Redis caches in a single batch
	keysToDelete := make([]string, 0, len(items)*2)
	seenKeys := make(map[string]bool)

	for _, item := range items {
		if chapterID, ok := nationalChapters[item.PartyID]; ok {
			k1 := fmt.Sprintf("%s%d:%d", db.RedisPartyChapterOfficials, item.PartyID, chapterID)
			k2 := fmt.Sprintf("%s%d:%d", db.RedisChapterOfficial, chapterID, item.PositionID)
			if !seenKeys[k1] {
				seenKeys[k1] = true
				keysToDelete = append(keysToDelete, k1)
			}
			if !seenKeys[k2] {
				seenKeys[k2] = true
				keysToDelete = append(keysToDelete, k2)
			}
		}
	}

	if len(keysToDelete) > 0 {
		s.rdb.Del(ctx, keysToDelete...)
	}

	return fmt.Sprintf("Successfully seeded party leadership (%d assignments inserted, %d officials verified)", len(assignmentsToInsert), len(allLeaderUserIDs)), nil
}

// SyncCampaignGroups provisions campaign groups and enrolls fielded candidates and chapter officials for the given parties.
func (s *SeedService) SyncCampaignGroups(ctx context.Context, req SyncCampaignGroupsRequest) (SyncCampaignGroupsResponse, error) {
	if req.ElectionGroupID <= 0 {
		req.ElectionGroupID = 1
	}
	if len(req.PartyIDs) == 0 {
		return SyncCampaignGroupsResponse{}, fmt.Errorf("party_ids list cannot be empty; please provide party IDs to sync")
	}

	// Fetch fielded candidates for the target parties and election group
	type candRow struct {
		partyID       int16
		candidateID   int64
		runningMateID *int64
		scope         string
		stateID       *int16
	}
	candRows, err := s.pool.Query(ctx, `
		SELECT 
			ec.party_id,
			ec.candidate_id,
			ec.running_mate_id,
			e.scope,
			e.state_id
		FROM election_candidates ec
		JOIN elections e ON e.id = ec.election_id
		WHERE ec.election_group_id = $1 
		  AND ec.party_id = ANY($2)
	`, req.ElectionGroupID, req.PartyIDs)
	if err != nil {
		return SyncCampaignGroupsResponse{}, fmt.Errorf("failed querying candidates for sync: %w", err)
	}
	defer candRows.Close()

	var candidates []candRow
	// Scan candidate rows and parse nullable running mate and state IDs
	for candRows.Next() {
		var candidate candRow
		var runningMateID pgtype.Int8
		var stateID pgtype.Int2

		if err := candRows.Scan(&candidate.partyID, &candidate.candidateID, &runningMateID, &candidate.scope, &stateID); err == nil {
			if runningMateID.Valid && runningMateID.Int64 > 0 {
				candidate.runningMateID = &runningMateID.Int64
			}
			if stateID.Valid && stateID.Int16 > 0 {
				candidate.stateID = &stateID.Int16
			}

			candidates = append(candidates, candidate)
		}
	}
	candRows.Close()

	// Map candidates by group specification
	type groupSpec struct {
		partyID int16
		scope   string
		stateID *int16
	}

	groupCandidates := make(map[string][]int64)
	groupSpecs := make(map[string]groupSpec)

	// Group candidates into national or state campaign buckets
	for _, c := range candidates {
		var gKey string
		var spec groupSpec

		switch c.scope {
		case "nationwide", "national":
			// Presidential ticket -> national campaign group
			gKey = fmt.Sprintf("national:%d", c.partyID)
			spec = groupSpec{partyID: c.partyID, scope: "national"}
		case "state", "senatorial-district", "federal-constituency", "state-constituency":
			// State-level tickets -> state campaign group
			if c.stateID != nil && *c.stateID > 0 {
				gKey = fmt.Sprintf("state:%d:%d", c.partyID, *c.stateID)
				spec = groupSpec{partyID: c.partyID, scope: "state", stateID: c.stateID}
			}
		}

		if gKey != "" {
			groupSpecs[gKey] = spec
			// Collect candidate and running mate IDs
			if c.candidateID > 0 {
				groupCandidates[gKey] = append(groupCandidates[gKey], c.candidateID)
			}
			if c.runningMateID != nil && *c.runningMateID > 0 {
				groupCandidates[gKey] = append(groupCandidates[gKey], *c.runningMateID)
			}
		}
	}

	// Fetch active party officials for national and state chapters
	officialRows, err := s.pool.Query(ctx, `
		SELECT 
			pc.party_id,
			pc.chapter_type,
			pc.state_id,
			pa.user_id
		FROM party_position_assignments pa
		JOIN party_chapters pc ON pc.id = pa.chapter_id
		WHERE pa.status = 'active'
		  AND pc.party_id = ANY($1)
		  AND pc.chapter_type IN ('national', 'state')
	`, req.PartyIDs)
	if err != nil {
		return SyncCampaignGroupsResponse{}, fmt.Errorf("failed querying party officials: %w", err)
	}
	defer officialRows.Close()

	groupOfficials := make(map[string][]int64)
	// Map party officials to national or state campaign group buckets
	for officialRows.Next() {
		var partyID int16
		var chapterType string
		var stateID pgtype.Int2
		var userID int64

		if err := officialRows.Scan(&partyID, &chapterType, &stateID, &userID); err == nil {
			var groupKey string
			if chapterType == "national" {
				// National official -> national campaign group
				groupKey = fmt.Sprintf("national:%d", partyID)
			} else if chapterType == "state" && stateID.Valid && stateID.Int16 > 0 {
				// State official -> state campaign group
				groupKey = fmt.Sprintf("state:%d:%d", partyID, stateID.Int16)
			}
			if groupKey != "" && userID > 0 {
				groupOfficials[groupKey] = append(groupOfficials[groupKey], userID)
			}
		}
	}
	officialRows.Close()

	// Provision campaign groups in a database transaction
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return SyncCampaignGroupsResponse{}, fmt.Errorf("failed beginning transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Helper struct to preserve insertion order matching queued batch queries with group specs
	type groupEntry struct {
		key     string
		partyID int16
		scope   string
		stateID *int16
	}

	// Track execution order to correlate returned group IDs with their specs
	orderedGroups := make([]groupEntry, 0, len(groupSpecs))
	groupBatch := &pgx.Batch{}

	// Queue bulk upsert statements for each target campaign group
	for k, spec := range groupSpecs {
		orderedGroups = append(orderedGroups, groupEntry{
			key:     k,
			partyID: spec.partyID,
			scope:   spec.scope,
			stateID: spec.stateID,
		})

		// Convert optional state ID to pgtype.Int4 for parameter binding
		var sidVal pgtype.Int4
		if spec.stateID != nil {
			sidVal = pgtype.Int4{Int32: int32(*spec.stateID), Valid: true}
		}

		// Insert or update existing campaign group, linking it to the target election group
		groupBatch.Queue(`
			INSERT INTO campaign_groups (
				party_id, target_election_group_id, scope, state_id, status, officials_added
			)
			VALUES ($1, $2, $3, $4, 'active', true)
			ON CONFLICT (party_id, scope, state_id, lga_id, ward_id)
			DO UPDATE SET 
				target_election_group_id = COALESCE(EXCLUDED.target_election_group_id, campaign_groups.target_election_group_id),
				officials_added = true,
				updated_at = NOW()
			RETURNING id
		`, spec.partyID, req.ElectionGroupID, spec.scope, sidVal)
	}

	// Execute batch upsert in a single round-trip
	brGroup := tx.SendBatch(ctx, groupBatch)
	groupIDs := make(map[string]int64, len(orderedGroups))

	// Collect generated or existing campaign group IDs
	for _, g := range orderedGroups {
		var gid int64
		if err := brGroup.QueryRow().Scan(&gid); err != nil {
			brGroup.Close()
			return SyncCampaignGroupsResponse{}, fmt.Errorf("failed provisioning campaign group for %s: %w", g.key, err)
		}
		groupIDs[g.key] = gid
	}
	_ = brGroup.Close()

	// Enroll candidates and officials into campaign_group_members
	membersBatch := &pgx.Batch{}
	totalCandidatesEnrolled := 0
	totalOfficialsEnrolled := 0

	for groupKey, groupID := range groupIDs {
		spec := groupSpecs[groupKey]

		// Enroll candidates
		candidateIDs := groupCandidates[groupKey]
		seenCandidates := make(map[int64]bool)
		for _, userID := range candidateIDs {
			if !seenCandidates[userID] {
				seenCandidates[userID] = true
				membersBatch.Queue(`
					INSERT INTO campaign_group_members (
						party_id, election_group_id, group_id, user_id, role, can_broadcast
					)
					VALUES ($1, $2, $3, $4, 'candidate', true)
					ON CONFLICT (group_id, user_id)
					DO UPDATE SET 
						role = 'candidate', 
						can_broadcast = true,
						election_group_id = EXCLUDED.election_group_id
				`, spec.partyID, req.ElectionGroupID, groupID, userID)
				totalCandidatesEnrolled++
			}
		}

		// Enroll party officials
		officialIDs := groupOfficials[groupKey]
		seenOfficials := make(map[int64]bool)
		for _, userID := range officialIDs {
			if !seenCandidates[userID] && !seenOfficials[userID] {
				seenOfficials[userID] = true
				membersBatch.Queue(`
					INSERT INTO campaign_group_members (
						party_id, election_group_id, group_id, user_id, role, can_broadcast
					)
					VALUES ($1, NULL, $2, $3, 'party_official', true)
					ON CONFLICT (group_id, user_id)
					DO NOTHING
				`, spec.partyID, groupID, userID)
				totalOfficialsEnrolled++
			}
		}
	}

	// Execute member enrollments batch and read results
	if membersBatch.Len() > 0 {
		brMembers := tx.SendBatch(ctx, membersBatch)
		for j := 0; j < membersBatch.Len(); j++ {
			if _, err := brMembers.Exec(); err != nil {
				brMembers.Close()
				return SyncCampaignGroupsResponse{}, fmt.Errorf("failed enrolling campaign group members: %w", err)
			}
		}
		_ = brMembers.Close()
	}

	// Commit all provisioned campaign groups and memberships
	if err := tx.Commit(ctx); err != nil {
		return SyncCampaignGroupsResponse{}, fmt.Errorf("failed committing campaign groups transaction: %w", err)
	}

	// Purge Redis cache for campaign group members in a single batch
	if len(groupIDs) > 0 {
		keysToDelete := make([]string, 0, len(groupIDs))
		for _, gid := range groupIDs {
			keysToDelete = append(keysToDelete, fmt.Sprintf("%s%d", db.RedisCampaignGroupMembers, gid))
		}
		_ = s.rdb.Del(ctx, keysToDelete...).Err()
	}

	return SyncCampaignGroupsResponse{
		GroupsProvisioned:  len(groupIDs),
		CandidatesEnrolled: totalCandidatesEnrolled,
		OfficialsEnrolled:  totalOfficialsEnrolled,
		PartyIDs:           req.PartyIDs,
	}, nil
}

type partyAgentSeedContext struct {
	partyID         int16
	stateID         int16
	count           int
	electionGroupID int32
	geoTargets      []seedGeoTarget
	userIDs         []int64
}

// preparePartyAgentSeedContext validates common inputs, fetches up to `count` polling units
// for the state, and selects eligible unassigned users.
func (s *SeedService) preparePartyAgentSeedContext(
	ctx context.Context,
	partyID int16,
	stateID int16,
	count int,
	electionGroupID int32,
	onlyUnassignedPUs bool,
) (*partyAgentSeedContext, error) {
	if electionGroupID <= 0 {
		return nil, errors.New("election_group_id is required")
	}
	if partyID <= 0 {
		return nil, errors.New("party_id is required")
	}
	if stateID <= 0 {
		return nil, errors.New("state_id is required")
	}
	if count <= 0 {
		count = 300
	}

	// Pull up to `count` polling units (with LGA and ward) for the state, optionally skipping PUs already staffed by this party
	var geoTargets []seedGeoTarget
	puRows, err := s.pool.Query(ctx, `
		SELECT id, lga_id, ward_id 
		FROM polling_units 
		WHERE state_id = $1 
		  AND ($3::bool IS FALSE OR NOT EXISTS (
		      SELECT 1 FROM polling_unit_assignments pua
		      WHERE pua.polling_unit_id = polling_units.id
		        AND pua.election_group_id = $4
		        AND pua.party_id = $5
		  ))
		ORDER BY id ASC 
		LIMIT $2
	`, stateID, count, onlyUnassignedPUs, electionGroupID, partyID)
	if err != nil {
		return nil, fmt.Errorf("failed fetching polling units: %w", err)
	}
	defer puRows.Close()

	// Scan each polling unit row into a geography target
	for puRows.Next() {
		var puID int32
		var target seedGeoTarget
		if err := puRows.Scan(&puID, &target.lgaID, &target.wardID); err != nil {
			return nil, fmt.Errorf("failed scanning polling unit: %w", err)
		}

		// Attach PU and state IDs before appending to the target list
		target.pollingUnitID = &puID
		target.stateID = stateID
		geoTargets = append(geoTargets, target)
	}

	if len(geoTargets) == 0 {
		return nil, fmt.Errorf("no polling units found for state_id %d", stateID)
	}

	// Fetch eligible unassigned users up to the requested count
	userIDs, err := s.fetchEligibleAgentUserIDs(ctx, partyID, electionGroupID, count)
	if err != nil {
		return nil, err
	}

	return &partyAgentSeedContext{
		partyID:         partyID,
		stateID:         stateID,
		count:           count,
		electionGroupID: electionGroupID,
		geoTargets:      geoTargets,
		userIDs:         userIDs,
	}, nil
}

// fetchEligibleAgentUserIDs returns up to `limit` unassigned user IDs for the given party and election group.
func (s *SeedService) fetchEligibleAgentUserIDs(ctx context.Context, partyID int16, electionGroupID int32, limit int) ([]int64, error) {
	userRows, err := s.pool.Query(ctx, `
		SELECT u.id
		FROM users u
		WHERE (u.party_id IS NULL OR u.party_id = $1)
		  AND NOT EXISTS (
		      SELECT 1 FROM party_agent_applications pa
		      WHERE pa.user_id = u.id AND pa.election_group_id = $2
		  )
		  AND NOT EXISTS (
		      SELECT 1 FROM election_candidates ec
		      WHERE ec.candidate_id = u.id AND ec.election_group_id = $2
		  )
		  AND NOT EXISTS (
		      SELECT 1 FROM polling_unit_assignments pua
		      WHERE pua.user_id = u.id AND pua.election_group_id = $2
		  )
		  AND NOT EXISTS (
		      SELECT 1 FROM ward_election_supervisors wes
		      WHERE wes.user_id = u.id AND wes.election_group_id = $2
		  )
		  AND NOT EXISTS (
		      SELECT 1 FROM lga_election_supervisors les
		      WHERE les.user_id = u.id AND les.election_group_id = $2
		  )
		  AND NOT EXISTS (
		      SELECT 1 FROM state_election_supervisors ses
		      WHERE ses.user_id = u.id AND ses.election_group_id = $2
		  )
		ORDER BY u.id ASC
		LIMIT $3
	`, partyID, electionGroupID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed fetching eligible users: %w", err)
	}
	defer userRows.Close()

	var userIDs []int64
	for userRows.Next() {
		var uid int64
		if err := userRows.Scan(&uid); err != nil {
			return nil, fmt.Errorf("failed scanning user id: %w", err)
		}
		userIDs = append(userIDs, uid)
	}
	if len(userIDs) == 0 {
		return nil, errors.New("no eligible users found to seed party agents")
	}
	return userIDs, nil
}

// SeedPartyAgentApplications seeds pending polling agent applications for a party using existing eligible users.
func (s *SeedService) SeedPartyAgentApplications(ctx context.Context, req SeedPartyAgentApplicationsRequest) (SeedPartyAgentApplicationsResponse, error) {
	if req.Role != "" && req.Role != constants.RolePollingAgent {
		return SeedPartyAgentApplicationsResponse{}, errors.New("only polling_agent applications are supported")
	}

	// Validate scope, resolve target units, and fetch eligible unassigned users
	seedCtx, err := s.preparePartyAgentSeedContext(ctx, req.PartyID, req.StateID, req.Count, req.ElectionGroupID, false)
	if err != nil {
		return SeedPartyAgentApplicationsResponse{}, err
	}

	// Start transaction for batch creation
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return SeedPartyAgentApplicationsResponse{}, fmt.Errorf("failed starting transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Queue application insert operations
	batch := &pgx.Batch{}
	insertQuery := `
		INSERT INTO party_agent_applications (
			election_group_id,
			party_id,
			user_id,
			polling_unit_id,
			state_id,
			lga_id,
			ward_id,
			role,
			status
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending')
		ON CONFLICT (election_group_id, user_id) DO NOTHING
	`
	for i, userID := range seedCtx.userIDs {
		// Distribute applicants across target geography units round-robin
		geo := seedCtx.geoTargets[i%len(seedCtx.geoTargets)]
		batch.Queue(insertQuery,
			seedCtx.electionGroupID,
			seedCtx.partyID,
			userID,
			geo.pollingUnitID,
			geo.stateID,
			geo.lgaID,
			geo.wardID,
			constants.RolePollingAgent,
		)
	}

	// Execute application batch
	br := tx.SendBatch(ctx, batch)
	var createdCount int
	for range seedCtx.userIDs {
		tag, err := br.Exec()
		if err != nil {
			br.Close()
			return SeedPartyAgentApplicationsResponse{}, fmt.Errorf("failed inserting agent application: %w", err)
		}
		if tag.RowsAffected() > 0 {
			createdCount++
		}
	}
	_ = br.Close()

	// Commit applications transaction
	if err := tx.Commit(ctx); err != nil {
		return SeedPartyAgentApplicationsResponse{}, fmt.Errorf("failed committing agent applications transaction: %w", err)
	}

	// Invalidate cached active application status for affected users in a single batch
	if len(seedCtx.userIDs) > 0 {
		keysToDelete := make([]string, 0, len(seedCtx.userIDs))
		for _, userID := range seedCtx.userIDs {
			keysToDelete = append(keysToDelete, fmt.Sprintf("%s%d", db.RedisUserHasActiveAgentApp, userID))
		}
		_ = s.rdb.Del(ctx, keysToDelete...).Err()
	}

	return SeedPartyAgentApplicationsResponse{
		PartyID:             seedCtx.partyID,
		ElectionGroupID:     seedCtx.electionGroupID,
		StateID:             seedCtx.stateID,
		ApplicationsCreated: createdCount,
		TargetCount:         seedCtx.count,
		Role:                constants.RolePollingAgent,
	}, nil
}

// seedApprovedAssignments batch-inserts approved assignments for the given role, targets, and users,
// and invalidates the affected assignment caches.
func (s *SeedService) seedApprovedAssignments(
	ctx context.Context,
	partyID int16,
	electionGroupID int32,
	role string,
	geoTargets []seedGeoTarget,
	userIDs []int64,
) (int, error) {
	if len(geoTargets) == 0 || len(userIDs) == 0 {
		return 0, nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed starting transaction: %w", err)
	}

	batch := &pgx.Batch{}
	appInsertQuery := `
		INSERT INTO party_agent_applications (
			election_group_id,
			party_id,
			user_id,
			polling_unit_id,
			state_id,
			lga_id,
			ward_id,
			role,
			status
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'accepted')
		ON CONFLICT (election_group_id, user_id) DO NOTHING
	`

	// Assign users round-robin across the resolved target units (PU, ward, LGA, or state)
	for i, userID := range userIDs {
		geo := geoTargets[i%len(geoTargets)]

		batch.Queue(appInsertQuery,
			electionGroupID,
			partyID,
			userID,
			geo.pollingUnitID,
			geo.stateID,
			geo.lgaID,
			geo.wardID,
			role,
		)

		switch role {
		case constants.RoleStateElectionSupervisor:
			batch.Queue(`
				INSERT INTO state_election_supervisors (
					user_id, state_id, election_group_id, party_id, role_type, potential_payment_kobo
				) VALUES ($1, $2, $3, $4, $5, 0)
				ON CONFLICT DO NOTHING
			`, userID, geo.stateID, electionGroupID, partyID, role)
		case constants.RoleLgaElectionSupervisor:
			batch.Queue(`
				INSERT INTO lga_election_supervisors (
					user_id, state_id, lga_id, election_group_id, party_id, role_type, potential_payment_kobo
				) VALUES ($1, $2, $3, $4, $5, $6, 0)
				ON CONFLICT DO NOTHING
			`, userID, geo.stateID, geo.lgaID, electionGroupID, partyID, role)
		case constants.RoleWardElectionSupervisor:
			batch.Queue(`
				INSERT INTO ward_election_supervisors (
					user_id, state_id, lga_id, ward_id, election_group_id, party_id, role_type, potential_payment_kobo
				) VALUES ($1, $2, $3, $4, $5, $6, $7, 0)
				ON CONFLICT DO NOTHING
			`, userID, geo.stateID, geo.lgaID, geo.wardID, electionGroupID, partyID, role)
		case constants.RolePollingAgent:
			batch.Queue(`
				INSERT INTO polling_unit_assignments (
					user_id, polling_unit_id, election_group_id, party_id, state_id, lga_id, ward_id, role_type, potential_payment_kobo
				) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 0)
				ON CONFLICT DO NOTHING
			`, userID, geo.pollingUnitID, electionGroupID, partyID, geo.stateID, geo.lgaID, geo.wardID, role)
		}
	}

	br := tx.SendBatch(ctx, batch)
	assigned := 0
	for range userIDs {
		// 1st queued query per user: accepted application row
		if _, err := br.Exec(); err != nil {
			br.Close()
			_ = tx.Rollback(ctx)
			return 0, fmt.Errorf("failed inserting accepted application: %w", err)
		}
		// 2nd queued query per user: role-specific assignment row
		tag, err := br.Exec()
		if err != nil {
			br.Close()
			_ = tx.Rollback(ctx)
			return 0, fmt.Errorf("failed inserting agent assignment: %w", err)
		}
		if tag.RowsAffected() > 0 {
			assigned++
		}
	}
	_ = br.Close()

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("failed committing approved agents transaction: %w", err)
	}

	// Invalidate active-app and assignment caches in chunks so Redis never stalls on a giant DEL
	const delChunkSize = 1000
	keysToDelete := make([]string, 0, len(userIDs)*5)
	for _, userID := range userIDs {
		keysToDelete = append(keysToDelete,
			fmt.Sprintf("%s%d", db.RedisUserHasActiveAgentApp, userID),
			fmt.Sprintf("%s%d:eg:%d", db.RedisUserPollingUnitAssignment, userID, electionGroupID),
			fmt.Sprintf("%s%d:eg:%d", db.RedisStateSupervisorAssignment, userID, electionGroupID),
			fmt.Sprintf("%s%d:eg:%d", db.RedisLgaSupervisorAssignment, userID, electionGroupID),
			fmt.Sprintf("%s%d:eg:%d", db.RedisWardSupervisorAssignment, userID, electionGroupID),
		)
	}
	for start := 0; start < len(keysToDelete); start += delChunkSize {
		end := start + delChunkSize
		if end > len(keysToDelete) {
			end = len(keysToDelete)
		}
		_ = s.rdb.Del(ctx, keysToDelete[start:end]...).Err()
	}

	// Enqueue background tasks to enroll each agent/supervisor in their territorial campaign/team group
	for i, userID := range userIDs {
		geo := geoTargets[i%len(geoTargets)]
		var lgaID, wardID, puID int32
		if geo.lgaID != nil {
			lgaID = *geo.lgaID
		}
		if geo.wardID != nil {
			wardID = *geo.wardID
		}
		if geo.pollingUnitID != nil {
			puID = *geo.pollingUnitID
		}

		_ = s.taskDistributor.DistributeTaskEnrollAgentInCampaignGroup(ctx, &worker.EnrollAgentInCampaignGroupPayload{
			PartyID:         partyID,
			ElectionGroupID: electionGroupID,
			UserID:          userID,
			Role:            role,
			StateID:         geo.stateID,
			LgaID:           lgaID,
			WardID:          wardID,
			PollingUnitID:   puID,
		})
	}

	return assigned, nil
}

type supervisorSeedBatch struct {
	role    string
	targets []seedGeoTarget
	count   int
}

// buildCappedSupervisorBatches derives distinct ward/LGA targets from the seeded PUs
// and caps supervisors at 1 per ward, 1 per LGA, and `stateLimit` per state.
func (s *SeedService) buildCappedSupervisorBatches(
	ctx context.Context,
	electionGroupID int32,
	partyID int16,
	stateID int16,
	puTargets []seedGeoTarget,
	stateLimit int,
) []supervisorSeedBatch {
	seenWards := make(map[int32]struct{})
	seenLGAs := make(map[int32]struct{})
	var wardTargets []seedGeoTarget
	var lgaTargets []seedGeoTarget

	// Mark wards that already have a supervisor so we don't add duplicates
	if wRows, wErr := s.pool.Query(ctx, `SELECT ward_id FROM ward_election_supervisors WHERE election_group_id = $1 AND party_id = $2 AND state_id = $3`, electionGroupID, partyID, stateID); wErr == nil {
		for wRows.Next() {
			var wid int32
			if wRows.Scan(&wid) == nil {
				seenWards[wid] = struct{}{}
			}
		}
		wRows.Close()
	}

	// Mark LGAs that already have a supervisor so we don't add duplicates
	if lRows, lErr := s.pool.Query(ctx, `SELECT lga_id FROM lga_election_supervisors WHERE election_group_id = $1 AND party_id = $2 AND state_id = $3`, electionGroupID, partyID, stateID); lErr == nil {
		for lRows.Next() {
			var lid int32
			if lRows.Scan(&lid) == nil {
				seenLGAs[lid] = struct{}{}
			}
		}
		lRows.Close()
	}

	// Only add enough state supervisors to reach `stateLimit` (e.g. 2 per state)
	stateSupNeeded := stateLimit
	var existingStateSups int
	if s.pool.QueryRow(ctx, `SELECT COUNT(*)::int FROM state_election_supervisors WHERE election_group_id = $1 AND party_id = $2 AND state_id = $3`, electionGroupID, partyID, stateID).Scan(&existingStateSups) == nil {
		if existingStateSups >= stateLimit {
			stateSupNeeded = 0
		} else {
			stateSupNeeded = stateLimit - existingStateSups
		}
	}

	// Pick up each new ward and LGA from the seeded polling units (skipping ones we already marked above)
	for _, pu := range puTargets {
		if pu.wardID != nil {
			if _, ok := seenWards[*pu.wardID]; !ok {
				seenWards[*pu.wardID] = struct{}{}
				wardTargets = append(wardTargets, seedGeoTarget{
					stateID: stateID,
					lgaID:   pu.lgaID,
					wardID:  pu.wardID,
				})
			}
		}

		if pu.lgaID != nil {
			if _, ok := seenLGAs[*pu.lgaID]; !ok {
				seenLGAs[*pu.lgaID] = struct{}{}
				lgaTargets = append(lgaTargets, seedGeoTarget{
					stateID: stateID,
					lgaID:   pu.lgaID,
				})
			}
		}
	}

	return []supervisorSeedBatch{
		{constants.RoleWardElectionSupervisor, wardTargets, len(wardTargets)},
		{constants.RoleLgaElectionSupervisor, lgaTargets, len(lgaTargets)},
		{constants.RoleStateElectionSupervisor, []seedGeoTarget{{stateID: stateID}}, stateSupNeeded},
	}
}

// fetchStatePUTargets loads up to `count` polling units for one state without touching the users table.
func (s *SeedService) fetchStatePUTargets(
	ctx context.Context,
	partyID int16,
	stateID int16,
	count int,
	electionGroupID int32,
	onlyUnassignedPUs bool,
) ([]seedGeoTarget, error) {
	if count <= 0 {
		count = 300
	}

	puRows, err := s.pool.Query(ctx, `
		SELECT id, lga_id, ward_id
		FROM polling_units
		WHERE state_id = $1
		  AND ($3::bool IS FALSE OR NOT EXISTS (
		      SELECT 1 FROM polling_unit_assignments pua
		      WHERE pua.polling_unit_id = polling_units.id
		        AND pua.election_group_id = $4
		        AND pua.party_id = $5
		  ))
		ORDER BY id ASC
		LIMIT $2
	`, stateID, count, onlyUnassignedPUs, electionGroupID, partyID)
	if err != nil {
		return nil, fmt.Errorf("failed fetching polling units for state_id %d: %w", stateID, err)
	}
	defer puRows.Close()

	var geoTargets []seedGeoTarget
	for puRows.Next() {
		var puID int32
		var target seedGeoTarget
		if err := puRows.Scan(&puID, &target.lgaID, &target.wardID); err != nil {
			return nil, fmt.Errorf("failed scanning polling unit: %w", err)
		}
		target.pollingUnitID = &puID
		target.stateID = stateID
		geoTargets = append(geoTargets, target)
	}
	return geoTargets, nil
}

type allocatedSupervisorBatch struct {
	role    string
	targets []seedGeoTarget
	userIDs []int64
}

type stateSeedPlan struct {
	stateID      int16
	puTargets    []seedGeoTarget
	puUserIDs    []int64
	supervisors  []allocatedSupervisorBatch
}

// SeedApprovedPartyAgentsJob runs SeedApprovedPartyAgents from an Asynq worker payload.
func (s *SeedService) SeedApprovedPartyAgentsJob(ctx context.Context, payload worker.SeedApprovedPartyAgentsPayload) error {
	_, err := s.SeedApprovedPartyAgents(ctx, SeedApprovedPartyAgentsRequest{
		PartyID:           payload.PartyID,
		ElectionGroupID:   payload.ElectionGroupID,
		StateIDs:          payload.StateIDs,
		Count:             payload.Count,
		OnlyUnassignedPUs: payload.OnlyUnassignedPUs,
	})
	return err
}

// SeedApprovedPartyAgents directly seeds approved polling unit agents plus matching ward & LGA supervisors
// for every ward/LGA covered by those PUs, and 2 state supervisors per state.
// Eligible users are fetched once up front, split into disjoint slices per state, and inserted concurrently.
func (s *SeedService) SeedApprovedPartyAgents(ctx context.Context, req SeedApprovedPartyAgentsRequest) (SeedApprovedPartyAgentsResponse, error) {
	// Require valid scope and at least one target state
	if req.ElectionGroupID <= 0 {
		return SeedApprovedPartyAgentsResponse{}, errors.New("election_group_id is required")
	}
	if req.PartyID <= 0 {
		return SeedApprovedPartyAgentsResponse{}, errors.New("party_id is required")
	}
	if len(req.StateIDs) == 0 {
		return SeedApprovedPartyAgentsResponse{}, errors.New("state_ids is required")
	}

	const (
		stateSupervisorsPerState = 2
		workerLimit              = 6
	)

	perStateCount := req.Count
	if perStateCount <= 0 {
		perStateCount = 300
	}

	// Phase 1: gather PU targets and supervisor batches for every requested state
	rawPlans := make([]struct {
		stateID   int16
		puTargets []seedGeoTarget
		supBatch  []supervisorSeedBatch
	}, 0, len(req.StateIDs))
	totalNeeded := 0
	totalTarget := 0

	slog.Info("seed agents: phase 1 fetching PU & supervisor targets", "party_id", req.PartyID, "election_group_id", req.ElectionGroupID, "states", len(req.StateIDs), "per_state_limit", perStateCount)
	for _, stateID := range req.StateIDs {
		puTargets, err := s.fetchStatePUTargets(ctx, req.PartyID, stateID, perStateCount, req.ElectionGroupID, req.OnlyUnassignedPUs)
		if err != nil {
			return SeedApprovedPartyAgentsResponse{}, err
		}
		if len(puTargets) == 0 {
			slog.Warn("no polling units found for state during agent seeding", "state_id", stateID)
			continue
		}

		supBatches := s.buildCappedSupervisorBatches(ctx, req.ElectionGroupID, req.PartyID, stateID, puTargets, stateSupervisorsPerState)
		totalTarget += len(puTargets)
		totalNeeded += len(puTargets)
		for _, sb := range supBatches {
			if sb.count > 0 && len(sb.targets) > 0 {
				totalNeeded += sb.count
			}
		}

		rawPlans = append(rawPlans, struct {
			stateID   int16
			puTargets []seedGeoTarget
			supBatch  []supervisorSeedBatch
		}{stateID: stateID, puTargets: puTargets, supBatch: supBatches})
	}

	slog.Info("seed agents: phase 1 complete", "states_with_targets", len(rawPlans), "total_pus", totalTarget, "total_users_needed", totalNeeded)
	if totalNeeded == 0 {
		return SeedApprovedPartyAgentsResponse{
			PartyID:         req.PartyID,
			ElectionGroupID: req.ElectionGroupID,
			StateIDs:        req.StateIDs,
		}, nil
	}

	// Phase 2: fetch all eligible unassigned users ONCE instead of scanning users 4x per state
	slog.Info("seed agents: phase 2 fetching eligible user IDs", "needed", totalNeeded)
	allUserIDs, err := s.fetchEligibleAgentUserIDs(ctx, req.PartyID, req.ElectionGroupID, totalNeeded)
	if err != nil {
		return SeedApprovedPartyAgentsResponse{}, err
	}
	slog.Info("seed agents: phase 2 complete", "available", len(allUserIDs), "needed", totalNeeded)
	if len(allUserIDs) < totalNeeded {
		slog.Warn("eligible users pool smaller than requested seed total", "available", len(allUserIDs), "needed", totalNeeded, "party_id", req.PartyID, "election_group_id", req.ElectionGroupID)
	}

	// Phase 3: deal disjoint slices of allUserIDs to each state so concurrent workers never collide
	takeSlice := func(offset *int, want int) []int64 {
		if want <= 0 || *offset >= len(allUserIDs) {
			return nil
		}
		end := *offset + want
		if end > len(allUserIDs) {
			end = len(allUserIDs)
		}
		chunk := allUserIDs[*offset:end]
		*offset = end
		return chunk
	}

	cursor := 0
	plans := make([]stateSeedPlan, 0, len(rawPlans))
	for _, rp := range rawPlans {
		plan := stateSeedPlan{
			stateID:   rp.stateID,
			puTargets: rp.puTargets,
			puUserIDs: takeSlice(&cursor, len(rp.puTargets)),
		}
		for _, sb := range rp.supBatch {
			if sb.count == 0 || len(sb.targets) == 0 {
				continue
			}
			users := takeSlice(&cursor, sb.count)
			if len(users) == 0 {
				continue
			}
			plan.supervisors = append(plan.supervisors, allocatedSupervisorBatch{
				role:    sb.role,
				targets: sb.targets,
				userIDs: users,
			})
		}
		if len(plan.puUserIDs) > 0 || len(plan.supervisors) > 0 {
			plans = append(plans, plan)
		}
	}

	// Phase 4: fan out per-state inserts across a bounded worker pool
	slog.Info("seed agents: phase 4 inserting per state", "states", len(plans), "workers", workerLimit)
	var (
		totalAgents      atomic.Int64
		totalSupervisors atomic.Int64
		doneStates       atomic.Int64
	)
	eg, gCtx := errgroup.WithContext(ctx)
	eg.SetLimit(workerLimit)

	for _, plan := range plans {
		p := plan
		eg.Go(func() error {
			var stateAgents int
			if len(p.puUserIDs) > 0 {
				assigned, err := s.seedApprovedAssignments(gCtx, req.PartyID, req.ElectionGroupID, constants.RolePollingAgent, p.puTargets, p.puUserIDs)
				if err != nil {
					return err
				}
				stateAgents = assigned
				totalAgents.Add(int64(assigned))
			}

			for _, sb := range p.supervisors {
				supAssigned, sErr := s.seedApprovedAssignments(gCtx, req.PartyID, req.ElectionGroupID, sb.role, sb.targets, sb.userIDs)
				if sErr != nil {
					return sErr
				}
				totalSupervisors.Add(int64(supAssigned))
			}
			done := doneStates.Add(1)
			slog.Info("seed agents: state complete", "state_id", p.stateID, "agents_assigned", stateAgents, "progress", fmt.Sprintf("%d/%d", done, len(plans)))
			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		return SeedApprovedPartyAgentsResponse{}, err
	}

	agentsCount := int(totalAgents.Load())
	supsCount := int(totalSupervisors.Load())
	slog.Info("seeded approved party agents", "party_id", req.PartyID, "election_group_id", req.ElectionGroupID, "states", len(plans), "agents_assigned", agentsCount, "supervisors_assigned", supsCount, "target_count", totalTarget)

	return SeedApprovedPartyAgentsResponse{
		PartyID:             req.PartyID,
		ElectionGroupID:     req.ElectionGroupID,
		StateIDs:            req.StateIDs,
		AgentsAssigned:      agentsCount,
		SupervisorsAssigned: supsCount,
		TargetCount:         totalTarget,
	}, nil
}
