package util

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

func GetDefault[O any]() O {
	var zero O
	return zero
}

func PostJson[I any](h *http.Client, endpoint string, headers map[string]string, body I) ([]byte, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(b))
	if err != nil {
		return nil, err
	}

	request.Header.Add("content-type", "application/json")

	for k, v := range headers {
		log.Println("header", "\""+k+"\"", headers[v])
		request.Header.Add(k, v)
	}

	resp, err := h.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	b, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error sending operation. status code: %d, response: %s", resp.StatusCode, string(b))
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(b))
	}

	return b, nil
}

func JsonUnmarshal[T any](b []byte) (T, error) {
	var v T
	err := json.Unmarshal(b, &v)
	if err != nil {
		return GetDefault[T](), err
	}

	return v, nil
}

type ReplyError struct {
	Message string `json:"message"`
}

func ReplyErrorJson(w http.ResponseWriter, msg string, status int) {
	b, err := json.Marshal(ReplyError{msg})
	if err != nil {
		http.Error(w, "{\"message\":\"Internal server error\"}", http.StatusMethodNotAllowed)
		return
	}
	http.Error(w, string(b), status)
}
