day = 09
day ?= $(shell date +%d)

run:
	go run $(day)/main.go

cp:
	cp -n template.go $(day).go
