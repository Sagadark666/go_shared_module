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
	GOWORK=off $(GO) test -count=1 ./...

validate-race:
	GOWORK=off $(GO) test -race -count=1 ./...

validate-vet:
	GOWORK=off $(GO) vet ./...

validate-build:
	GOWORK=off $(GO) build ./...

validate-diff:
	git diff --check

# Existing integration-tagged tests currently live only in pkg/db/mssql.
# Explicit selection; never falls back to an external database.
validate-integration:
	GOWORK=off $(GO) test -tags=integration -race -count=1 -timeout=$(INTEGRATION_TIMEOUT) -v ./pkg/db/mssql
