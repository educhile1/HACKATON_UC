package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

// MaxJSONBodyBytes caps JSON request bodies at 1 MiB.
const MaxJSONBodyBytes int64 = 1 << 20

var (
	ErrPayloadTooLarge      = errors.New("request body exceeds maximum allowed size of 1 MiB")
	ErrUnsupportedMediaType = errors.New("Content-Type must be application/json")
	ErrEmptyBody            = errors.New("request body must not be empty")
	ErrUnknownField         = errors.New("request body contains an unknown or disallowed field")
	ErrMultipleJSONValues   = errors.New("request body must contain exactly one JSON object")
	ErrInvalidJSON          = errors.New("request body contains malformed JSON")
)

// DecodeStrictJSON enforces Anti-BOPLA / Mass Assignment controls:
//   - Requires Content-Type: application/json
//   - Caps request body at 1 MiB via http.MaxBytesReader
//   - Rejects unknown fields (DisallowUnknownFields)
//   - Rejects trailing garbage or multiple JSON objects in a single body
func DecodeStrictJSON[T any](w http.ResponseWriter, r *http.Request, dst *T) error {
	ct := r.Header.Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(ct)
	if err != nil || mediaType != "application/json" {
		return ErrUnsupportedMediaType
	}

	r.Body = http.MaxBytesReader(w, r.Body, MaxJSONBodyBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return classifyDecodeError(err)
	}

	// Ensure the body contains exactly one JSON value (reject trailing tokens/objects).
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return ErrMultipleJSONValues
		}
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return ErrPayloadTooLarge
		}
		return ErrMultipleJSONValues
	}

	return nil
}

// WriteDecodeError translates DecodeStrictJSON errors into RFC 9457 responses.
func WriteDecodeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrPayloadTooLarge):
		WriteProblem(w, r, http.StatusRequestEntityTooLarge, "Payload Too Large", err.Error())
	case errors.Is(err, ErrUnsupportedMediaType):
		WriteProblem(w, r, http.StatusUnsupportedMediaType, "Unsupported Media Type", err.Error())
	case errors.Is(err, ErrEmptyBody),
		errors.Is(err, ErrUnknownField),
		errors.Is(err, ErrMultipleJSONValues),
		errors.Is(err, ErrInvalidJSON),
		errors.Is(err, timex.ErrInvalidDateTime),
		errors.Is(err, timex.ErrInvalidDate):
		WriteProblem(w, r, http.StatusBadRequest, "Bad Request", err.Error())
	default:
		WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "invalid request payload")
	}
}

func classifyDecodeError(err error) error {
	var maxBytesErr *http.MaxBytesError
	switch {
	case errors.As(err, &maxBytesErr):
		return ErrPayloadTooLarge
	case errors.Is(err, io.EOF):
		return ErrEmptyBody
	case errors.Is(err, timex.ErrInvalidDateTime), errors.Is(err, timex.ErrInvalidDate):
		return err
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		return ErrUnknownField
	default:
		return ErrInvalidJSON
	}
}
