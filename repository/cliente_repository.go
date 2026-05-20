package repository

import (
	"errors"
	"sync"

	"github.com/google/uuid"
	"github.com/vovo/clientes-api/models"
)

var ErrClienteNaoEncontrado = errors.New("cliente nao encontrado")

type ClienteRepository struct {
	mu       sync.RWMutex
	clientes map[string]models.Cliente
}

func NewClienteRepository() *ClienteRepository {
	return &ClienteRepository{
		clientes: make(map[string]models.Cliente),
	}
}

func (r *ClienteRepository) Criar(c models.Cliente) models.Cliente {
	r.mu.Lock()
	defer r.mu.Unlock()

	c.ID = uuid.NewString()
	r.clientes[c.ID] = c
	return c
}

func (r *ClienteRepository) Listar() []models.Cliente {
	r.mu.RLock()
	defer r.mu.RUnlock()

	lista := make([]models.Cliente, 0, len(r.clientes))
	for _, c := range r.clientes {
		lista = append(lista, c)
	}
	return lista
}

func (r *ClienteRepository) BuscarPorID(id string) (models.Cliente, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	c, ok := r.clientes[id]
	if !ok {
		return models.Cliente{}, ErrClienteNaoEncontrado
	}
	return c, nil
}

func (r *ClienteRepository) Atualizar(id string, dados models.Cliente) (models.Cliente, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.clientes[id]; !ok {
		return models.Cliente{}, ErrClienteNaoEncontrado
	}

	dados.ID = id
	r.clientes[id] = dados
	return dados, nil
}

func (r *ClienteRepository) Deletar(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.clientes[id]; !ok {
		return ErrClienteNaoEncontrado
	}
	delete(r.clientes, id)
	return nil
}
