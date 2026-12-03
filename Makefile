today ?= $(shell date +%d)

run:
	go run $(today).go utils.go

cp:
	cp -n template.go $(today).go
