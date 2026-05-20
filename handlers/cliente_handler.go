package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
	"github.com/vovo/clientes-api/models"
	"github.com/vovo/clientes-api/repository"
)

type ClienteHandler struct {
	repo *repository.ClienteRepository
}

func NewClienteHandler(repo *repository.ClienteRepository) *ClienteHandler {
	return &ClienteHandler{repo: repo}
}

func (h *ClienteHandler) Criar(w http.ResponseWriter, r *http.Request) {
	var c models.Cliente
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		respondError(w, http.StatusBadRequest, "JSON invalido")
		return
	}

	if strings.TrimSpace(c.Nome) == "" {
		respondError(w, http.StatusBadRequest, "nome eh obrigatorio")
		return
	}

	criado := h.repo.Criar(c)
	respondJSON(w, http.StatusCreated, criado)
}

func (h *ClienteHandler) Listar(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, h.repo.Listar())
}

func (h *ClienteHandler) Buscar(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	c, err := h.repo.BuscarPorID(id)
	if err != nil {
		tratarErro(w, err)
		return
	}
	respondJSON(w, http.StatusOK, c)
}

func (h *ClienteHandler) Atualizar(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var c models.Cliente
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		respondError(w, http.StatusBadRequest, "JSON invalido")
		return
	}

	if strings.TrimSpace(c.Nome) == "" {
		respondError(w, http.StatusBadRequest, "nome eh obrigatorio")
		return
	}

	atualizado, err := h.repo.Atualizar(id, c)
	if err != nil {
		tratarErro(w, err)
		return
	}
	respondJSON(w, http.StatusOK, atualizado)
}

func (h *ClienteHandler) Deletar(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if err := h.repo.Deletar(id); err != nil {
		tratarErro(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, map[string]string{"erro": msg})
}

func tratarErro(w http.ResponseWriter, err error) {
	if errors.Is(err, repository.ErrClienteNaoEncontrado) {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	respondError(w, http.StatusInternalServerError, err.Error())
}
