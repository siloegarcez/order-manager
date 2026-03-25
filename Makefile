run:
	@if command -v air > /dev/null; then \
            air; \
            echo "Watching...";\
        else \
            read -p "Go 'air'(hot reloading) não está instalado na sua máquina. Gostaria de instalar? [s/n] " choice; \
            if [ "$$choice" != "n" ] && [ "$$choice" != "N" ]; then \
                go install github.com/air-verse/air@latest; \
                air; \
                echo "Watching...";\
            else \
                echo "Você escolheu não instalar. Finalizando..."; \
                exit 1; \
            fi; \
        fi

lint:
	@golangci-lint run --fix

fmt:
	@golangci-lint fmt 

test:
	@echo "Testing... and generating coverage report"
	@go test -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out
	@echo "Tests Finished"

docker:
	@docker build -t order-manager-api .

compose-up:
	@docker-compose up --build

db:
	@docker run -d \
  --name order-manager-mongodb \
  -p 27017:27017 \
  -e MONGO_INITDB_ROOT_USERNAME=admin \
  -e MONGO_INITDB_ROOT_PASSWORD=admin \
  mongo:7

rabbitmq:
	@docker run -d \
		--name order-manager-rabbitmq \
		-p 5672:5672 \
		-p 15672:15672 \
		-e RABBITMQ_DEFAULT_USER=admin \
		-e RABBITMQ_DEFAULT_PASS=admin \
		rabbitmq:3-management

build:
	@echo "Building Binary..."
	@go build -v -o bin/api cmd/api/main.go
	@echo "Build Finished"
