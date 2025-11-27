package transport

import (
	"ProjectThree/internal/usecase"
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
	http.HandleFunc("/start", s.handleStart)
	http.HandleFunc("/stop", s.handleStop)
	fmt.Println("Starting server on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func (s *Service) handleStart(w http.ResponseWriter, r *http.Request) {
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
	err := s.uc.StartProcess(r.Context())
	if err != nil {
		http.Error(w, "Failed to start", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (s *Service) handleStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Вызов метода бизнес логики остановки процесса
	err := s.uc.StopProcess()
	if err != nil {
		http.Error(w, "Failed to stop", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
