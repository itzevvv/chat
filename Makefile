.PHONY: run build clean

host_server:
	go run ./host-server/

account_server:
	go run ./account-server/

account_one:
	go run ./account-server/ 9999

account_two:
	go run ./account-server/ 6969

build:
	go build -o chat_host ./host-server/
	go build -o account ./account-server/
	
clean:
	rm -f chat_host account 
