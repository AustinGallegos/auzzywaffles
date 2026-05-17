package routes

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type twitchAuthFakeQueries struct {
	getUserByTwitchID func(context.Context, string) (sqlc.User, error)
	createUser        func(context.Context, sqlc.CreateUserParams) (sqlc.User, error)
	updateUser        func(context.Context, sqlc.UpdateUserFromTwitchParams) error
	addBalance        func(context.Context, sqlc.AddUserBalanceParams) (sqlc.User, error)
	createTx          func(context.Context, sqlc.CreateTransactionParams) (sqlc.Transaction, error)
	createSession     func(context.Context, sqlc.CreateSessionParams) (sqlc.Session, error)
}

func (f *twitchAuthFakeQueries) GetUserByTwitchID(ctx context.Context, twitchID string) (sqlc.User, error) {
	return f.getUserByTwitchID(ctx, twitchID)
}

func (f *twitchAuthFakeQueries) CreateUser(ctx context.Context, arg sqlc.CreateUserParams) (sqlc.User, error) {
	return f.createUser(ctx, arg)
}

func (f *twitchAuthFakeQueries) UpdateUserFromTwitch(ctx context.Context, arg sqlc.UpdateUserFromTwitchParams) error {
	return f.updateUser(ctx, arg)
}

func (f *twitchAuthFakeQueries) AddUserBalance(ctx context.Context, arg sqlc.AddUserBalanceParams) (sqlc.User, error) {
	return f.addBalance(ctx, arg)
}

func (f *twitchAuthFakeQueries) CreateTransaction(ctx context.Context, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error) {
	return f.createTx(ctx, arg)
}

func (f *twitchAuthFakeQueries) CreateSession(ctx context.Context, arg sqlc.CreateSessionParams) (sqlc.Session, error) {
	return f.createSession(ctx, arg)
}

func TestTwitchAuthCallbackMissingStateOrCode(t *testing.T) {
	cases := []string{
		"/auth/twitch/callback?state=abc",
		"/auth/twitch/callback?code=abc",
	}

	for _, path := range cases {
		path := path
		t.Run(path, func(t *testing.T) {
			c, w := makeGinRequest(http.MethodGet, path)
			TwitchAuthCallback(c, nil, TwitchConfig{}, CookieConfig{})
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestTwitchAuthCallbackExchangeFailure(t *testing.T) {
	origExchange := twitchCodeExchange
	origLookup := twitchUserLookup
	twitchCodeExchange = func(ctx context.Context, cfg TwitchConfig, code string) (string, error) {
		return "", errors.New("boom")
	}
	twitchUserLookup = func(ctx context.Context, clientID, accessToken string) (twitchUser, error) {
		return twitchUser{}, nil
	}
	t.Cleanup(func() {
		twitchCodeExchange = origExchange
		twitchUserLookup = origLookup
	})

	c, w := makeGinRequest(http.MethodGet, "/auth/twitch/callback?state=s1&code=c1")
	c.Request.AddCookie(&http.Cookie{Name: twitchStateCookie, Value: "s1"})

	TwitchAuthCallback(c, nil, TwitchConfig{}, CookieConfig{})
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadGateway)
	}
}

func TestTwitchAuthCallbackFetchFailure(t *testing.T) {
	origExchange := twitchCodeExchange
	origLookup := twitchUserLookup
	twitchCodeExchange = func(ctx context.Context, cfg TwitchConfig, code string) (string, error) {
		return "token", nil
	}
	twitchUserLookup = func(ctx context.Context, clientID, accessToken string) (twitchUser, error) {
		return twitchUser{}, errors.New("boom")
	}
	t.Cleanup(func() {
		twitchCodeExchange = origExchange
		twitchUserLookup = origLookup
	})

	c, w := makeGinRequest(http.MethodGet, "/auth/twitch/callback?state=s1&code=c1")
	c.Request.AddCookie(&http.Cookie{Name: twitchStateCookie, Value: "s1"})

	TwitchAuthCallback(c, nil, TwitchConfig{}, CookieConfig{})
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadGateway)
	}
}

func TestTwitchAuthCallbackInvalidProfile(t *testing.T) {
	origExchange := twitchCodeExchange
	origLookup := twitchUserLookup
	twitchCodeExchange = func(ctx context.Context, cfg TwitchConfig, code string) (string, error) {
		return "token", nil
	}
	twitchUserLookup = func(ctx context.Context, clientID, accessToken string) (twitchUser, error) {
		return twitchUser{DisplayName: "ValidName", ID: "", Login: ""}, nil
	}
	t.Cleanup(func() {
		twitchCodeExchange = origExchange
		twitchUserLookup = origLookup
	})

	c, w := makeGinRequest(http.MethodGet, "/auth/twitch/callback?state=s1&code=c1")
	c.Request.AddCookie(&http.Cookie{Name: twitchStateCookie, Value: "s1"})

	TwitchAuthCallback(c, nil, TwitchConfig{}, CookieConfig{})
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadGateway)
	}
}

func TestTwitchAuthCallbackCreatesNewUser(t *testing.T) {
	origExchange := twitchCodeExchange
	origLookup := twitchUserLookup
	twitchCodeExchange = func(ctx context.Context, cfg TwitchConfig, code string) (string, error) {
		return "token", nil
	}
	twitchUserLookup = func(ctx context.Context, clientID, accessToken string) (twitchUser, error) {
		return twitchUser{ID: "tw-1", Login: "twlogin", DisplayName: "ValidName"}, nil
	}
	t.Cleanup(func() {
		twitchCodeExchange = origExchange
		twitchUserLookup = origLookup
	})

	created := false
	balanceAdded := false
	txCreated := false
	sessionCreated := false

	queries := &twitchAuthFakeQueries{
		getUserByTwitchID: func(context.Context, string) (sqlc.User, error) {
			return sqlc.User{}, sql.ErrNoRows
		},
		createUser: func(ctx context.Context, arg sqlc.CreateUserParams) (sqlc.User, error) {
			created = true
			return sqlc.User{ID: 21}, nil
		},
		updateUser: func(context.Context, sqlc.UpdateUserFromTwitchParams) error {
			return nil
		},
		addBalance: func(context.Context, sqlc.AddUserBalanceParams) (sqlc.User, error) {
			balanceAdded = true
			return sqlc.User{ID: 21}, nil
		},
		createTx: func(context.Context, sqlc.CreateTransactionParams) (sqlc.Transaction, error) {
			txCreated = true
			return sqlc.Transaction{}, nil
		},
		createSession: func(context.Context, sqlc.CreateSessionParams) (sqlc.Session, error) {
			sessionCreated = true
			return sqlc.Session{}, nil
		},
	}

	c, w := makeGinRequest(http.MethodGet, "/auth/twitch/callback?state=s1&code=c1")
	c.Request.AddCookie(&http.Cookie{Name: twitchStateCookie, Value: "s1"})
	cfg := TwitchConfig{PostAuthURL: "http://frontend.example/success"}
	TwitchAuthCallback(c, queries, cfg, CookieConfig{})

	if w.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusSeeOther)
	}
	if !created || !balanceAdded || !txCreated || !sessionCreated {
		t.Fatalf("expected user creation flow and session creation to run")
	}
}

func TestTwitchAuthCallbackUpdatesExistingUser(t *testing.T) {
	origExchange := twitchCodeExchange
	origLookup := twitchUserLookup
	twitchCodeExchange = func(ctx context.Context, cfg TwitchConfig, code string) (string, error) {
		return "token", nil
	}
	twitchUserLookup = func(ctx context.Context, clientID, accessToken string) (twitchUser, error) {
		return twitchUser{ID: "tw-2", Login: "twlogin2", DisplayName: "ValidName"}, nil
	}
	t.Cleanup(func() {
		twitchCodeExchange = origExchange
		twitchUserLookup = origLookup
	})

	updated := false
	sessionCreated := false

	queries := &twitchAuthFakeQueries{
		getUserByTwitchID: func(context.Context, string) (sqlc.User, error) {
			return sqlc.User{ID: 99}, nil
		},
		createUser: func(context.Context, sqlc.CreateUserParams) (sqlc.User, error) {
			t.Fatalf("did not expect create user")
			return sqlc.User{}, nil
		},
		updateUser: func(context.Context, sqlc.UpdateUserFromTwitchParams) error {
			updated = true
			return nil
		},
		addBalance: func(context.Context, sqlc.AddUserBalanceParams) (sqlc.User, error) {
			t.Fatalf("did not expect add balance")
			return sqlc.User{}, nil
		},
		createTx: func(context.Context, sqlc.CreateTransactionParams) (sqlc.Transaction, error) {
			t.Fatalf("did not expect create tx")
			return sqlc.Transaction{}, nil
		},
		createSession: func(context.Context, sqlc.CreateSessionParams) (sqlc.Session, error) {
			sessionCreated = true
			return sqlc.Session{}, nil
		},
	}

	c, w := makeGinRequest(http.MethodGet, "/auth/twitch/callback?state=s1&code=c1")
	c.Request.AddCookie(&http.Cookie{Name: twitchStateCookie, Value: "s1"})
	TwitchAuthCallback(c, queries, TwitchConfig{}, CookieConfig{})

	if w.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusSeeOther)
	}
	if !updated || !sessionCreated {
		t.Fatalf("expected update + session creation")
	}
}

func TestTwitchAuthCallbackSessionFailure(t *testing.T) {
	origExchange := twitchCodeExchange
	origLookup := twitchUserLookup
	twitchCodeExchange = func(ctx context.Context, cfg TwitchConfig, code string) (string, error) {
		return "token", nil
	}
	twitchUserLookup = func(ctx context.Context, clientID, accessToken string) (twitchUser, error) {
		return twitchUser{ID: "tw-2", Login: "twlogin2", DisplayName: "ValidName"}, nil
	}
	t.Cleanup(func() {
		twitchCodeExchange = origExchange
		twitchUserLookup = origLookup
	})

	queries := &twitchAuthFakeQueries{
		getUserByTwitchID: func(context.Context, string) (sqlc.User, error) {
			return sqlc.User{ID: 99}, nil
		},
		createUser: func(context.Context, sqlc.CreateUserParams) (sqlc.User, error) {
			return sqlc.User{}, nil
		},
		updateUser: func(context.Context, sqlc.UpdateUserFromTwitchParams) error {
			return nil
		},
		addBalance: func(context.Context, sqlc.AddUserBalanceParams) (sqlc.User, error) {
			return sqlc.User{}, nil
		},
		createTx: func(context.Context, sqlc.CreateTransactionParams) (sqlc.Transaction, error) {
			return sqlc.Transaction{}, nil
		},
		createSession: func(context.Context, sqlc.CreateSessionParams) (sqlc.Session, error) {
			return sqlc.Session{}, errors.New("nope")
		},
	}

	c, w := makeGinRequest(http.MethodGet, "/auth/twitch/callback?state=s1&code=c1")
	c.Request.AddCookie(&http.Cookie{Name: twitchStateCookie, Value: "s1"})
	TwitchAuthCallback(c, queries, TwitchConfig{}, CookieConfig{})

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusInternalServerError)
	}
}

func TestExchangeTwitchCodeAndFetchTwitchUser(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth2/token", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"token-123"}`))
	})
	mux.HandleFunc("/helix/users", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"tw-9","login":"user9","display_name":"ValidName"}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	origTokenURL := twitchTokenURL
	origUsersURL := twitchUsersURL
	twitchTokenURL = srv.URL + "/oauth2/token"
	twitchUsersURL = srv.URL + "/helix/users"
	t.Cleanup(func() {
		twitchTokenURL = origTokenURL
		twitchUsersURL = origUsersURL
	})

	token, err := exchangeTwitchCode(context.Background(), TwitchConfig{
		ClientID:     "cid",
		ClientSecret: "secret",
		RedirectURI:  "http://localhost/callback",
	}, "code-1")
	if err != nil {
		t.Fatalf("exchange code failed: %v", err)
	}
	if token != "token-123" {
		t.Fatalf("token = %q, want token-123", token)
	}

	user, err := fetchTwitchUser(context.Background(), "cid", token)
	if err != nil {
		t.Fatalf("fetch user failed: %v", err)
	}
	if user.ID != "tw-9" || user.Login != "user9" {
		t.Fatalf("unexpected user %+v", user)
	}
}

func makeGinRequest(method, path string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req, _ := http.NewRequest(method, path, nil)
	c.Request = req
	return c, w
}
