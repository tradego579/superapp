.PHONY: all api ui deps db run-api run-ui build build-api build-ui clean

all: deps build

# ========== Backend ==========
api-deps:
	cd admin-api && go mod tidy

api-build:
	cd admin-api && go build -o bin/admin-api admin.go

api-run:
	cd admin-api && go run admin.go -f etc/admin-api.yaml

api-test:
	cd admin-api && go test ./...

# ========== Frontend ==========
ui-deps:
	cd admin-ui && pnpm install

ui-build:
	cd admin-ui && pnpm build

ui-run:
	cd admin-ui && pnpm dev

ui-preview:
	cd admin-ui && pnpm preview

# ========== Database ==========
db-create:
	psql -U postgres -c "CREATE DATABASE jishijipu_admin;" || true

db-init:
	psql -U jishijipu_admin -d jishijipu_admin -f script/sql/001_init.sql
	psql -U jishijipu_admin -d jishijipu_admin -f script/sql/002_payment.sql
	psql -U jishijipu_admin -d jishijipu_admin -f script/sql/003_file.sql

# ========== Combined ==========
deps: api-deps ui-deps

build: api-build ui-build

run:
	@echo "Start backend: make api-run"
	@echo "Start frontend: make ui-run"

clean:
	rm -rf admin-api/bin
	rm -rf admin-ui/dist
	rm -rf admin-ui/node_modules
