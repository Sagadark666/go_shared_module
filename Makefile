GO ?= go
INTEGRATION_TIMEOUT ?= 10m
SOURCE_CHECKS := validate-unit validate-race validate-vet validate-build validate-diff

.PHONY: validate $(SOURCE_CHECKS) validate-integration

# Run every independent check and preserve a failing aggregate exit status.
validate:
	@result=0; for check in $(SOURCE_CHECKS); do \
		$(MAKE) --no-print-directory $$check; code=$$?; \
		if [ $$code -eq 0 ]; then printf '%s: PASS\n' "$$check"; \
		else printf '%s: FAIL (exit %s)\n' "$$check" "$$code"; result=1; fi; \
	done; exit $$result

validate-unit:
	GOWORK=off $(GO) test -json -count=1 ./...

validate-race:
	GOWORK=off $(GO) test -json -race -count=1 ./...

validate-vet:
	GOWORK=off $(GO) vet ./...

validate-build:
	GOWORK=off $(GO) build ./...

validate-diff:
	git diff --check

# Explicit tags opt in to isolated infrastructure. Go discovers every package;
# future integration packages cannot be omitted by a manually maintained list.
validate-integration:
	GOWORK=off $(GO) test -json -tags=integration -race -count=1 -timeout=$(INTEGRATION_TIMEOUT) ./...
