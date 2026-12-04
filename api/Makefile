DATABASE_URL ?= postgres://monitor:devpass@localhost:5432/monitor?sslmode=disable

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

migrate-new:
	migrate create -ext sql -dir migrations -seq $(name)
