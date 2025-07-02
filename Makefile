.PHONY: run build clean

host_server:
	go run ./host-server/

account_server:
	go run ./account-server/

account_one:
	go run ./account-server/ tempdata1.json 9999

account_two:
	go run ./account-server/ tempdata2.json 6969

client:
	go run ./client-test/

client_one:
	go run ./client-test/ 9999

client_two:
	go run ./client-test/ 6969

build:
	go build -o chat ./host-server/
	go build -o data ./account-server/
	go build -o client ./client/

clean:
	rm -f chat data client 
