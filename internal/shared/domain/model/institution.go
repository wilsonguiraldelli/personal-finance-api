package model

import "strings"

// meuPluggyConnectorID é o conector "MeuPluggy": ele repassa conexões feitas no app Meu Pluggy,
// e por isso o item não diz qual é o banco de verdade.
const meuPluggyConnectorID = 200

// IsAggregator diz se o item veio por um conector que esconde o banco real (MeuPluggy).
func (i Item) IsAggregator() bool {
	return i.ConnectorID == meuPluggyConnectorID || strings.EqualFold(strings.ReplaceAll(i.ConnectorName, " ", ""), "meupluggy")
}

type bankInfo struct {
	name  string
	color string
}

// banksByCode traz nome e cor dos bancos mais comuns pelo código COMPE.
var banksByCode = map[string]bankInfo{
	"001": {"Banco do Brasil", "#fcd700"},
	"033": {"Santander", "#ec0000"},
	"077": {"Inter", "#ff7a00"},
	"104": {"Caixa", "#005ca9"},
	"208": {"BTG Pactual", "#0d2a54"},
	"237": {"Bradesco", "#cc092f"},
	"260": {"Nubank", "#820ad1"},
	"290": {"PagBank", "#1bb99a"},
	"323": {"Mercado Pago", "#00b1ea"},
	"336": {"C6 Bank", "#000000"},
	"341": {"Itaú", "#ec7000"},
	"380": {"PicPay", "#21c25e"},
	"748": {"Sicredi", "#3fa110"},
	"756": {"Sicoob", "#003641"},
}

// RealInstitution descobre o banco de um item agregado a partir das contas dele:
// pelo código COMPE da conta corrente ou, sem código conhecido, pelo nome dela (até o " - ").
func RealInstitution(accounts []Account) (name, color string, ok bool) {
	var fallback string
	for _, a := range accounts {
		if !a.IsBank() {
			continue
		}
		code := strings.TrimLeft(a.BankCode, "0")
		for k, b := range banksByCode {
			if strings.TrimLeft(k, "0") == code && code != "" {
				return b.name, b.color, true
			}
		}
		if fallback == "" {
			fallback, _, _ = strings.Cut(a.Name, " - ")
			fallback = strings.TrimSpace(fallback)
		}
	}
	return fallback, "", fallback != ""
}
