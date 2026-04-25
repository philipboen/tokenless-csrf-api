# starts the DB container in detached mode and builds the image if necessary
[group('docker')]
db-up:
    docker compose up -d --build

# stops and removes the DB container
[group('docker')]
db-down:
    docker compose down

# connects to the DB container and opens psql shell
[group('docker')]
db-exec db:
    docker exec -it test-auth psql -U admin -d {{db}}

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