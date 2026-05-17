package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
)

const (
	notificationResultWin    = "win"
	notificationResultLoss   = "loss"
	notificationResultRefund = "refund"
)

type Store struct {
	*sqlc.Queries
	db *sql.DB
}

type SongRequestParams struct {
	UserID         int32
	SpotifyTrackID string
	TrackName      string
	ArtistNames    string
	AlbumName      string
	ImageURL       string
	ExternalURL    string
}

var (
	ErrInvalidWinnerSide   = errors.New("invalid winner side")
	ErrEventAlreadyPaidOut = errors.New("event already paid out")
	ErrInsufficientFunds   = errors.New("insufficient funds")
	ErrDB                  = errors.New("db error")
)

type DBError struct {
	Op  string
	Err error
}

func (e *DBError) Error() string        { return fmt.Sprintf("%s: %v", e.Op, e.Err) }
func (e *DBError) Unwrap() error        { return e.Err }
func (e *DBError) Is(target error) bool { return target == ErrDB }

func wrapDBError(op string, err error) error {
	if err == nil {
		return nil
	}
	return &DBError{Op: op, Err: err}
}

func NewStore(db *sql.DB) *Store {
	return &Store{
		Queries: sqlc.New(db),
		db:      db,
	}
}

func toEvent(
	id int32,
	name string,
	description sql.NullString,
	start time.Time,
	end time.Time,
	winner sql.NullString,
	sideA string,
	sideB string,
	sideAColor string,
	sideBColor string,
) sqlc.Event {
	return sqlc.Event{
		ID:          id,
		Name:        name,
		Description: description,
		StartTime:   start,
		EndTime:     end,
		Winner:      winner,
		SideA:       sideA,
		SideB:       sideB,
		SideAColor:  sideAColor,
		SideBColor:  sideBColor,
	}
}

func (s *Store) GetEvent(ctx context.Context, id int32) (sqlc.Event, error) {
	row, err := s.Queries.GetEvent(ctx, id)
	if err != nil {
		return sqlc.Event{}, err
	}
	return toEvent(row.ID, row.Name, row.Description, row.StartTime, row.EndTime, row.Winner, row.SideA, row.SideB, row.SideAColor, row.SideBColor), nil
}

func (s *Store) GetActiveEvent(ctx context.Context) (sqlc.Event, error) {
	row, err := s.Queries.GetActiveEvent(ctx)
	if err != nil {
		return sqlc.Event{}, err
	}
	return toEvent(row.ID, row.Name, row.Description, row.StartTime, row.EndTime, row.Winner, row.SideA, row.SideB, row.SideAColor, row.SideBColor), nil
}

func (s *Store) ListActiveEvents(ctx context.Context, arg sqlc.ListActiveEventsParams) ([]sqlc.Event, error) {
	rows, err := s.Queries.ListActiveEvents(ctx, arg)
	if err != nil {
		return nil, err
	}
	items := make([]sqlc.Event, 0, len(rows))
	for _, row := range rows {
		items = append(items, toEvent(row.ID, row.Name, row.Description, row.StartTime, row.EndTime, row.Winner, row.SideA, row.SideB, row.SideAColor, row.SideBColor))
	}
	return items, nil
}

func (s *Store) ListPreviousEvents(ctx context.Context, arg sqlc.ListPreviousEventsParams) ([]sqlc.Event, error) {
	rows, err := s.Queries.ListPreviousEvents(ctx, arg)
	if err != nil {
		return nil, err
	}
	items := make([]sqlc.Event, 0, len(rows))
	for _, row := range rows {
		items = append(items, toEvent(row.ID, row.Name, row.Description, row.StartTime, row.EndTime, row.Winner, row.SideA, row.SideB, row.SideAColor, row.SideBColor))
	}
	return items, nil
}

func (s *Store) ListUpcomingEvents(ctx context.Context, arg sqlc.ListUpcomingEventsParams) ([]sqlc.Event, error) {
	rows, err := s.Queries.ListUpcomingEvents(ctx, arg)
	if err != nil {
		return nil, err
	}
	items := make([]sqlc.Event, 0, len(rows))
	for _, row := range rows {
		items = append(items, toEvent(row.ID, row.Name, row.Description, row.StartTime, row.EndTime, row.Winner, row.SideA, row.SideB, row.SideAColor, row.SideBColor))
	}
	return items, nil
}

func (s *Store) ListEventsWithUserActiveBets(ctx context.Context, userID int32) ([]sqlc.Event, error) {
	rows, err := s.Queries.ListEventsWithUserActiveBets(ctx, userID)
	if err != nil {
		return nil, err
	}
	items := make([]sqlc.Event, 0, len(rows))
	for _, row := range rows {
		items = append(items, toEvent(row.ID, row.Name, row.Description, row.StartTime, row.EndTime, row.Winner, row.SideA, row.SideB, row.SideAColor, row.SideBColor))
	}
	return items, nil
}

func (s *Store) ListEventsWithUserSettledBets(ctx context.Context, userID int32) ([]sqlc.Event, error) {
	rows, err := s.Queries.ListEventsWithUserSettledBets(ctx, userID)
	if err != nil {
		return nil, err
	}
	items := make([]sqlc.Event, 0, len(rows))
	for _, row := range rows {
		items = append(items, toEvent(row.ID, row.Name, row.Description, row.StartTime, row.EndTime, row.Winner, row.SideA, row.SideB, row.SideAColor, row.SideBColor))
	}
	return items, nil
}

func (s *Store) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	tx, err := s.db.BeginTx(ctx, opts)
	if err != nil {
		return nil, wrapDBError("begin transaction", err)
	}
	return tx, nil
}

func (s *Store) HasActiveEvent(ctx context.Context) (bool, error) {
	exists, err := s.Queries.HasActiveEvent(ctx)
	if err != nil {
		return false, wrapDBError("check active event existence", err)
	}
	return exists, nil
}

func (s *Store) SetActiveEventEndTimeSoon(ctx context.Context) (int32, error) {
	eventID, err := s.Queries.SetActiveEventEndTimeSoon(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, sql.ErrNoRows
		}
		return 0, wrapDBError("set active event end time soon", err)
	}
	return eventID, nil
}

func (s *Store) EndActiveEventNow(ctx context.Context) (int32, error) {
	eventID, err := s.Queries.EndActiveEventNow(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, sql.ErrNoRows
		}
		return 0, wrapDBError("end active event now", err)
	}
	return eventID, nil
}

func (s *Store) AddThirtySecondsToActiveEventEndTime(ctx context.Context) (int32, error) {
	eventID, err := s.Queries.AddThirtySecondsToActiveEventEndTime(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, sql.ErrNoRows
		}
		return 0, wrapDBError("add thirty seconds to active event end time", err)
	}
	return eventID, nil
}

func (s *Store) SongSearchEnabled(ctx context.Context) (bool, error) {
	enabled, err := s.Queries.GetHomepageSongSearchEnabled(ctx)
	if err != nil {
		return false, wrapDBError("get song search enabled", err)
	}
	return enabled, nil
}

func (s *Store) SetSongSearchEnabled(ctx context.Context, enabled bool) error {
	if err := s.Queries.SetHomepageSongSearchEnabled(ctx, enabled); err != nil {
		return wrapDBError("set song search enabled", err)
	}
	return nil
}

func (s *Store) ClearSongRequests(ctx context.Context) error {
	if err := s.Queries.ClearSongRequests(ctx); err != nil {
		return wrapDBError("clear song requests", err)
	}
	return nil
}

func (s *Store) ClearPlayedSongRequests(ctx context.Context) error {
	if err := s.Queries.ClearPlayedSongRequests(ctx); err != nil {
		return wrapDBError("clear played song requests", err)
	}
	return nil
}

func (s *Store) SongAlreadyPlayed(ctx context.Context, spotifyTrackID string) (bool, error) {
	played, err := s.Queries.SongAlreadyPlayed(ctx, spotifyTrackID)
	if err != nil {
		return false, wrapDBError("check played song request", err)
	}
	return played, nil
}

func (s *Store) GetRandomSongRequest(ctx context.Context) (sqlc.GetRandomSongRequestRow, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return sqlc.GetRandomSongRequestRow{}, wrapDBError("begin transaction", err)
	}
	defer tx.Rollback()

	qtx := s.Queries.WithTx(tx)
	row, err := qtx.GetRandomSongRequest(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.GetRandomSongRequestRow{}, sql.ErrNoRows
		}
		return sqlc.GetRandomSongRequestRow{}, wrapDBError("get random song request", err)
	}

	if err := qtx.CreatePlayedSongRequest(ctx, sqlc.CreatePlayedSongRequestParams{
		SpotifyTrackID: row.SpotifyTrackID,
		TrackName:      row.TrackName,
		ArtistNames:    row.ArtistNames,
		AlbumName:      row.AlbumName,
	}); err != nil {
		return sqlc.GetRandomSongRequestRow{}, wrapDBError("create played song request", err)
	}

	if err := qtx.DeleteSongRequestsBySpotifyTrackID(ctx, row.SpotifyTrackID); err != nil {
		return sqlc.GetRandomSongRequestRow{}, wrapDBError("delete song requests by spotify track id", err)
	}

	if err := tx.Commit(); err != nil {
		return sqlc.GetRandomSongRequestRow{}, wrapDBError("commit random song request delete", err)
	}

	return row, nil
}

func (s *Store) CreateSongRequest(ctx context.Context, arg SongRequestParams) error {
	if err := s.Queries.CreateSongRequest(ctx, sqlc.CreateSongRequestParams{
		UserID:         arg.UserID,
		SpotifyTrackID: arg.SpotifyTrackID,
		TrackName:      arg.TrackName,
		ArtistNames:    arg.ArtistNames,
		AlbumName:      arg.AlbumName,
		ImageUrl:       arg.ImageURL,
		ExternalUrl:    arg.ExternalURL,
	}); err != nil {
		return wrapDBError("create song request", err)
	}
	return nil
}

func (s *Store) CreateSongRequestTx(ctx context.Context, tx *sql.Tx, arg SongRequestParams) error {
	if err := s.Queries.WithTx(tx).CreateSongRequest(ctx, sqlc.CreateSongRequestParams{
		UserID:         arg.UserID,
		SpotifyTrackID: arg.SpotifyTrackID,
		TrackName:      arg.TrackName,
		ArtistNames:    arg.ArtistNames,
		AlbumName:      arg.AlbumName,
		ImageUrl:       arg.ImageURL,
		ExternalUrl:    arg.ExternalURL,
	}); err != nil {
		return wrapDBError("create song request", err)
	}
	return nil
}

func (s *Store) CreateBetTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateBetParams) (sqlc.Bet, error) {
	bet, err := s.Queries.WithTx(tx).CreateBet(ctx, arg)
	if err != nil {
		return sqlc.Bet{}, wrapDBError("create bet", err)
	}
	return bet, nil
}

func (s *Store) CreateEventTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateEventParams) (sqlc.Event, error) {
	event, err := s.Queries.WithTx(tx).CreateEvent(ctx, arg)
	if err != nil {
		return sqlc.Event{}, wrapDBError("create event", err)
	}
	return sqlc.Event{
		ID:          event.ID,
		Name:        event.Name,
		Description: event.Description,
		StartTime:   event.StartTime,
		EndTime:     event.EndTime,
		Winner:      event.Winner,
		SideA:       event.SideA,
		SideB:       event.SideB,
		SideAColor:  event.SideAColor,
		SideBColor:  event.SideBColor,
	}, nil
}

func (s *Store) AddActiveEventPoolTx(ctx context.Context, tx *sql.Tx, arg sqlc.AddActiveEventPoolParams) (sqlc.ActiveEventPool, error) {
	pool, err := s.Queries.WithTx(tx).AddActiveEventPool(ctx, arg)
	if err != nil {
		return sqlc.ActiveEventPool{}, wrapDBError("add active event pool", err)
	}
	return pool, nil
}

func (s *Store) CreateActiveEventPoolTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateActiveEventPoolParams) (sqlc.ActiveEventPool, error) {
	pool, err := s.Queries.WithTx(tx).CreateActiveEventPool(ctx, arg)
	if err != nil {
		return sqlc.ActiveEventPool{}, wrapDBError("create active event pool", err)
	}
	return pool, nil
}

func (s *Store) AddUserBalanceTx(ctx context.Context, tx *sql.Tx, arg sqlc.AddUserBalanceParams) (sqlc.User, error) {
	// Credits, refunds, and payouts should use additive balance updates.
	// Debits must use DebitUserBalanceIfSufficientTx to avoid race windows.
	user, err := s.Queries.WithTx(tx).AddUserBalance(ctx, arg)
	if err != nil {
		return sqlc.User{}, wrapDBError("add user balance", err)
	}
	return user, nil
}

func (s *Store) DebitUserBalanceIfSufficientTx(ctx context.Context, tx *sql.Tx, arg sqlc.DebitUserBalanceIfSufficientParams) (sqlc.User, error) {
	user, err := s.Queries.WithTx(tx).DebitUserBalanceIfSufficient(ctx, arg)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.User{}, ErrInsufficientFunds
		}
		return sqlc.User{}, wrapDBError("debit user balance if sufficient", err)
	}
	return user, nil
}

func (s *Store) CreateTransactionTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error) {
	txn, err := s.Queries.WithTx(tx).CreateTransaction(ctx, arg)
	if err != nil {
		return sqlc.Transaction{}, wrapDBError("create transaction", err)
	}
	return txn, nil
}

func (s *Store) FinalizeEventPools(ctx context.Context, eventID int32) error {
	tx, err := s.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin finalize event pools tx: %w", err)
	}
	defer tx.Rollback()

	totals, err := s.Queries.WithTx(tx).ListActiveEventPoolTotals(ctx, eventID)
	if err != nil {
		return wrapDBError("list active event pool totals", err)
	}

	for _, t := range totals {
		if _, err := s.Queries.WithTx(tx).AddEventPoolTotal(ctx, sqlc.AddEventPoolTotalParams{
			EventID: eventID,
			Side:    t.Side,
			Amount:  t.Amount,
		}); err != nil {
			return wrapDBError("add event pool total", err)
		}
	}

	if err := s.Queries.WithTx(tx).DeleteActiveEventPools(ctx, eventID); err != nil {
		return wrapDBError("delete active event pools", err)
	}

	if err := tx.Commit(); err != nil {
		return wrapDBError("commit finalize event pools tx", err)
	}
	return nil
}

func (s *Store) PayoutEvent(ctx context.Context, eventID int32, winner string) error {
	event, err := s.Queries.GetEvent(ctx, eventID)
	if err != nil {
		return wrapDBError("get event", err)
	}
	if event.Winner.Valid {
		return ErrEventAlreadyPaidOut
	}
	if event.EndTime.After(time.Now()) {
		return fmt.Errorf("event is not over yet")
	}

	if err := s.FinalizeEventPools(ctx, eventID); err != nil {
		return fmt.Errorf("finalize event pools: %w", err)
	}

	if winner == "Draw" {
		tx, err := s.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin draw payout tx: %w", err)
		}
		defer tx.Rollback()

		qtx := s.Queries.WithTx(tx)

		bets, err := qtx.ListBetsByEvent(ctx, eventID)
		if err != nil {
			return wrapDBError("list bets by event", err)
		}

		notifications := make([]sqlc.CreateNotificationParams, 0, len(bets))

		for _, b := range bets {
			if _, err := qtx.AddUserBalance(ctx, sqlc.AddUserBalanceParams{ID: b.UserID, Balance: b.Amount}); err != nil {
				return wrapDBError("add user balance", err)
			}
			if _, err := qtx.CreateTransaction(ctx, sqlc.CreateTransactionParams{
				UserID:  b.UserID,
				Amount:  b.Amount,
				Type:    "Refund",
				EventID: sql.NullInt32{Int32: eventID, Valid: true},
				BetID:   sql.NullInt32{Int32: b.ID, Valid: true},
			}); err != nil {
				return wrapDBError("create transaction", err)
			}

			notifications = append(notifications, sqlc.CreateNotificationParams{
				UserID:    b.UserID,
				EventID:   b.EventID,
				BetID:     b.ID,
				Result:    notificationResultRefund,
				NetAmount: 0,
			})
		}

		for _, n := range notifications {
			if err := qtx.CreateNotification(ctx, n); err != nil {
				return wrapDBError("create notification", err)
			}
		}

		if err := qtx.SetEventWinner(ctx, sqlc.SetEventWinnerParams{ID: eventID, Winner: sql.NullString{String: winner, Valid: true}}); err != nil {
			return wrapDBError("set event winner", err)
		}
		if err := tx.Commit(); err != nil {
			return wrapDBError("commit payout tx", err)
		}
		return nil
	}

	totals, err := s.Queries.ListEventPoolTotals(ctx, eventID)
	if err != nil {
		return wrapDBError("list event pool totals", err)
	}
	var winTotal int64
	var totalPool int64
	found := false
	for _, t := range totals {
		totalPool += t.Amount
		if t.Side == winner {
			winTotal = t.Amount
			found = true
		}
	}
	if !found {
		return ErrInvalidWinnerSide
	}
	tx, err := s.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin payout tx: %w", err)
	}
	defer tx.Rollback()

	qtx := s.Queries.WithTx(tx)

	winnerBets, err := qtx.ListBetsByEventSide(ctx, sqlc.ListBetsByEventSideParams{EventID: eventID, Side: winner})
	if err != nil {
		return wrapDBError("list bets by event side", err)
	}

	var notifications []sqlc.CreateNotificationParams
	userPayouts := make(map[int32]int64)

	if winTotal > 0 {
		for _, b := range winnerBets {
			payout := (totalPool*b.Amount + winTotal - 1) / winTotal
			if _, err := qtx.AddUserBalance(ctx, sqlc.AddUserBalanceParams{ID: b.UserID, Balance: payout}); err != nil {
				return wrapDBError("add user balance", err)
			}
			userPayouts[b.UserID] += payout
			notifications = append(notifications, sqlc.CreateNotificationParams{
				UserID:    b.UserID,
				EventID:   b.EventID,
				BetID:     b.ID,
				Result:    notificationResultWin,
				NetAmount: payout - b.Amount,
			})
		}
	}

	for userID, payout := range userPayouts {
		if _, err := qtx.CreateTransaction(ctx, sqlc.CreateTransactionParams{
			UserID:  userID,
			Amount:  payout,
			Type:    "Win",
			EventID: sql.NullInt32{Int32: eventID, Valid: true},
			BetID:   sql.NullInt32{Valid: false},
		}); err != nil {
			return wrapDBError("create transaction", err)
		}
	}

	for _, total := range totals {
		if total.Side == winner {
			continue
		}
		losingBets, err := qtx.ListBetsByEventSide(ctx, sqlc.ListBetsByEventSideParams{EventID: eventID, Side: total.Side})
		if err != nil {
			return wrapDBError("list bets by event side", err)
		}
		for _, b := range losingBets {
			notifications = append(notifications, sqlc.CreateNotificationParams{
				UserID:    b.UserID,
				EventID:   b.EventID,
				BetID:     b.ID,
				Result:    notificationResultLoss,
				NetAmount: -b.Amount,
			})
		}
	}

	for _, n := range notifications {
		if err := qtx.CreateNotification(ctx, n); err != nil {
			return wrapDBError("create notification", err)
		}
	}

	if err := qtx.SetEventWinner(ctx, sqlc.SetEventWinnerParams{ID: eventID, Winner: sql.NullString{String: winner, Valid: true}}); err != nil {
		return wrapDBError("set event winner", err)
	}
	if err := tx.Commit(); err != nil {
		return wrapDBError("commit payout tx", err)
	}
	return nil
}

func (s *Store) EndActiveStreamSessionAndRecordWinners(ctx context.Context) (sqlc.StreamSession, int, error) {
	tx, err := s.BeginTx(ctx, nil)
	if err != nil {
		return sqlc.StreamSession{}, 0, fmt.Errorf("begin end stream session tx: %w", err)
	}
	defer tx.Rollback()

	qtx := s.Queries.WithTx(tx)
	streamSession, err := qtx.EndActiveStreamSession(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.StreamSession{}, 0, sql.ErrNoRows
		}
		return sqlc.StreamSession{}, 0, wrapDBError("end active stream session", err)
	}

	winnerUserIDs, err := qtx.ListStreamSessionWinningUsers(ctx, streamSession.ID)
	if err != nil {
		return sqlc.StreamSession{}, 0, wrapDBError("list stream session winners", err)
	}

	for _, userID := range winnerUserIDs {
		if err := qtx.CreateStreamSessionWinner(ctx, sqlc.CreateStreamSessionWinnerParams{
			StreamSessionID: streamSession.ID,
			UserID:          userID,
		}); err != nil {
			return sqlc.StreamSession{}, 0, wrapDBError("create stream session winner", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return sqlc.StreamSession{}, 0, wrapDBError("commit end stream session tx", err)
	}

	return streamSession, len(winnerUserIDs), nil
}
