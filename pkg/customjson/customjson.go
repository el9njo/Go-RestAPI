package customjson

import (
	"encoding/json"
	"io"
	"net/http"
)

func Encode[T any](w http.ResponseWriter, data *T) {
	encoder := json.NewEncoder(w)
	if err := encoder.Encode(&data); err != nil {
		http.Error(w, "error while encoding json", http.StatusInternalServerError)
	}
}

func Decode[T any](body io.Reader, data *T) error {
	decoder := json.NewDecoder(body)
	err := decoder.Decode(data)
	if err != nil {
		return err
	}

	return nil
}