package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/vovo/clientes-api/handlers"
	"github.com/vovo/clientes-api/repository"
)

func main() {
	repo := repository.NewClienteRepository()
	handler := handlers.NewClienteHandler(repo)

	r := mux.NewRouter()

	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/clientes", handler.Listar).Methods(http.MethodGet)
	api.HandleFunc("/clientes", handler.Criar).Methods(http.MethodPost)
	api.HandleFunc("/clientes/{id}", handler.Buscar).Methods(http.MethodGet)
	api.HandleFunc("/clientes/{id}", handler.Atualizar).Methods(http.MethodPut)
	api.HandleFunc("/clientes/{id}", handler.Deletar).Methods(http.MethodDelete)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("API da vovo rodando em http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
