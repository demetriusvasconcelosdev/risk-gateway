export DATABASE_URL ?= postgresql://lab:localdemo@127.0.0.1:15432/lab
export NEXT_TELEMETRY_DISABLED := 1
export KAFKAJS_NO_PARTITIONER_WARNING := 1
.PHONY: setup test core service web integration
setup:
	cd fraud && npm ci
	cd fraud && npx prisma generate && npx prisma db push --skip-generate
	cd fraud && npm run build
	cd gateway && go build -o ../bin/gateway .
	cd frontend && npm ci && npm run build
test:
	cd gateway && go test ./...
	cd fraud && npm test
core:
	./bin/gateway
service:
	node fraud/dist/main.js
web:
	cd frontend && npm start
integration:
	python3 integration.py
