package middleware

import (
	"net/http"
)

type HandleFunc func(w http.ResponseWriter, r *http.Request)
type Middleware func(HandleFunc) HandleFunc
