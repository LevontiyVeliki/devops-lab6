# Go kit — рестораны и заказы

[![CI](https://github.com/LevontiyVeliki/devops-lab6/actions/workflows/ci.yml/badge.svg)](https://github.com/LevontiyVeliki/devops-lab6/actions/workflows/ci.yml)

Запуск: `go run .`. HTTP — 8080, gRPC — 9090. Данные хранятся в памяти до остановки процесса.

- POST /restaurants, GET /restaurants/{id}, PATCH /restaurants/{id}/rating
- POST /orders, GET /orders/{id}, PATCH /orders/{id}/status
- gRPC: dining.Restaurants/Create, GetByID и ChangeRating.

Проверка: `go vet ./...`, `go test -coverprofile=coverage.out ./...`, `go tool cover -html=coverage.out`.

