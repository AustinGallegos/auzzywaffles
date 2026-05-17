package routes

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
	stripe "github.com/stripe/stripe-go/v82"
	checkoutsession "github.com/stripe/stripe-go/v82/checkout/session"
)

type checkoutSessionQuerier interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
}

func CreateCheckoutSession(c *gin.Context, queries checkoutSessionQuerier, frontendURL string) {
	token, err := c.Cookie("session_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	ctx := c.Request.Context()
	session, err := queries.GetSession(ctx, auth.HashToken(token))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	var req struct {
		Credits int64 `json:"credits"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Credits <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid credits selection"})
		return
	}

	priceMap := map[int64]string{
		1000:    os.Getenv("STRIPE_PRICE1K_ID"),
		3000:    os.Getenv("STRIPE_PRICE3K_ID"),
		10000:   os.Getenv("STRIPE_PRICE10K_ID"),
		25000:   os.Getenv("STRIPE_PRICE25K_ID"),
		100000:  os.Getenv("STRIPE_PRICE100K_ID"),
		1000000: os.Getenv("STRIPE_PRICE1M_ID"),
	}

	priceID, ok := priceMap[req.Credits]
	if !ok || priceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid credits selection"})
		return
	}

	stripe.Key = os.Getenv("STRIPE_SECRET_KEY")

	params := &stripe.CheckoutSessionParams{
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
				AdjustableQuantity: &stripe.CheckoutSessionLineItemAdjustableQuantityParams{
					Enabled: stripe.Bool(true),
					Minimum: stripe.Int64(1),
					Maximum: stripe.Int64(999999),
				},
			},
		},
		Mode:              stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL:        stripe.String(frontendURL + "/credits/success"),
		CancelURL:         stripe.String(frontendURL),
		ClientReferenceID: stripe.String(fmt.Sprintf("%d", session.UserID)),
	}

	cs, err := checkoutsession.New(params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create checkout session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"sessionId": cs.ID,
		"url":       cs.URL,
	})
}
