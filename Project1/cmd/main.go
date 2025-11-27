package main

import (
	"ProjectOne/internal/repository"
	"ProjectOne/internal/transport"
	"ProjectOne/internal/usecase"
)

func main() {
	// Самая базовая трехслойная структура приложения

	// База данных - постгрес или редис
	db := repository.NewRepo()

	// Бизнес-логика приложения
	uc := usecase.New(db)

	// Траспортн приложения
	service := transport.NewService(uc)

	service.Start()
}
