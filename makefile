.PHONY: run clean update all

help: ## shows the list of available make commands
	@awk 'BEGIN {FS = ":.*##"; printf "Usage:\n  make \033[36m\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

run: ## Runs the application locally
	PROFILE=local go run ./main.go

clean: ## clean unused go modules
	go mod tidy

update: ## updates all go modules
	go get -t -u ./...

all: clean run ## clean and runs the application
