package model

import "time"

// Item é uma conexão com uma instituição na Pluggy.
type Item struct {
	ID            string
	ConnectorID   int // id do conector na Pluggy (200 = MeuPluggy)
	ConnectorName string
	ImageURL      string // logo do banco (connector.imageUrl)
	PrimaryColor  string // cor do banco com # (connector.primaryColor)
	Status        string
	LastUpdatedAt *time.Time
}
