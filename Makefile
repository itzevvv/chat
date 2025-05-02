.PHONY: run build clean

chat:
	go run ./chat-server/main.go

data:
	go run ./data-server/main.go

client:
	go run ./client-test/main.go

build:
	go build -o chat ./chat-server/main.go
	go build -o data ./data-server/main.go
	go build -o client ./client/main.go

clean:
	rm -f chat data client 
