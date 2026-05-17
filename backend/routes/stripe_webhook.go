package routes

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
	stripe "github.com/stripe/stripe-go/v82"
	checkoutsession "github.com/stripe/stripe-go/v82/checkout/session"
	"github.com/stripe/stripe-go/v82/webhook"
)

type stripeWebhookStore interface {
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
	AddUserBalanceTx(ctx context.Context, tx *sql.Tx, arg sqlc.AddUserBalanceParams) (sqlc.User, error)
	CreateTransactionTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error)
}

func StripeWebhook(c *gin.Context, store stripeWebhookStore) {
	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	event, err := webhook.ConstructEvent(payload, c.GetHeader("Stripe-Signature"), os.Getenv("STRIPE_WEBHOOK_SECRET"))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	switch event.Type {
	case "checkout.session.completed":
		var session stripe.CheckoutSession
		if err := json.Unmarshal(event.Data.Raw, &session); err == nil {
			go handleCheckoutSessionCompleted(session, store)
		}
	}

	c.Status(http.StatusOK)
}

func handleCheckoutSessionCompleted(cs stripe.CheckoutSession, store stripeWebhookStore) {
	userID, err := strconv.ParseInt(cs.ClientReferenceID, 10, 32)
	if err != nil {
		return
	}

	stripe.Key = os.Getenv("STRIPE_SECRET_KEY")
	s, err := checkoutsession.Get(cs.ID, &stripe.CheckoutSessionParams{Expand: []*string{stripe.String("line_items")}})
	if err != nil || len(s.LineItems.Data) == 0 {
		return
	}

	priceToCredits := map[string]int64{
		os.Getenv("STRIPE_PRICE1K_ID"):   1000,
		os.Getenv("STRIPE_PRICE3K_ID"):   3000,
		os.Getenv("STRIPE_PRICE10K_ID"):  10000,
		os.Getenv("STRIPE_PRICE25K_ID"):  25000,
		os.Getenv("STRIPE_PRICE100K_ID"): 100000,
		os.Getenv("STRIPE_PRICE1M_ID"):   1000000,
	}

	priceID := s.LineItems.Data[0].Price.ID
	credits, ok := priceToCredits[priceID]
	if !ok {
		return
	}
	quantity := s.LineItems.Data[0].Quantity
	if quantity <= 0 {
		return
	}
	totalCredits := credits * quantity

	ctx := context.Background()
	tx, err := store.BeginTx(ctx, nil)
	if err != nil {
		return
	}
	defer tx.Rollback()

	if _, err := store.AddUserBalanceTx(ctx, tx, sqlc.AddUserBalanceParams{ID: int32(userID), Balance: totalCredits}); err != nil {
		return
	}
	if _, err := store.CreateTransactionTx(ctx, tx, sqlc.CreateTransactionParams{UserID: int32(userID), Amount: totalCredits, Type: TransactionTypePurchase}); err != nil {
		return
	}
	if err := tx.Commit(); err != nil {
		return
	}
}
