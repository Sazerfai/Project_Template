package main

import (
	"fmt"
)

//TODO: Реализовать потокобезопасный счётчик:
//TODO: Тип type Counter struct { value int; mu sync.Mutex }.
//TODO: Методы Inc() и Value().
//TODO: Запустить, 100 горутин, каждая инкрементирует счётчик 1000 раз.
//TODO: В конце вывести итоговое значение и убедиться, что оно корректно.

type Counter struct {
}

func (c *Counter) Inc() {
}

func (c *Counter) Value() int {
	return 0
}

func RunCounter() {
	c := &Counter{}
	fmt.Println("final:", c.Value())
}
