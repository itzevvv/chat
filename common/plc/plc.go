package plc

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/bluesky-social/indigo/atproto/crypto"
	"github.com/bluesky-social/indigo/atproto/data"
	"github.com/bluesky-social/indigo/util"
	cbg "github.com/whyrusleeping/cbor-gen"
)

type Operation struct {
	Type                string                      `json:"type"`
	VerificationMethods map[string]string           `json:"verificationMethods"`
	RotationKeys        []string                    `json:"rotationKeys"`
	AlsoKnownAs         []string                    `json:"alsoKnownAs"`
	Services            map[string]OperationService `json:"services"`
	Prev                *string                     `json:"prev"`
	Sig                 string                      `json:"sig,omitempty"`
}

type OperationService struct {
	Type     string `json:"type"`
	Endpoint string `json:"endpoint"`
}

func (po *Operation) MarshalCBOR() ([]byte, error) {
	if po == nil {
		return cbg.CborNull, nil
	}

	b, err := json.Marshal(po)
	if err != nil {
		return nil, err
	}

	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}

	b, err = data.MarshalCBOR(m)
	if err != nil {
		return nil, err
	}

	return b, nil
}

type Client struct {
	h           *http.Client
	service     string
	Hostname    string
	rotationKey *crypto.PrivateKeyK256
}

type ClientArgs struct {
	H           *http.Client
	Service     string
	RotationKey []byte
	Hostname    string
}

func NewClient(args *ClientArgs) (*Client, error) {
	if args.Service == "" {
		args.Service = "https://plc.directory"
	}

	if args.H == nil {
		args.H = util.RobustHTTPClient()
	}

	rk, err := crypto.ParsePrivateBytesK256([]byte(args.RotationKey))
	if err != nil {
		return nil, err
	}

	return &Client{
		h:           args.H,
		service:     args.Service,
		rotationKey: rk,
		Hostname:    args.Hostname,
	}, nil
}

func (c *Client) CreateAccountDID(sigkey *crypto.PrivateKeyK256, recovery string, handle string) (string, *Operation, error) {
	pubsigkey, err := sigkey.PublicKey()
	if err != nil {
		return "", nil, err
	}

	pubrotkey, err := c.rotationKey.PublicKey()
	if err != nil {
		return "", nil, err
	}

	// todo
	rotationKeys := []string{pubrotkey.DIDKey()}
	if recovery != "" {
		rotationKeys = func(recovery string) []string {
			newRotationKeys := []string{recovery}
			for _, k := range rotationKeys {
				newRotationKeys = append(newRotationKeys, k)
			}
			return newRotationKeys
		}(recovery)
	}

	op := Operation{
		Type: "plc_operation",
		VerificationMethods: map[string]string{
			"chat": pubsigkey.DIDKey(),
		},
		RotationKeys: rotationKeys,
		AlsoKnownAs: []string{
			"at://" + handle,
		},
		Services: map[string]OperationService{
			"chat": {
				// TODO: Change this to "ChatAccountServer" or equivalent
				Type:     "ChatDataServer",
				Endpoint: "https://" + c.Hostname,
			},
		},
		Prev: nil,
	}

	if err := c.SignOp(sigkey, &op); err != nil {
		return "", nil, err
	}

	did, err := DidFromOp(&op)
	if err != nil {
		return "", nil, err
	}

	return did, &op, nil
}

func (c *Client) CreateChatServerDID(sigkey *crypto.PrivateKeyK256, recovery string, handle string) (string, *Operation, error) {
	pubsigkey, err := sigkey.PublicKey()
	if err != nil {
		return "", nil, err
	}

	pubrotkey, err := c.rotationKey.PublicKey()
	if err != nil {
		return "", nil, err
	}

	// todo
	rotationKeys := []string{pubrotkey.DIDKey()}
	if recovery != "" {
		rotationKeys = func(recovery string) []string {
			newRotationKeys := []string{recovery}
			for _, k := range rotationKeys {
				newRotationKeys = append(newRotationKeys, k)
			}
			return newRotationKeys
		}(recovery)
	}

	op := Operation{
		Type: "plc_operation",
		VerificationMethods: map[string]string{
			"chat": pubsigkey.DIDKey(),
		},
		RotationKeys: rotationKeys,
		AlsoKnownAs: []string{
			"at://" + handle,
		},
		Services: map[string]OperationService{
			"chat": {
				Type:     "ChatHostServer",
				Endpoint: "https://" + c.Hostname,
			},
		},
		Prev: nil,
	}

	if err := c.SignOp(sigkey, &op); err != nil {
		return "", nil, err
	}

	did, err := DidFromOp(&op)
	if err != nil {
		return "", nil, err
	}

	return did, &op, nil
}

func (c *Client) SignOp(sigkey *crypto.PrivateKeyK256, op *Operation) error {
	b, err := op.MarshalCBOR()
	if err != nil {
		return err
	}

	sig, err := c.rotationKey.HashAndSign(b)
	if err != nil {
		return err
	}

	op.Sig = base64.RawURLEncoding.EncodeToString(sig)

	return nil
}

func (c *Client) SendOperation(ctx context.Context, did string, op *Operation) error {
	b, err := json.Marshal(op)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.service+"/"+url.QueryEscape(did), bytes.NewBuffer(b))
	if err != nil {
		return err
	}

	req.Header.Add("content-type", "application/json")

	resp, err := c.h.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	b, err = io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error sending operation. status code: %d, response: %s", resp.StatusCode, string(b))
	}
	log.Println(string(b))
	return nil
}

func DidFromOp(op *Operation) (string, error) {
	b, err := op.MarshalCBOR()
	if err != nil {
		return "", err
	}
	s := sha256.Sum256(b)
	b32 := strings.ToLower(base32.StdEncoding.EncodeToString(s[:]))
	return "did:plc:" + b32[0:24], nil
}
