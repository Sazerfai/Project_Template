package transport

import (
	"ProjectOne/internal/usecase"
	"fmt"
	"log"
	"net/http"
)

type Service struct {
	uc usecase.Usecase
}

func NewService(uc usecase.Usecase) *Service {
	return &Service{uc: uc}
}

func (s *Service) Start() {
	http.HandleFunc("/save", s.handleSave)
	fmt.Println("Starting server on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func (s *Service) handleSave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Читаем данные из формы POST
	data := r.FormValue("data")
	if data == "" {
		http.Error(w, "Missing data", http.StatusBadRequest)
		return
	}

	// Вызов метода бизнес логики -
	// транспорт не знает логику приложения а отвечает только за связь🤙
	err := s.uc.SaveToDB(data)
	if err != nil {
		http.Error(w, "Failed to save", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Data saved successfully"))
}
