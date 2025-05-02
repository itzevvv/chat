package main

import (
	"log"
	"net/http"
	"os"
	"encoding/base64"

	"github.com/not-nan/chat/common/util"
	"github.com/not-nan/chat/common/req"

  "github.com/gorilla/websocket"
	"github.com/bluesky-social/indigo/atproto/crypto"
	atutil "github.com/bluesky-social/indigo/util"
)

type Server struct {
	client *http.Client
	userKey *crypto.PrivateKeyK256
	userDid string
}

func newServer() (*Server, error) {
	rkbytes, err := os.ReadFile("userkey.pem")
	if err != nil {
		return nil, err
	}
	rk, err := crypto.ParsePrivateBytesK256(rkbytes)
	if err != nil {
		return nil, err
	}

	pk, err := rk.PublicKey()
	if err != nil {
		return nil, err
	}
	log.Println("Public key:", pk.DIDKey())

	s := &Server{
		client: atutil.RobustHTTPClient(),
		userKey: rk,
		userDid: "did:plc:pnjvgeb4rmgdsnb7wbefbgm5",
	}
	return s, nil
}

func (s *Server) addRoutes() {
	http.HandleFunc("/ws", s.wsHandler)
}

var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    // Allow all origins
    CheckOrigin: func(r *http.Request) bool { return true },
}

func closeWithErr(conn *websocket.Conn, msg string) {
	err := conn.WriteMessage(websocket.CloseMessage, 
		websocket.FormatCloseMessage(websocket.CloseUnsupportedData, msg))
	log.Println("write close:", err)
}

func (s *Server) wsHandler(w http.ResponseWriter, r *http.Request) {
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Println("Upgrade error:", err)
        return
    }
    defer conn.Close()

    log.Println("Client connected")

    for {
        messageType, p, err := conn.ReadMessage()
        if err != nil {
            log.Println("Read error:", err)
            return
        }

				if messageType != websocket.TextMessage {
					closeWithErr(conn, "Message type not text")
					return
				}

				msg, err := req.UnmarshalMessage(p)
				if err != nil {
					closeWithErr(conn, err.Error())
					return
				}

        log.Printf("Received: %s", msg)

				switch m := msg.(type) {
				case req.JoinMessage:
					err = doJoin(m, s.userDid, s.client, s.userKey)
					if err != nil {
						log.Println("Join error", err.Error())
						closeWithErr(conn, err.Error())
					}
				default:
					closeWithErr(conn, "Unrecognized message type")
					return
				}

        if err := conn.WriteMessage(messageType, p); err != nil {
            log.Println("Write error:", err)
            return
        }
    }
}

func doJoin(m req.JoinMessage, did string, h *http.Client, k *crypto.PrivateKeyK256) error {
	rbytes, err := util.PostJson[req.Join](h, "http://localhost:9998/join", req.Join{ Did: did })
	if err != nil {
		return err
	}

	joinR, err := util.JsonUnmarshal[req.JoinResponse](rbytes)
	if err != nil {
		return err
	}

	sig, err := k.HashAndSign([]byte(did + joinR.Challenge))
	if err != nil {
		return err
	}

	sigb64 := base64.StdEncoding.EncodeToString(sig)
	log.Println(sigb64)

	_, err = util.PostJson[req.JoinConfirm](h, "http://localhost:9998/join-confirm", req.JoinConfirm{ Did: did, Sig: sigb64 })
	if err != nil {
		return err
	}

	return nil
}

func main() {
	s, err := newServer()
	if err != nil {
		panic(err)
	}

	s.addRoutes()

	log.Println("Server starting on :9999")
  log.Fatal(http.ListenAndServe(":9999", nil))
}
