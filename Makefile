SHELL := /bin/bash
AVRO_FILES=$(shell find . -name "*.avsc" ! -path "./pkg/avro_to_bq_schema/*")

#@ Helpers
# from https://www.thapaliya.com/en/writings/well-documented-makefiles/
help:  ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Tools
tools: ## Installs required binaries locally
	go install github.com/actgardner/gogen-avro/v10/cmd/...@latest

test: ## Run all tests
	go test ./...

generate-go: tools ## Generate Go structs from avro schema
	@echo "== generate avro go structs"
	$(foreach var,$(AVRO_FILES),gogen-avro $(shell dirname $(var)) $(var);)

generate-java: ## Generate Java classes from avro schema: gets generated into ./build/generated-main-avro-java
	@echo "== generate avro java classes"
	./gradlew generateAvroJava

generate-bigquery: ## Generate BigQuery JSONs from avro schema: gets generated into /generated-json
	@echo "== generate avro json objects"
	mkdir -p ./generated-json
	@if [ -n "$(file)" ]; then \
  		echo "received input parameter $(file) to process specific avro files"; \
		if [ -d "$(file)" ]; then \
			echo "$(file) is a directory, processing all avro files recursively..."; \
			find $(file) -type f -name '*.avsc' -print0 | while IFS= read -r -d '' avro_file; do \
				go run pkg/avro_to_bq_schema/avro_to_bq_schema.go -- "$$avro_file"; \
			done; \
		else \
			go run pkg/avro_to_bq_schema/avro_to_bq_schema.go -- "$(file)"; \
		fi \
	else \
	    echo "received no input parameter, please provide one like so 'make generate-bigquery file=pkg/schemas/ecommerce/order/order.avsc'"; \
	fi

generate-all: generate-go generate-java generate-bigquery ## Run all generators (pass file= for BigQuery)
