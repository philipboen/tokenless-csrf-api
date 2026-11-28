tag := `git describe --tags --always`

# builds the docker image for the go api
[group('docker')]
svc-build:
    docker build \
    --build-arg TagVersion={{tag}} \
    -t auth-api:{{tag}} .

# starts the DB and applies migrations
[group('docker')]
svc-up-db:
    docker compose up \
    --build -d \
    postgres migrate

# starts the api service
[group('docker')]
svc-up-api:
    TAG_VERSION={{tag}} \
    docker compose up -d api

# stops the docker compose services
[group('docker')]
svc-down:
    docker compose down

# connects to the DB container and opens psql shell
[group('docker')]
db-exec db:
    docker exec -it auth-db psql -U admin -d {{db}}

[group('golang')]
go-fmt:
    go fmt ./...

[group('golang')]
go-run:
    go run ./...

[group('golang')]
go-test:
    go test ./...

[group('golang')]
go-vet:
    go vet ./...

migration-path := "./migrations"
database-url := "postgres://admin:adm1npass@localhost/auth?sslmode=disable"
# create migration
[group('golang-migrate')]
migrate-create name:
    migrate create -seq -ext sql -dir {{migration-path}} {{name}}

# check migration version
[group('golang-migrate')]
migrate-version:
    migrate -path={{migration-path}} -database={{database-url}} version

# force migration
[group('golang-migrate')]
migrate-force:
    migrate -path={{migration-path}} -database={{database-url}} force

# drop migration
[group('golang-migrate')]
migrate-drop:
    migrate -path={{migration-path}} -database={{database-url}} drop


client-url := "http://localhost:4173"
benchmark-url := "http://localhost:4000/api/v1"
session-token := "5PO_5STB0snQWa1vA9TejLngKBBT7oeDkzPt35-alfU"
sec-fetch-site := "same-site"
# /health endpoint benchmark
[group('autocannon')]
benchmark1:
    autocannon \
        -m GET \
        -H "Sec-Fetch-Site: {{sec-fetch-site}}" \
        -H "Origin: {{client-url}}" \
        -M 3 \
        -d 10 \
        -c 4 \
        --renderStatusCodes \
        {{benchmark-url}}/health
        
# /auth/me endpoint benchmark
[group('autocannon')]
benchmark2:
    autocannon \
        -m GET \
        -H "Sec-Fetch-Site: {{sec-fetch-site}}" \
        -H "Origin: {{client-url}}" \
        -H "Cookie: session={{session-token}}" \
        -H "X-CSRF-Protection: 1" \
        -M 6 \
        -d 10 \
        -c 2 \
        --renderStatusCodes \
        --latency \
        {{benchmark-url}}/auth/me
