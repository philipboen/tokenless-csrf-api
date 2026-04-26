package utils

import (
	"encoding/json"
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
	var maxBytes int64 = 1_048_578 // 1MB
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(data)
}

func writeJSONError(w http.ResponseWriter, status int, data string) error {
	type envelope struct {
		Error string `json:"error"`
	}

	w.WriteHeader(status)

	return writeJSON(w, status, &envelope{data})
}

func JSONResponse(w http.ResponseWriter, status int, data any) error {
	type envelope struct {
		Data any `json:"data"`
	}

	return writeJSON(w, status, &envelope{data})
}
