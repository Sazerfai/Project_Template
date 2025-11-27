package usecase

import (
	"ProjectTwo/internal/config"
	"ProjectTwo/internal/repository"
	"fmt"
)

type Usecase struct {
	cfg *config.Conf
	db  *repository.Repo
}

func New(
	cfg config.Conf,
	db *repository.Repo,
) Usecase {
	return Usecase{
		cfg: &cfg,
		db:  db,
	}
}

func (u Usecase) SaveToDB(data string) error {
	// Здесь находится бизнес логика метода😎
	// например манипуляция данными, обращение к апи и тд

	fmt.Println("Usecase.SaveToDB:", u.cfg.ServiceName)
	return u.db.SaveToDB(data)
}
