.PHONY: run test race vet fmt check

run: 
     cd demo && go run .

test: 
     go test ./...

race:
     go test -race

vet:
     go vet ./...

fmt:
     gofmt -w .
	
check: fmt vet test

