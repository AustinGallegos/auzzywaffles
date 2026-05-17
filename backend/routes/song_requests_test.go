package routes_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	dbpkg "github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

type songRequestFakeStore struct {
	session          sqlc.Session
	sessionErr       error
	user             sqlc.User
	alreadyPlayed    bool
	alreadyPlayedErr error
	requests         []dbpkg.SongRequestParams
	createRequestErr error
	debits          []sqlc.DebitUserBalanceIfSufficientParams
	debitErr        error
	transactions     []sqlc.CreateTransactionParams
	transactionErr   error
}

func (f *songRequestFakeStore) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	if f.sessionErr != nil {
		return sqlc.Session{}, f.sessionErr
	}
	return f.session, nil
}

func (f *songRequestFakeStore) SongAlreadyPlayed(ctx context.Context, spotifyTrackID string) (bool, error) {
	if f.alreadyPlayedErr != nil {
		return false, f.alreadyPlayedErr
	}
	return f.alreadyPlayed, nil
}

func (f *songRequestFakeStore) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return nil, nil
}

func (f *songRequestFakeStore) DebitUserBalanceIfSufficientTx(ctx context.Context, tx *sql.Tx, arg sqlc.DebitUserBalanceIfSufficientParams) (sqlc.User, error) {
	if f.debitErr != nil {
		return sqlc.User{}, f.debitErr
	}
	f.debits = append(f.debits, arg)
	f.user.Balance -= arg.Balance
	return f.user, nil
}

func (f *songRequestFakeStore) CreateTransactionTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error) {
	if f.transactionErr != nil {
		return sqlc.Transaction{}, f.transactionErr
	}
	f.transactions = append(f.transactions, arg)
	return sqlc.Transaction{}, nil
}

func (f *songRequestFakeStore) CreateSongRequestTx(ctx context.Context, tx *sql.Tx, arg dbpkg.SongRequestParams) error {
	if f.createRequestErr != nil {
		return f.createRequestErr
	}
	f.requests = append(f.requests, arg)
	return nil
}

func TestSubmitSongRequestSuccess(t *testing.T) {
	t.Parallel()

	store := &songRequestFakeStore{
		session: sqlc.Session{UserID: 7},
		user:    sqlc.User{ID: 7, Balance: 200},
	}
	body := `{"spotifyTrackId":"track-1","name":"Cruel Summer","artists":["Taylor Swift"],"albumName":"Lover","imageUrl":"https://image.example/cover.jpg","externalUrl":"https://open.spotify.com/track/track-1","quantity":1}`
	c, w := makeRequest(http.MethodPost, "/song-requests", body, &http.Cookie{Name: "session_token", Value: "token"})

	routes.SubmitSongRequest(c, store)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if len(store.requests) != 1 {
		t.Fatalf("expected 1 song request, got %d", len(store.requests))
	}
	if store.requests[0].UserID != 7 || store.requests[0].SpotifyTrackID != "track-1" {
		t.Fatalf("unexpected song request params: %+v", store.requests[0])
	}
	if store.requests[0].ArtistNames != "Taylor Swift" {
		t.Fatalf("artist names = %q", store.requests[0].ArtistNames)
	}
	if len(store.debits) != 1 || store.debits[0].Balance != 50 {
		t.Fatalf("unexpected debits: %#v", store.debits)
	}
	if len(store.transactions) != 1 {
		t.Fatalf("expected 1 transaction, got %d", len(store.transactions))
	}
	if store.transactions[0].Type != routes.TransactionTypeSongRequest || store.transactions[0].Amount != -50 {
		t.Fatalf("unexpected transaction params: %+v", store.transactions[0])
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp["balance"].(float64) != 150 {
		t.Fatalf("balance = %v, want 150", resp["balance"])
	}
}

func TestSubmitSongRequestRejectsMissingFields(t *testing.T) {
	t.Parallel()

	store := &songRequestFakeStore{session: sqlc.Session{UserID: 7}, user: sqlc.User{ID: 7, Balance: 200}}
	body := `{"spotifyTrackId":"","name":"Cruel Summer","artists":[],"albumName":"Lover","externalUrl":"","quantity":1}`
	c, w := makeRequest(http.MethodPost, "/song-requests", body, &http.Cookie{Name: "session_token", Value: "token"})

	routes.SubmitSongRequest(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestSubmitSongRequestRejectsMissingSessionCookie(t *testing.T) {
	t.Parallel()

	store := &songRequestFakeStore{}
	body := `{"spotifyTrackId":"track-1","name":"Cruel Summer","artists":["Taylor Swift"],"albumName":"Lover","externalUrl":"https://open.spotify.com/track/track-1","quantity":1}`
	c, w := makeRequest(http.MethodPost, "/song-requests", body)

	routes.SubmitSongRequest(c, store)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestSubmitSongRequestRejectsInvalidSession(t *testing.T) {
	t.Parallel()

	store := &songRequestFakeStore{sessionErr: sql.ErrNoRows}
	body := `{"spotifyTrackId":"track-1","name":"Cruel Summer","artists":["Taylor Swift"],"albumName":"Lover","externalUrl":"https://open.spotify.com/track/track-1","quantity":1}`
	c, w := makeRequest(http.MethodPost, "/song-requests", body, &http.Cookie{Name: "session_token", Value: "token"})

	routes.SubmitSongRequest(c, store)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestSubmitSongRequestAllowsDuplicates(t *testing.T) {
	t.Parallel()

	store := &songRequestFakeStore{session: sqlc.Session{UserID: 7}, user: sqlc.User{ID: 7, Balance: 200}}
	body := `{"spotifyTrackId":"track-1","name":"Cruel Summer","artists":["Taylor Swift"],"albumName":"Lover","externalUrl":"https://open.spotify.com/track/track-1","quantity":1}`

	c1, w1 := makeRequest(http.MethodPost, "/song-requests", body, &http.Cookie{Name: "session_token", Value: "token"})
	routes.SubmitSongRequest(c1, store)
	if w1.Code != http.StatusOK {
		t.Fatalf("first status = %d, want %d", w1.Code, http.StatusOK)
	}

	c2, w2 := makeRequest(http.MethodPost, "/song-requests", body, &http.Cookie{Name: "session_token", Value: "token"})
	routes.SubmitSongRequest(c2, store)
	if w2.Code != http.StatusOK {
		t.Fatalf("second status = %d, want %d", w2.Code, http.StatusOK)
	}

	if len(store.requests) != 2 {
		t.Fatalf("expected 2 persisted duplicates, got %d", len(store.requests))
	}
}

func TestSubmitSongRequestReturnsServerErrorOnInsertFailure(t *testing.T) {
	t.Parallel()

	store := &songRequestFakeStore{
		session:          sqlc.Session{UserID: 7},
		user:             sqlc.User{ID: 7, Balance: 200},
		createRequestErr: errors.New("boom"),
	}
	body := `{"spotifyTrackId":"track-1","name":"Cruel Summer","artists":["Taylor Swift"],"albumName":"Lover","externalUrl":"https://open.spotify.com/track/track-1","quantity":1}`
	c, w := makeRequest(http.MethodPost, "/song-requests", body, &http.Cookie{Name: "session_token", Value: "token"})

	routes.SubmitSongRequest(c, store)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusInternalServerError)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp["error"] != "Failed to submit song request" {
		t.Fatalf("unexpected error response: %#v", resp)
	}
}

func TestSubmitSongRequestRejectsInsufficientBalance(t *testing.T) {
	t.Parallel()

	store := &songRequestFakeStore{
		session: sqlc.Session{UserID: 7},
		user:    sqlc.User{ID: 7, Balance: 40},
		debitErr: dbpkg.ErrInsufficientFunds,
	}
	body := `{"spotifyTrackId":"track-1","name":"Cruel Summer","artists":["Taylor Swift"],"albumName":"Lover","externalUrl":"https://open.spotify.com/track/track-1","quantity":1}`
	c, w := makeRequest(http.MethodPost, "/song-requests", body, &http.Cookie{Name: "session_token", Value: "token"})

	routes.SubmitSongRequest(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp["error"] != "Insufficient balance" {
		t.Fatalf("unexpected error response: %#v", resp)
	}
}

func TestSubmitSongRequestRejectsPlayedTrack(t *testing.T) {
	t.Parallel()

	store := &songRequestFakeStore{
		session:       sqlc.Session{UserID: 7},
		user:          sqlc.User{ID: 7, Balance: 500},
		alreadyPlayed: true,
	}
	body := `{"spotifyTrackId":"track-1","name":"Cruel Summer","artists":["Taylor Swift"],"albumName":"Lover","externalUrl":"https://open.spotify.com/track/track-1","quantity":1}`
	c, w := makeRequest(http.MethodPost, "/song-requests", body, &http.Cookie{Name: "session_token", Value: "token"})

	routes.SubmitSongRequest(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
	if len(store.requests) != 0 {
		t.Fatalf("expected no song requests to be created, got %d", len(store.requests))
	}
	if len(store.debits) != 0 {
		t.Fatalf("expected no debits, got %#v", store.debits)
	}
	if len(store.transactions) != 0 {
		t.Fatalf("expected no transactions, got %#v", store.transactions)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp["error"] != "Track has already been played" {
		t.Fatalf("unexpected error response: %#v", resp)
	}
}

func TestSubmitSongRequestReturnsServerErrorOnPlayedCheckFailure(t *testing.T) {
	t.Parallel()

	store := &songRequestFakeStore{
		session:          sqlc.Session{UserID: 7},
		user:             sqlc.User{ID: 7, Balance: 500},
		alreadyPlayedErr: errors.New("boom"),
	}
	body := `{"spotifyTrackId":"track-1","name":"Cruel Summer","artists":["Taylor Swift"],"albumName":"Lover","externalUrl":"https://open.spotify.com/track/track-1","quantity":1}`
	c, w := makeRequest(http.MethodPost, "/song-requests", body, &http.Cookie{Name: "session_token", Value: "token"})

	routes.SubmitSongRequest(c, store)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusInternalServerError)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp["error"] != "Failed to validate song request" {
		t.Fatalf("unexpected error response: %#v", resp)
	}
}

func TestSubmitSongRequestReturnsServerErrorOnTransactionFailure(t *testing.T) {
	t.Parallel()

	store := &songRequestFakeStore{
		session:        sqlc.Session{UserID: 7},
		user:           sqlc.User{ID: 7, Balance: 200},
		transactionErr: errors.New("boom"),
	}
	body := `{"spotifyTrackId":"track-1","name":"Cruel Summer","artists":["Taylor Swift"],"albumName":"Lover","externalUrl":"https://open.spotify.com/track/track-1","quantity":1}`
	c, w := makeRequest(http.MethodPost, "/song-requests", body, &http.Cookie{Name: "session_token", Value: "token"})

	routes.SubmitSongRequest(c, store)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusInternalServerError)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp["error"] != "Failed to record transaction" {
		t.Fatalf("unexpected error response: %#v", resp)
	}
}

func TestSubmitSongRequestSupportsQuantity(t *testing.T) {
	t.Parallel()

	store := &songRequestFakeStore{
		session: sqlc.Session{UserID: 7},
		user:    sqlc.User{ID: 7, Balance: 500},
	}
	body := `{"spotifyTrackId":"track-1","name":"Cruel Summer","artists":["Taylor Swift"],"albumName":"Lover","externalUrl":"https://open.spotify.com/track/track-1","quantity":3}`
	c, w := makeRequest(http.MethodPost, "/song-requests", body, &http.Cookie{Name: "session_token", Value: "token"})

	routes.SubmitSongRequest(c, store)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if len(store.requests) != 3 {
		t.Fatalf("expected 3 song requests, got %d", len(store.requests))
	}
	if len(store.debits) != 1 || store.debits[0].Balance != 150 {
		t.Fatalf("unexpected debits: %#v", store.debits)
	}
	if len(store.transactions) != 1 || store.transactions[0].Amount != -150 {
		t.Fatalf("unexpected transactions: %#v", store.transactions)
	}
}

func TestSubmitSongRequestRejectsInvalidQuantity(t *testing.T) {
	t.Parallel()

	store := &songRequestFakeStore{
		session: sqlc.Session{UserID: 7},
		user:    sqlc.User{ID: 7, Balance: 500},
	}
	body := `{"spotifyTrackId":"track-1","name":"Cruel Summer","artists":["Taylor Swift"],"albumName":"Lover","externalUrl":"https://open.spotify.com/track/track-1","quantity":0}`
	c, w := makeRequest(http.MethodPost, "/song-requests", body, &http.Cookie{Name: "session_token", Value: "token"})

	routes.SubmitSongRequest(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}
