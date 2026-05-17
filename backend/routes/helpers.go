package routes

import (
	"encoding/json"
	"net/http"
	"regexp"

	goaway "github.com/TwiN/go-away"
	"github.com/gin-gonic/gin"
)

func bindJSON(c *gin.Context, req interface{}) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		respondError(c, http.StatusBadRequest, "Invalid request")
		return false
	}
	return true
}

func respondError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

func respondMessage(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"message": message})
}

func sendSSEEvent(c *gin.Context, flusher http.Flusher, eventName string, data any) bool {
	payload, err := json.Marshal(data)
	if err != nil {
		return false
	}

	msg := make([]byte, 0, len(payload)+len(eventName)+16)
	if eventName != "" {
		msg = append(msg, []byte("event: ")...)
		msg = append(msg, []byte(eventName)...)
		msg = append(msg, '\n')
	}
	msg = append(msg, []byte("data: ")...)
	msg = append(msg, payload...)
	msg = append(msg, '\n', '\n')

	if n, err := c.Writer.Write(msg); err != nil || n != len(msg) {
		return false
	}
	flusher.Flush()
	return true
}

var usernameRegex = regexp.MustCompile("^[a-zA-Z0-9_]{3,25}$")

func validateUsername(c *gin.Context, username string) bool {
	if !usernameRegex.MatchString(username) {
		respondError(c, http.StatusBadRequest, "Invalid username format")
		return false
	}
	if goaway.IsProfane(username) {
		respondError(c, http.StatusBadRequest, "Inappropriate username")
		return false
	}
	return true
}
