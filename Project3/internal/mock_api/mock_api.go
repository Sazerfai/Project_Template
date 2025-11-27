package mock_api

import (
	"strconv"
	"time"
)

type MockApi struct {
}

func NewMockApi() *MockApi {
	// Допустим какое то подключение к внешнему источнику данных

	return &MockApi{}
}

func (api *MockApi) GetData() (string, error) {
	return strconv.Itoa(time.Now().Second()), nil
}
