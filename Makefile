YEAR ?= $(shell TZ=America/New_York date +%Y)
DAY  ?= $(shell TZ=America/New_York date +%-d)

DIR := $(YEAR)/day$(shell printf '%02d' $(DAY))

.PHONY: login new input run test test-all vet

login:
	go run ./cmd/aoc login

new:
	go run ./cmd/aoc new -year $(YEAR) -day $(DAY)

input:
	go run ./cmd/aoc input -year $(YEAR) -day $(DAY)

run:
	go run ./$(DIR)

test:
	go test ./$(DIR)

test-all:
	go test ./...

vet:
	go vet ./...
