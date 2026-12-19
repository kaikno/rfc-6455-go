.PHONY: run lint fmt hooks

run:
	go run ./cmd/echo

lint:
	@files=$$(gofmt -l .) || exit 1; \
	if [ -n "$$files" ]; then \
		printf 'Run make fmt and stage the formatted files:\n%s\n' "$$files"; \
		exit 1; \
	fi
	go vet ./...

fmt:
	gofmt -w .

hooks:
	git config --local core.hooksPath .githooks
