package interfaces

import "errors"

var (
	// ErrNotFound: o recurso não existe na Pluggy ou não pertence aos items configurados.
	ErrNotFound = errors.New("recurso não encontrado")
	// ErrProvider: a Pluggy respondeu com erro ou ficou fora do ar.
	ErrProvider = errors.New("falha ao consultar o open finance")
	// ErrNotConfigured: a requisição chegou sem as credenciais da Pluggy (app não configurado).
	ErrNotConfigured = errors.New("credenciais da Pluggy não configuradas")
	// ErrInvalidCredentials: a Pluggy recusou o client ID ou o secret.
	ErrInvalidCredentials = errors.New("credenciais da Pluggy inválidas")
	// ErrUnknownItem: um dos Item IDs configurados não existe para estas credenciais.
	ErrUnknownItem = errors.New("Item ID não encontrado na Pluggy")
	// ErrInvalidFrom: a data inicial da sincronização falta, está em formato errado ou é antiga demais.
	ErrInvalidFrom = errors.New("data inicial da sincronização inválida")
)
