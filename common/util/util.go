package util

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/bluesky-social/indigo/atproto/crypto"
	"github.com/itzevvv/chat/common/identity"
	"github.com/mr-tron/base58"
)

const IdCharacters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func GenerateId(length int) (string, error) {
	if length < 6 {
		return "", errors.New("length must be at least 6")
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	generatedId := ""

	for range length {
		index := r.Intn(len(IdCharacters))
		generatedId += string([]rune(IdCharacters)[index])
	}

	return generatedId, nil
}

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

func GetPublicKeyForDid(diddoc *identity.DidDoc, did string) (*crypto.PublicKeyK256, error) {
	var keyb58 string
	for _, verification := range diddoc.VerificationMethods {
		if verification.Id == did+"#chat" {
			keyb58 = verification.PublicKeyMultibase
			break
		}
	}

	if keyb58 == "" {
		return nil, errors.New("no public key found for chat")
	}

	keyBytes, err := base58.Decode(keyb58[1:])
	if err != nil {
		return nil, err
	}

	key, err := crypto.ParsePublicBytesK256(keyBytes[2:])
	if err != nil {
		return nil, err
	}

	return key, nil
}

func GetDidFromHandle(handle string) (string, error) {
	resDid, err := checkForAtprotoDid(handle)

	return resDid, err
}

func checkForAtprotoDid(handle string) (string, error) {
	log.Println(handle)
	txts, err := net.LookupTXT("_atproto." + handle)

	if err == nil {
		log.Println("Ok")
		if len(txts) != 1 {
			log.Println("error a")
			return "", errors.New("invalid txt length")
		}

		log.Println("text:", txts[0])

		did := strings.Split(string(txts[0]), "=")
		log.Println(did)
		if did[0] != "did" {
			log.Println("no did=")
			return "", errors.New("not did")
		}

		splitDid := strings.Split(string(did[1]), ":")
		log.Println(did)
		if splitDid[0] == "s" && splitDid[0] != "did" {
			log.Println("s and not did")
			return "", errors.New("not did")
		}

		log.Println("did ok yay")
		return did[1], nil
	}

	log.Println("bbbbb")

	resp, err := http.Get("http://" + handle + "/.well-known/atproto-did")

	if err != nil {
		log.Println("error c")

		return "", nil
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("error d")
		return "", nil
	}

	if strings.Split(string(body), ":")[0] != "did" {
		return "", errors.New("not did")
	}

	log.Println("error e")

	return "", errors.New("not did")
}
