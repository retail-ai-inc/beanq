package request

import (
	"errors"
	"net/http"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// decodeRequest adds DTO validation to the bounded, strict JSON decoder.
func DecodeRequest(w http.ResponseWriter, r *http.Request, input any) error {
	if err := DecodeJSON(w, r, input); err != nil {
		return err
	}
	if err := Validate.Struct(input); err != nil {
		return InvalidParameterError
	}
	return nil
}

func PathID(r *http.Request) (string, error) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		return "", errors.New("id is required")
	}
	return id, nil
}

func ObjectID(r *http.Request) (string, error) {
	id, err := PathID(r)
	if err != nil {
		return "", err
	}
	if _, err := bson.ObjectIDFromHex(id); err != nil {
		return "", errors.New("id must be a valid object ID")
	}
	return id, nil
}

func CheckBodyID(r *http.Request, id *string) error {
	if id != nil && *id != r.PathValue("id") {
		return errors.New("body ID must match path ID")
	}
	return nil
}
