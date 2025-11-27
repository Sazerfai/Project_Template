package usecase

import (
	"ProjectThree/internal/config"
	mock "ProjectThree/internal/mock_api"
	"ProjectThree/internal/repository"
	"context"
	"fmt"
	"time"
)

type Usecase struct {
	cfg *config.Conf
	db  *repository.Repo
	api *mock.MockApi

	cancel context.CancelFunc
}

func New(
	cfg config.Conf,
	db *repository.Repo,
) Usecase {
	api := mock.NewMockApi()

	return Usecase{
		cfg: &cfg,
		db:  db,
		api: api,
	}
}

func (u *Usecase) StartProcess(ctx context.Context) error {
	// TODO: Объяснить что происходит в этом методе

	// TODO: Какие архитектурные проблемы у такого подхода? Как можно оптимизировать или изменить?

	go func() {
		ticker := time.NewTicker(u.cfg.ProcessDuration)
		defer ticker.Stop()

		for {
			// TODO Объяснить что делается в select и как оно отработает?
			select {
			case <-ctx.Done():
				fmt.Println("Worker stopped")
				return
			case <-ticker.C:
				apiData, err := u.api.GetData()
				if err != nil {
					fmt.Println("Error GetData:", err)
					return
				}

				fmt.Println("Usecase api data:", apiData)

				if err := u.db.SaveToDB(apiData); err != nil {
					fmt.Println("Error SaveToDB:", err)
				}
			}
		}
	}()

	return nil
}

func (u *Usecase) StopProcess() error {
	// TODO: Реализовать метод остановки процесса
	return nil
}
