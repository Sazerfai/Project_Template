package main

import (
	"ProjectTwo/internal/config"
	"ProjectTwo/internal/repository"
	"ProjectTwo/internal/transport"
	"ProjectTwo/internal/usecase"
)

func main() {
	// Самая базовая трехслойная структура приложения

	cfg, err := config.New()
	if err != nil {
		// TODO: Почему тут паника?
		panic(err)
	}

	// База данных - постгрес или редис
	db := repository.NewRepo()

	// Бизнес-логика приложения
	uc := usecase.New(cfg, db)

	// Траспортн приложения
	service := transport.NewService(uc)

	service.Start()
}
