// Package room serves the rooms and invites API. Every handler here sits
// behind auth.RequireAuth, so the user id is always in the request context.
package room

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Avikshit28/DevRoom/internal/auth"
	"github.com/Avikshit28/DevRoom/internal/config"
	"github.com/Avikshit28/DevRoom/internal/db"
	"github.com/Avikshit28/DevRoom/internal/httpx"
	"github.com/Avikshit28/DevRoom/internal/token"
)

const (
	inviteTTL       = 24 * time.Hour
	maxTitleLen     = 120
	maxBodyBytes    = 4 << 10
	roleInterviewer = "interviewer"
)

// Languages the editor can start in. Kept here rather than in the database so
// adding one does not need a migration.
var languages = map[string]bool{
	"python": true, "javascript": true, "go": true, "java": true, "cpp": true,
}

// Roles that may be invited. The database CHECK also forbids interviewer, but
// rejecting it here gives a clear 400 instead of a constraint violation.
var invitableRoles = map[string]bool{"candidate": true, "observer": true}

type Handler struct {
	log         *slog.Logger
	pool        *pgxpool.Pool
	queries     *db.Queries
	frontendURL string
}

func NewHandler(log *slog.Logger, pool *pgxpool.Pool, cfg config.Config) *Handler {
	return &Handler{
		log:         log,
		pool:        pool,
		queries:     db.New(pool),
		frontendURL: cfg.FrontendURL,
	}
}

// roomDTO is what the API returns. It is built explicitly rather than by
// serialising db.Room, so internal columns cannot leak by accident.
type roomDTO struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Language  string    `json:"language"`
	CreatedAt time.Time `json:"created_at"`
	Role      string    `json:"role,omitempty"`
}

// Create makes a room and puts its creator in it as the interviewer.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		httpx.Unauthorized(w)
		return
	}

	var body struct {
		Title    string `json:"title"`
		Language string `json:"language"`
	}
	if err := decodeJSON(r, &body); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(body.Title)
	if title == "" || len(title) > maxTitleLen {
		http.Error(w, fmt.Sprintf("title is required and must be at most %d characters", maxTitleLen), http.StatusBadRequest)
		return
	}
	language := body.Language
	if language == "" {
		language = "python"
	}
	if !languages[language] {
		http.Error(w, "unsupported language", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// One transaction: a room with no interviewer in it would be unreachable.
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		h.fail(w, "begin tx", err)
		return
	}
	defer tx.Rollback(ctx)
	q := h.queries.WithTx(tx)

	room, err := q.CreateRoom(ctx, db.CreateRoomParams{
		CreatedBy: userID,
		Title:     title,
		Language:  language,
	})
	if err != nil {
		h.fail(w, "create room", err)
		return
	}

	err = q.AddParticipant(ctx, db.AddParticipantParams{
		RoomID: room.ID,
		UserID: userID,
		Role:   roleInterviewer,
	})
	if err != nil {
		h.fail(w, "add creator as interviewer", err)
		return
	}

	if err := tx.Commit(ctx); err != nil {
		h.fail(w, "commit create room", err)
		return
	}

	h.log.Info("room created", "room_id", room.ID, "user_id", userID)
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"room": roomDTO{
		ID:        room.ID,
		Title:     room.Title,
		Language:  room.Language,
		CreatedAt: room.CreatedAt,
		Role:      roleInterviewer,
	}})
}

// List returns the rooms this user takes part in, newest first.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		httpx.Unauthorized(w)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	rows, err := h.queries.ListRoomsForUser(ctx, userID)
	if err != nil {
		h.fail(w, "list rooms", err)
		return
	}

	// Build an empty slice, not nil: the client should get [] rather than null.
	rooms := make([]roomDTO, 0, len(rows))
	for _, row := range rows {
		rooms = append(rooms, roomDTO{
			ID:        row.ID,
			Title:     row.Title,
			Language:  row.Language,
			CreatedAt: row.CreatedAt,
			Role:      row.Role,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"rooms": rooms})
}

// Get returns one room, but only to a participant. Everyone else gets 404
// rather than 403, so room ids cannot be probed for existence.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		httpx.Unauthorized(w)
		return
	}

	roomID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.NotFound(w)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	role, err := h.queries.GetParticipantRole(ctx, db.GetParticipantRoleParams{
		RoomID: roomID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.NotFound(w)
			return
		}
		h.fail(w, "get participant role", err)
		return
	}

	room, err := h.queries.GetRoom(ctx, roomID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.NotFound(w)
			return
		}
		h.fail(w, "get room", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"room": roomDTO{
		ID:        room.ID,
		Title:     room.Title,
		Language:  room.Language,
		CreatedAt: room.CreatedAt,
		Role:      role,
	}})
}

// CreateInvite issues a single-use join link. Only the interviewer may invite.
func (h *Handler) CreateInvite(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		httpx.Unauthorized(w)
		return
	}

	var body struct {
		Role string `json:"role"`
	}
	if err := decodeJSON(r, &body); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if !invitableRoles[body.Role] {
		http.Error(w, "role must be candidate or observer", http.StatusBadRequest)
		return
	}

	roomID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.NotFound(w)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	role, err := h.queries.GetParticipantRole(ctx, db.GetParticipantRoleParams{
		RoomID: roomID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.NotFound(w) // not a participant: do not confirm the room exists
			return
		}
		h.fail(w, "get participant role", err)
		return
	}
	if role != roleInterviewer {
		http.Error(w, "only the interviewer can invite", http.StatusForbidden)
		return
	}

	raw, hash, err := token.New()
	if err != nil {
		h.fail(w, "generate invite token", err)
		return
	}

	invite, err := h.queries.CreateInvite(ctx, db.CreateInviteParams{
		RoomID:    roomID,
		Role:      body.Role,
		TokenHash: hash,
		CreatedBy: userID,
		ExpiresAt: time.Now().Add(inviteTTL),
	})
	if err != nil {
		h.fail(w, "create invite", err)
		return
	}

	h.log.Info("invite created", "room_id", roomID, "role", body.Role)
	// The raw token exists only in this response; only its hash is stored.
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{
		"url":        h.frontendURL + "/join/" + raw,
		"expires_at": invite.ExpiresAt,
	})
}

// AcceptInvite consumes a link and joins the room, in one transaction.
func (h *Handler) AcceptInvite(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		httpx.Unauthorized(w)
		return
	}

	rawToken := r.PathValue("token")
	if rawToken == "" {
		httpx.NotFound(w)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	tx, err := h.pool.Begin(ctx)
	if err != nil {
		h.fail(w, "begin tx", err)
		return
	}
	defer tx.Rollback(ctx)
	q := h.queries.WithTx(tx)

	// Consuming and joining must commit together: a consumed invite that did
	// not join would lock the person out with no way back in.
	invite, err := q.ConsumeInvite(ctx, db.ConsumeInviteParams{
		TokenHash: token.Hash(rawToken),
		UsedBy:    uuid.NullUUID{UUID: userID, Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.NotFound(w) // invalid, already used, or expired
			return
		}
		h.fail(w, "consume invite", err)
		return
	}

	err = q.JoinRoom(ctx, db.JoinRoomParams{
		RoomID: invite.RoomID,
		UserID: userID,
		Role:   invite.Role,
	})
	if err != nil {
		h.fail(w, "join room", err)
		return
	}

	if err := tx.Commit(ctx); err != nil {
		h.fail(w, "commit accept invite", err)
		return
	}

	h.log.Info("invite accepted", "room_id", invite.RoomID, "user_id", userID, "role", invite.Role)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"room_id": invite.RoomID,
		"role":    invite.Role,
	})
}

// --- helpers ---------------------------------------------------------------

// decodeJSON reads a capped, strict JSON body.
func decodeJSON(r *http.Request, dst any) error {
	// A nil ResponseWriter is fine here: MaxBytesReader only uses it to abort
	// the connection on overflow, which it skips when there is none.
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// fail logs the real error and tells the client nothing about it.
func (h *Handler) fail(w http.ResponseWriter, what string, err error) {
	h.log.Error(what+" failed", "err", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
