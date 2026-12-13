day = 12
day ?= $(shell date +%d)

run:
	go run $(day).go utils.go

cp:
	cp -n template.go $(day).go
