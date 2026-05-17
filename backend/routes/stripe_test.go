package routes_test

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	stripe "github.com/stripe/stripe-go/v82"
	webhook "github.com/stripe/stripe-go/v82/webhook"
)

type mockBackend struct {
	mu           sync.Mutex
	fail         bool
	lastParams   *stripe.CheckoutSessionParams
	getLineItems []*stripe.LineItem
}

func (m *mockBackend) Call(method, path, key string, params stripe.ParamsContainer, v stripe.LastResponseSetter) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail {
		return fmt.Errorf("stripe error")
	}
	switch {
	case method == http.MethodPost && path == "/v1/checkout/sessions":
		if p, ok := params.(*stripe.CheckoutSessionParams); ok {
			m.lastParams = p
		}
		if cs, ok := v.(*stripe.CheckoutSession); ok {
			cs.ID = "cs_test"
			cs.URL = "https://example.com/session"
		}
	case method == http.MethodGet && strings.HasPrefix(path, "/v1/checkout/sessions/"):
		if cs, ok := v.(*stripe.CheckoutSession); ok {
			cs.ID = "cs_test"
			lineItems := m.getLineItems
			if lineItems == nil {
				lineItems = []*stripe.LineItem{{Price: &stripe.Price{ID: "price_1k"}, Quantity: 1}}
			}
			cs.LineItems = &stripe.LineItemList{Data: lineItems}
		}
	}
	return nil
}

func (*mockBackend) CallStreaming(method, path, key string, params stripe.ParamsContainer, v stripe.StreamingLastResponseSetter) error {
	return nil
}
func (*mockBackend) CallRaw(method, path, key string, body []byte, params *stripe.Params, v stripe.LastResponseSetter) error {
	return nil
}
func (*mockBackend) CallMultipart(method, path, key, boundary string, body *bytes.Buffer, params *stripe.Params, v stripe.LastResponseSetter) error {
	return nil
}
func (*mockBackend) SetMaxNetworkRetries(maxNetworkRetries int64) {}

type checkoutFakeQueries struct {
	session sqlc.Session
	err     error
}

func (f *checkoutFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	if f.err != nil {
		return sqlc.Session{}, f.err
	}
	return f.session, nil
}

type nopDriver struct{}

func (nopDriver) Open(name string) (driver.Conn, error) { return nopConn{}, nil }

type nopConn struct{}

func (nopConn) Prepare(string) (driver.Stmt, error) { return nopStmt{}, nil }
func (nopConn) Close() error                        { return nil }
func (nopConn) Begin() (driver.Tx, error)           { return nopTx{}, nil }

type nopTx struct{}

func (nopTx) Commit() error   { return nil }
func (nopTx) Rollback() error { return nil }

type nopStmt struct{}

func (nopStmt) Close() error                                    { return nil }
func (nopStmt) NumInput() int                                   { return 0 }
func (nopStmt) Exec(args []driver.Value) (driver.Result, error) { return nopResult{}, nil }
func (nopStmt) Query(args []driver.Value) (driver.Rows, error)  { return nopRows{}, nil }

type nopResult struct{}

func (nopResult) LastInsertId() (int64, error) { return 0, nil }
func (nopResult) RowsAffected() (int64, error) { return 0, nil }

type nopRows struct{}

func (nopRows) Columns() []string              { return nil }
func (nopRows) Close() error                   { return nil }
func (nopRows) Next(dest []driver.Value) error { return io.EOF }

type fakeStripeStore struct {
	tx           *sql.Tx
	addCalled    bool
	addArg       sqlc.AddUserBalanceParams
	createCalled bool
	createArg    sqlc.CreateTransactionParams
	done         chan struct{}
}

var stripeRegisterOnce sync.Once

func newFakeStripeStore(t *testing.T) *fakeStripeStore {
	stripeRegisterOnce.Do(func() { sql.Register("nop", nopDriver{}) })
	db, err := sql.Open("nop", "")
	if err != nil {
		t.Fatalf("sql open: %v", err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	return &fakeStripeStore{tx: tx, done: make(chan struct{}, 1)}
}

func (f *fakeStripeStore) Close() {
	f.tx.Rollback()
}

func (f *fakeStripeStore) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return f.tx, nil
}

func (f *fakeStripeStore) AddUserBalanceTx(ctx context.Context, tx *sql.Tx, arg sqlc.AddUserBalanceParams) (sqlc.User, error) {
	f.addCalled = true
	f.addArg = arg
	return sqlc.User{}, nil
}

func (f *fakeStripeStore) CreateTransactionTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error) {
	f.createCalled = true
	f.createArg = arg
	f.done <- struct{}{}
	return sqlc.Transaction{}, nil
}

func TestCreateCheckoutSession(t *testing.T) {
	origBackend := stripe.GetBackend(stripe.APIBackend)
	mb := &mockBackend{}
	stripe.SetBackend(stripe.APIBackend, mb)
	defer stripe.SetBackend(stripe.APIBackend, origBackend)

	frontendURL := "http://example.com"

	tests := []struct {
		name     string
		body     string
		cookie   *http.Cookie
		queries  *checkoutFakeQueries
		backend  *mockBackend
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder)
	}{
		{
			name:     "success",
			body:     `{"credits":1000}`,
			cookie:   &http.Cookie{Name: "session_token", Value: "token"},
			queries:  &checkoutFakeQueries{session: sqlc.Session{UserID: 1}},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["sessionId"] != "cs_test" || resp["url"] != "https://example.com/session" {
					t.Fatalf("unexpected response: %v", resp)
				}
				if mb.lastParams == nil || len(mb.lastParams.LineItems) != 1 {
					t.Fatalf("expected one checkout line item, got %+v", mb.lastParams)
				}
				lineItem := mb.lastParams.LineItems[0]
				if lineItem.Quantity == nil || *lineItem.Quantity != 1 {
					t.Fatalf("unexpected line item quantity: %+v", lineItem.Quantity)
				}
				if lineItem.AdjustableQuantity == nil {
					t.Fatalf("expected adjustable quantity to be set")
				}
				if lineItem.AdjustableQuantity.Enabled == nil || !*lineItem.AdjustableQuantity.Enabled {
					t.Fatalf("expected adjustable quantity enabled: %+v", lineItem.AdjustableQuantity.Enabled)
				}
				if lineItem.AdjustableQuantity.Minimum == nil || *lineItem.AdjustableQuantity.Minimum != 1 {
					t.Fatalf("unexpected adjustable quantity minimum: %+v", lineItem.AdjustableQuantity.Minimum)
				}
				if lineItem.AdjustableQuantity.Maximum == nil || *lineItem.AdjustableQuantity.Maximum != 999999 {
					t.Fatalf("unexpected adjustable quantity maximum: %+v", lineItem.AdjustableQuantity.Maximum)
				}
			},
		},
		{
			name:     "no session",
			body:     `{"credits":1000}`,
			queries:  &checkoutFakeQueries{},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid session" {
					t.Fatalf("unexpected error: %v", resp)
				}
			},
		},
		{
			name:     "invalid credits",
			body:     `{"credits":999}`,
			cookie:   &http.Cookie{Name: "session_token", Value: "token"},
			queries:  &checkoutFakeQueries{session: sqlc.Session{UserID: 1}},
			wantCode: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid credits selection" {
					t.Fatalf("unexpected error: %v", resp)
				}
			},
		},
		{
			name:     "stripe failure",
			body:     `{"credits":1000}`,
			cookie:   &http.Cookie{Name: "session_token", Value: "token"},
			queries:  &checkoutFakeQueries{session: sqlc.Session{UserID: 1}},
			backend:  &mockBackend{fail: true},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Failed to create checkout session" {
					t.Fatalf("unexpected error: %v", resp)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.backend != nil {
				stripe.SetBackend(stripe.APIBackend, tt.backend)
				defer stripe.SetBackend(stripe.APIBackend, mb)
			}
			t.Setenv("STRIPE_SECRET_KEY", "sk_test")
			t.Setenv("STRIPE_PRICE1K_ID", "price_1k")
			c, w := makeRequest("POST", "/checkout-session", tt.body)
			if tt.cookie != nil {
				c.Request.AddCookie(tt.cookie)
			}
			routes.CreateCheckoutSession(c, tt.queries, frontendURL)
			if w.Code != tt.wantCode {
				t.Fatalf("got status %d, want %d", w.Code, tt.wantCode)
			}
			tt.check(t, w)
		})
	}
}

func TestStripeWebhook(t *testing.T) {
	origBackend := stripe.GetBackend(stripe.APIBackend)
	defer stripe.SetBackend(stripe.APIBackend, origBackend)

	t.Setenv("STRIPE_SECRET_KEY", "sk_test")
	t.Setenv("STRIPE_WEBHOOK_SECRET", "whsec_test")
	t.Setenv("STRIPE_PRICE1K_ID", "price_1k")

	tests := []struct {
		name          string
		lineItems     []*stripe.LineItem
		wantDone      bool
		wantBalance   int64
		wantTxnAmount int64
	}{
		{
			name:          "single quantity credits base amount",
			lineItems:     []*stripe.LineItem{{Price: &stripe.Price{ID: "price_1k"}, Quantity: 1}},
			wantDone:      true,
			wantBalance:   1000,
			wantTxnAmount: 1000,
		},
		{
			name:          "multiple quantity scales credits",
			lineItems:     []*stripe.LineItem{{Price: &stripe.Price{ID: "price_1k"}, Quantity: 3}},
			wantDone:      true,
			wantBalance:   3000,
			wantTxnAmount: 3000,
		},
		{
			name:      "zero quantity is ignored",
			lineItems: []*stripe.LineItem{{Price: &stripe.Price{ID: "price_1k"}, Quantity: 0}},
			wantDone:  false,
		},
		{
			name:      "missing line items is ignored",
			lineItems: []*stripe.LineItem{},
			wantDone:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mb := &mockBackend{getLineItems: tt.lineItems}
			stripe.SetBackend(stripe.APIBackend, mb)

			store := newFakeStripeStore(t)
			defer store.Close()

			payload := []byte(fmt.Sprintf(`{"id":"evt_1","object":"event","api_version":"%s","type":"checkout.session.completed","data":{"object":{"id":"cs_test","client_reference_id":"1"}}}`, stripe.APIVersion))
			signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: payload, Secret: "whsec_test"})
			c, w := makeRequest("POST", "/webhook", string(signed.Payload))
			c.Request.Header.Set("Stripe-Signature", signed.Header)

			routes.StripeWebhook(c, store)

			if tt.wantDone {
				select {
				case <-store.done:
				case <-time.After(time.Second):
					t.Fatalf("timeout waiting for store calls")
				}
				if !store.addCalled || !store.createCalled {
					t.Fatalf("expected store methods to be called")
				}
				if store.addArg.ID != 1 || store.addArg.Balance != tt.wantBalance {
					t.Fatalf("unexpected AddUserBalanceTx args: %+v", store.addArg)
				}
				if store.createArg.UserID != 1 || store.createArg.Amount != tt.wantTxnAmount || store.createArg.Type != "Purchase" {
					t.Fatalf("unexpected CreateTransactionTx args: %+v", store.createArg)
				}
			} else {
				select {
				case <-store.done:
					t.Fatalf("did not expect store methods to be called")
				case <-time.After(100 * time.Millisecond):
				}
				if store.addCalled || store.createCalled {
					t.Fatalf("did not expect store methods to be called")
				}
			}

			if w.Code != http.StatusOK {
				t.Fatalf("unexpected status: %d", w.Code)
			}
		})
	}
} // no test for webhook failure because it cannot fail, which is ok
