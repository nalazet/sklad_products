package users

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"sklad_products/models"
)

type Session struct {
	UserID    models.UserID
	ExpiresAt time.Time
}

var sessions = make(map[string]Session)
var sessionsMutex sync.Mutex

func CreateSession(userID models.UserID) (string, error) {
	token := make([]byte, 32)

	_, err := rand.Read(token)

	if err != nil {
		return "", err
	}

	sessionID := hex.EncodeToString(token)

	sessionsMutex.Lock()

	sessions[sessionID] = Session{
		UserID:    userID,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	sessionsMutex.Unlock()

	return sessionID, nil
}

func GetSession(sessionID string) (models.UserID, bool) {
	sessionsMutex.Lock()
	defer sessionsMutex.Unlock()

	session, ok := sessions[sessionID]

	if !ok {
		return 0, false
	}

	if time.Now().After(session.ExpiresAt) {
		delete(sessions, sessionID)
		return 0, false
	}

	return session.UserID, true
}

func DeleteSession(sessionID string) {
	sessionsMutex.Lock()
	defer sessionsMutex.Unlock()

	delete(sessions, sessionID)
}
