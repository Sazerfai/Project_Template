package main

import (
	"ProjectThree/internal/config"
	"ProjectThree/internal/repository"
	"ProjectThree/internal/transport"
	"ProjectThree/internal/usecase"
)

func main() {
	// Самая базовая трехслойная структура приложения

	cfg, err := config.New()
	if err != nil {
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
