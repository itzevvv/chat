.PHONY: run build clean

chat:
	go run ./chat-server/main.go

data:
	go run ./data-server/main.go

data_one:
	go run ./data-server/main.go did:plc:pnjvgeb4rmgdsnb7wbefbgm5 userkey.pem 9999

data_two:
	go run ./data-server/main.go did:plc:ex52somec74foluvmuinmiet userkey-purr.new.pem 6969

client:
	go run ./client-test/main.go

client_one:
	go run ./client-test/main.go 9999

client_two:
	go run ./client-test/main.go 6969

build:
	go build -o chat ./chat-server/main.go
	go build -o data ./data-server/main.go
	go build -o client ./client/main.go

clean:
	rm -f chat data client 
