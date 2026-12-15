package request

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

const (
	MaxRequestBody = 1 << 20
)

func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	return DecodeJSONBody(w, r, dst, true)
}

// Legacy configuration endpoints retain their existing unknown-field behavior.
func DecodeJSONBody(w http.ResponseWriter, r *http.Request, dst any, strict bool) error {
	r.Body = http.MaxBytesReader(w, r.Body, MaxRequestBody)
	decoder := json.NewDecoder(r.Body)
	if strict {
		decoder.DisallowUnknownFields()
	}
	if err := decoder.Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err != nil {
			return fmt.Errorf("invalid trailing JSON data: %w", err)
		}
		return errors.New("request body must contain one JSON object")
	}
	return nil
}
