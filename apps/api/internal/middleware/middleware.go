package middleware

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"free9ja/api/internal/db/queries"
	"free9ja/api/internal/utils"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type contextKey string

const ClaimsKey contextKey = "claims"
const CampaignGroupKey contextKey = "campaign_group"
const ControlCenterAccessKey contextKey = "control_center_access"

// ControlCenterAccess holds the verified party and geographic scope for a control-center request.
type ControlCenterAccess struct {
	PartyID         int16
	ElectionGroupID int32
	Scope           string // "national", "state", "lga", "ward"
	StateID         *int16
	LgaID           *int32
	WardID          *int32
}

// ControlCenterPartyChecker resolves party existence by ID.
type ControlCenterPartyChecker interface {
	GetPartyByID(ctx context.Context, partyID int16) (queries.Party, error)
}

// ControlCenterAccessChecker looks up a user's control-center access record.
type ControlCenterAccessChecker interface {
	GetUserAccess(ctx context.Context, userID int64, partyID int16, electionGroupID int32) (*queries.GetControlCenterAccessByUserPartyAndElectionGroupRow, error)
}

// CampaignGroupAccessChecker defines the service interface needed for campaign group authorization.
type CampaignGroupAccessChecker interface {
	GetCampaignGroupByID(ctx context.Context, id int64) (queries.GetCampaignGroupByIDRow, error)
	CanUserAccessGroup(ctx context.Context, group queries.GetCampaignGroupByIDRow, claims *utils.JWTClaims) (bool, error)
}

// GetClaims extracts JWT claims from the HTTP request context.
func GetClaims(r *http.Request) (*utils.JWTClaims, bool) {
	return GetClaimsFromContext(r.Context())
}

// GetClaimsFromContext extracts JWT claims from a context.
func GetClaimsFromContext(ctx context.Context) (*utils.JWTClaims, bool) {
	claims, ok := ctx.Value(ClaimsKey).(*utils.JWTClaims)
	return claims, ok && claims != nil
}

// GetCampaignGroupFromContext extracts the CampaignGroup from the request context if set by middleware.
// the campaignGroup details is attached to the context anytime anyone visits the campaign group route
func GetCampaignGroupFromContext(ctx context.Context) (queries.GetCampaignGroupByIDRow, bool) {
	group, ok := ctx.Value(CampaignGroupKey).(queries.GetCampaignGroupByIDRow)
	return group, ok
}

// GetControlCenterAccessFromContext extracts ControlCenterAccess from the request context.
func GetControlCenterAccessFromContext(ctx context.Context) (ControlCenterAccess, bool) {
	access, ok := ctx.Value(ControlCenterAccessKey).(ControlCenterAccess)
	return access, ok
}

// AuthMiddleware extracts the JWT token from cookies or Authorization header,
// verifies it, and stores the claims in the request context.
func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var tokenStr string

			// 1. Try to get token from Cookie
			cookie, err := r.Cookie("accessToken")
			if err == nil {
				tokenStr = cookie.Value
			}

			// 2. Try to get token from Authorization header if cookie not found or empty
			if tokenStr == "" {
				authHeader := r.Header.Get("Authorization")
				if authHeader != "" {
					if after, found := strings.CutPrefix(authHeader, "Bearer "); found {
						tokenStr = after
					} else {
						tokenStr = authHeader
					}
				}
			}

			if tokenStr == "" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"success":false,"message":"Unauthorized: missing token"}`))
				return
			}

			// 3. Verify the token
			claims, err := utils.VerifyToken(tokenStr, jwtSecret)
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"success":false,"message":"Unauthorized: expired token"}`))
				return
			}

			// 4. Set claims in context
			ctx := context.WithValue(r.Context(), ClaimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole checks if the user's roles contain any of the allowed roles list.
// Assumes AuthMiddleware has been run.
func RequireRole(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(ClaimsKey).(*utils.JWTClaims)
			if !ok {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"success":false,"message":"Unauthorized: claims not found"}`))
				return
			}

			roleAllowed := false
			for _, role := range allowedRoles {
				if claims.HasRole(role) {
					roleAllowed = true
					break
				}
			}

			if !roleAllowed {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				w.Write([]byte(`{"success":false,"message":"Forbidden: insufficient permissions"}`))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// OptionalAuthMiddleware extracts JWT claims from cookies or Authorization header if present and valid,
// and sets claims in the request context. If no token is provided or the token is invalid,
// it proceeds without setting claims instead of failing with 401.
func OptionalAuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var tokenStr string

			// 1. Try to get token from Cookie
			cookie, err := r.Cookie("accessToken")
			if err == nil {
				tokenStr = cookie.Value
			}

			// 2. Try to get token from Authorization header if cookie not found or empty
			if tokenStr == "" {
				authHeader := r.Header.Get("Authorization")
				if authHeader != "" {
					if after, found := strings.CutPrefix(authHeader, "Bearer "); found {
						tokenStr = after
					} else {
						tokenStr = authHeader
					}
				}
			}

			if tokenStr != "" {
				if claims, err := utils.VerifyToken(tokenStr, jwtSecret); err == nil && claims != nil {
					ctx := context.WithValue(r.Context(), ClaimsKey, claims)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireCampaignGroupAccess validates that:
// 1. A valid campaign group ID is present in the route path ({id}).
// 2. The campaign group exists in the database.
// 3. The authenticated user (via JWT claims) is authorized:
//   - Global super administrator ("super_admin")
//   - Super party administrator for the group's party ("super_party_admin" where claims.PartyID == group.PartyID)
//   - Enrolled operative in any campaign group for this party
//
// Upon success, stores the retrieved queries.CampaignGroup in context under CampaignGroupKey.
func RequireCampaignGroupAccess(service CampaignGroupAccessChecker, utilsInstance *utils.Utils) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 1. Verify user is authenticated
			claims, ok := GetClaims(r)
			if !ok || claims == nil {
				utilsInstance.RespondError(w, http.StatusUnauthorized, "Unauthorized: missing or invalid authentication token")
				return
			}

			// 2. Extract and parse campaign group ID from route URL ({id})
			idParam := chi.URLParam(r, "id")
			groupID, err := strconv.ParseInt(idParam, 10, 64)
			if err != nil || groupID <= 0 {
				utilsInstance.RespondError(w, http.StatusBadRequest, "Invalid campaign group ID")
				return
			}

			// 3. Fetch campaign group metadata (uses Redis cache)
			group, err := service.GetCampaignGroupByID(r.Context(), groupID)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					utilsInstance.RespondError(w, http.StatusNotFound, "Campaign group not found")
					return
				}
				utilsInstance.RespondError(w, http.StatusInternalServerError, "Failed to resolve campaign group")
				return
			}

			// 4. Check access rights: super_admin, super_party_admin, or enrolled party operative
			allowed, err := service.CanUserAccessGroup(r.Context(), group, claims)
			if err != nil {
				utilsInstance.RespondError(w, http.StatusInternalServerError, "Failed to verify campaign group access")
				return
			}

			if !allowed {
				utilsInstance.RespondError(w, http.StatusForbidden, "You do not have permission to access this campaign group")
				return
			}

			// 5. Inject verified group into request context for downstream handlers
			ctx := context.WithValue(r.Context(), CampaignGroupKey, group)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireControlCenterAccess validates that the user can access the target party's control center
// and attaches their resolved access scope (national, state, lga, or ward) to the request context.
func RequireControlCenterAccess(
	partyChecker ControlCenterPartyChecker,
	accessChecker ControlCenterAccessChecker,
	utilsInstance *utils.Utils,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Make sure the user is logged in.
			claims, ok := GetClaims(r)
			if !ok || claims == nil {
				utilsInstance.RespondError(w, http.StatusUnauthorized, "Unauthorized: missing or invalid authentication token")
				return
			}

			// Get the party ID from the URL and make sure it is a valid number.
			partyIDParam := chi.URLParam(r, "party_id")
			parsedPartyID, err := strconv.ParseInt(partyIDParam, 10, 16)
			if err != nil || parsedPartyID <= 0 {
				utilsInstance.RespondError(w, http.StatusBadRequest, "Invalid party ID")
				return
			}
			partyID := int16(parsedPartyID)

			// Check that this party actually exists.
			if _, err := partyChecker.GetPartyByID(r.Context(), partyID); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					utilsInstance.RespondError(w, http.StatusNotFound, "Party not found")
					return
				}
				utilsInstance.RespondError(w, http.StatusInternalServerError, "Failed to resolve party")
				return
			}

			// Start with no access, then check who this user is and what area they can see.
			var access ControlCenterAccess
			authorized := false

			// Read the election group ID from the query string if provided.
			var electionGroupID int32
			if egVal := r.URL.Query().Get("election_group_id"); egVal != "" {
				parsedEG, egErr := strconv.ParseInt(egVal, 10, 32)
				if egErr != nil || parsedEG <= 0 {
					utilsInstance.RespondError(w, http.StatusBadRequest, "Invalid election_group_id")
					return
				}
				electionGroupID = int32(parsedEG)
			}

			// A super admin can see everything in any party, narrowed by any requested area filters.
			if claims.HasRole("super_admin") {
				access = ControlCenterAccess{PartyID: partyID, ElectionGroupID: electionGroupID, Scope: "national"}
				authorized = true
				q := r.URL.Query()

				if val := q.Get("state_id"); val != "" {
					if v, err := strconv.ParseInt(val, 10, 16); err == nil && v > 0 {
						s := int16(v)
						access.StateID = &s
					}
				}

				if val := q.Get("lga_id"); val != "" {
					if v, err := strconv.ParseInt(val, 10, 32); err == nil && v > 0 {
						l := int32(v)
						access.LgaID = &l
					}
				}

				if val := q.Get("ward_id"); val != "" {
					if v, err := strconv.ParseInt(val, 10, 32); err == nil && v > 0 {
						wID := int32(v)
						access.WardID = &wID
					}
				}
			} else if accessChecker != nil {
				// Paid members need an election group ID so we know which election they paid for.
				if electionGroupID <= 0 {
					utilsInstance.RespondError(w, http.StatusBadRequest, "election_group_id is required")
					return
				}

				// Look up this user's paid access in the control center service.
				row, err := accessChecker.GetUserAccess(r.Context(), claims.UserID, partyID, electionGroupID)
				if err != nil {
					utilsInstance.RespondError(w, http.StatusInternalServerError, "Failed to verify control center access")
					return
				}

				// Make sure their access is active and not expired.
				if row != nil && row.IsActive && (!row.ExpiresAt.Valid || row.ExpiresAt.Time.After(time.Now())) {
					access = ControlCenterAccess{
						PartyID:         partyID,
						ElectionGroupID: electionGroupID,
						Scope:           row.Scope,
					}
					if row.StateID.Valid {
						v := row.StateID.Int16
						access.StateID = &v
					}
					if row.LgaID.Valid {
						v := row.LgaID.Int32
						access.LgaID = &v
					}
					if row.WardID.Valid {
						v := row.WardID.Int32
						access.WardID = &v
					}
					authorized = true
				}
			}

			// If they are still not allowed in, stop here.
			if !authorized {
				utilsInstance.RespondError(w, http.StatusForbidden, "You do not have permission to access this party control center")
				return
			}

			ctx := context.WithValue(r.Context(), ControlCenterAccessKey, access)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
