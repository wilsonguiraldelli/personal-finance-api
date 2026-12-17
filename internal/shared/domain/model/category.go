package model

// Category é uma categoria de transação da Pluggy, com o nome já em português.
type Category struct {
	ID       string
	Name     string // descriptionTranslated
	ParentID string // vazio nas categorias raiz
}

// Categories indexa as categorias por id e sabe subir até a raiz.
type Categories map[string]Category

// Name devolve o nome em português, ou "Sem categoria".
func (c Categories) Name(id string) string {
	if cat, ok := c[id]; ok && cat.Name != "" {
		return cat.Name
	}
	return "Sem categoria"
}

// Root devolve a categoria de primeiro nível de id (ela mesma, se já for raiz).
// Um id desconhecido é tratado como raiz de si mesmo.
func (c Categories) Root(id string) string {
	seen := 0
	for {
		cat, ok := c[id]
		if !ok || cat.ParentID == "" || seen > 5 {
			return id
		}
		id = cat.ParentID
		seen++
	}
}
