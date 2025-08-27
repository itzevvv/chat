package main

import (
	"context"
	"log"
	"os"

	"github.com/bluesky-social/indigo/atproto/crypto"
	"github.com/itzevvv/chat/common/plc"
)

func main() {
	rkbytes, err := os.ReadFile("rotkey.pem")
	if err != nil {
		rkey, err := crypto.GeneratePrivateKeyK256()
		if err != nil {
			panic(err)
		}
		rkbytes = rkey.Bytes()
		err = os.WriteFile("rotkey.pem", rkbytes, 0644)
		if err != nil {
			panic(err)
		}
	}

	client, err := plc.NewClient(&plc.ClientArgs{
		Hostname:    "data.jeroba.xyz",
		RotationKey: rkbytes,
	})
	if err != nil {
		panic(err)
	}

	key, err := crypto.GeneratePrivateKeyK256()
	if err != nil {
		panic(err)
	}

	err = os.WriteFile("userkey.new.pem", key.Bytes(), 0644)
	if err != nil {
		panic(err)
	}

	did, op, err := client.CreateAccountDID(key, "", "test.jeroba.xyz")
	if err != nil {
		panic(err)
	}
	log.Println(did)

	ctx := context.Background()
	err = client.SendOperation(ctx, did, op)
	if err != nil {
		panic(err)
	}
}
