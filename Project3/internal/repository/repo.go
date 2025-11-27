package repository

import "fmt"

type Repo struct {
	// Какие то настройки базы или конфиг
	// но у нас имитация базы поэтому ничего нет
}

func NewRepo() *Repo {
	return &Repo{}
}

func (r *Repo) SaveToDB(data string) error {
	// Имитация записи в базу данных
	fmt.Println("Mock saving to DB:", data)
	return nil
}
