package model

import "errors"

var (
	ErrNameRequired        = errors.New("nome é obrigatório")
	ErrPasswordRequired    = errors.New("senha é obrigatória")
	ErrEmailRequired       = errors.New("email é obrigatório")
	ErrClienteNotFound     = errors.New("cliente não encontrado")
	ErrProdutoNotFound     = errors.New("produto não encontrado")
	ErrPedidoNotFound      = errors.New("pedido não encontrado")
	ErrEmailAlreadyExist   = errors.New("email já cadastrado")
	ErrEstoqueInsuficiente = errors.New("estoque insuficiente")
	ErrPedidoSemItens      = errors.New("pedido deve conter pelo menos um item")
	ErrQuantidadeInvalida  = errors.New("quantidade deve ser maior que zero")
	ErrStatusInvalido      = errors.New("status do pedido não permite essa operação")
)
