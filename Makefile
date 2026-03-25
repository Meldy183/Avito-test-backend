up:
	docker compose up --build

down:
	docker compose down

seed:
	docker compose exec postgres psql -U postgres -d booking -c "\
	INSERT INTO rooms (room_id, name, description, capacity) VALUES \
	  ('11111111-1111-1111-1111-111111111111', 'Переговорка A', 'Большой зал', 10), \
	  ('22222222-2222-2222-2222-222222222222', 'Переговорка B', 'Малый зал', 4) \
	ON CONFLICT DO NOTHING; \
	INSERT INTO schedules (schedule_id, room_id, days_of_week, start_time, end_time) VALUES \
	  (gen_random_uuid(), '11111111-1111-1111-1111-111111111111', '{1,2,3,4,5}', '09:00', '18:00'), \
	  (gen_random_uuid(), '22222222-2222-2222-2222-222222222222', '{1,2,3,4,5}', '10:00', '17:00') \
	ON CONFLICT DO NOTHING;"

test:
	go test ./... -count=1

coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out

lint:
	golangci-lint run ./...

.PHONY: up down seed test coverage lint
