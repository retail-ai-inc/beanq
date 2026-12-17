package resp2

import (
	"crypto/sha256"
	"crypto/subtle"
)

// Route grants access to one exact logical queue. Empty routes grant no access.
type Route struct{ Channel, Topic string }

// User binds a credential and queue permissions to a publisher. Separate
// publishers may target separate tenants; callers cannot choose a tenant.
type User struct {
	Username, Password string
	Routes             []Route
	Publisher          Publisher
	Consumer           Consumer
	Subscriptions      []Subscription
}

type credential struct {
	username, password [32]byte
	routes             set[Route]
	publisher          Publisher
	consumer           Consumer
	handlers           map[Subscription]*RemoteConsumeHandler
}

func (s *Server) authenticate(username, password []byte) *credential {
	u, p := sha256.Sum256(username), sha256.Sum256(password)
	var found *credential
	for i := range s.users {
		c := &s.users[i]
		match := subtle.ConstantTimeCompare(u[:], c.username[:]) & subtle.ConstantTimeCompare(p[:], c.password[:])
		if match == 1 {
			found = c
		}
	}
	return found
}
