package usecase

import (
	"ProjectOne/internal/repository"
	"fmt"
)

type Usecase struct {
	db *repository.Repo
}

func New(
	db *repository.Repo,
) Usecase {
	return Usecase{
		db: db,
	}
}

func (u Usecase) SaveToDB(data string) error {
	// Здесь находится бизнес логика метода😎
	// например манипуляция данными, обращение к апи и тд

	fmt.Println("Usecase.SaveToDB")
	return u.db.SaveToDB(data)
}
