package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	// Pretty-print the JSON with indentation
	js, err := json.MarshalIndent(data, "", "  ") // Use 2 spaces for indentation
	if err != nil {
		// Fallback to plain encoding if marshaling fails
		return json.NewEncoder(w).Encode(data)
	}

	// Append a newline for clean output
	js = append(js, '\n')

	// Write the formatted JSON
	w.Write(js)

	return nil
}

func ValidateJSONReq(w http.ResponseWriter, r *http.Request, data any) error {
	var maxBytes int64 = 1_048_576 // 1 MB
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(data); err != nil {
		var syntaxErr *json.SyntaxError
		if errors.As(err, &syntaxErr) {
			return errors.New("invalid JSON syntax")
		}
		if errors.Is(err, io.EOF) {
			return errors.New("empty request body")
		}
		return fmt.Errorf("invalid JSON: %w", err)
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("body must contain a single JSON object")
	}

	return nil
}

func writeJSONError(w http.ResponseWriter, status int, code, message string) error {
	type ErrorStruct struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	type envelope struct {
		Error ErrorStruct `json:"error"`
	}

	return writeJSON(w, status, &envelope{
		Error: ErrorStruct{
			Code:    code,
			Message: message,
		},
	})
}

func JSONResponse(w http.ResponseWriter, status int, data any) error {
	type envelope struct {
		Data any `json:"data"`
	}

	return writeJSON(w, status, &envelope{data})
}
