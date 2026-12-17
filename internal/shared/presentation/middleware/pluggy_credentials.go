package middleware

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"

	"financeiro-api/internal/shared/domain/model"
)

// Cabeçalhos com as credenciais da Pluggy de quem usa o app (sempre por HTTPS).
const (
	HeaderPluggyClientID     = "X-Pluggy-Client-Id"
	HeaderPluggyClientSecret = "X-Pluggy-Client-Secret"
	HeaderPluggyItemIDs      = "X-Pluggy-Item-Ids"
	HeaderOwnCardNumbers     = "X-Own-Card-Numbers"
)

// PluggyCredentials lê as credenciais dos cabeçalhos e as põe no contexto da requisição.
// Sem elas, 428: o app precisa ser configurado. Nada disso é gravado nem logado.
func PluggyCredentials() fiber.Handler {
	return func(c *fiber.Ctx) error {
		creds := model.PluggyCredentials{
			ClientID:     strings.TrimSpace(c.Get(HeaderPluggyClientID)),
			ClientSecret: strings.TrimSpace(c.Get(HeaderPluggyClientSecret)),
			ItemIDs:      splitCSV(c.Get(HeaderPluggyItemIDs)),
			OwnCards:     splitCSV(c.Get(HeaderOwnCardNumbers)),
		}
		if creds.ClientID == "" || creds.ClientSecret == "" || len(creds.ItemIDs) == 0 {
			return fiber.NewError(fiber.StatusPreconditionRequired,
				"Configure a Pluggy no app: client ID, secret e pelo menos um Item ID")
		}
		for _, n := range creds.OwnCards {
			if !isLast4(n) {
				return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("final de cartão %q não tem 4 dígitos", n))
			}
		}
		c.SetUserContext(model.WithCredentials(c.UserContext(), creds))
		return c.Next()
	}
}

func splitCSV(raw string) []string {
	var out []string
	for _, p := range strings.Split(raw, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func isLast4(s string) bool {
	if len(s) != 4 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
