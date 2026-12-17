# personal-finance-api

API em Go (Fiber) que serve de ponte entre o app [personal-finance-app](https://github.com/wilsonguiraldelli/personal-finance-app)
e o open finance da [Pluggy](https://pluggy.ai). Ela busca contas, saldos, faturas de cartão e lançamentos de
vários bancos e devolve tudo já calculado numa única chamada, `GET /api/v1/sync`. O app grava o resultado no
SQLite do celular.

A API não guarda nenhum dado nem credencial. O client ID, o secret, os Item IDs e os finais dos cartões ficam no
app (Keychain do iPhone) e chegam em cada requisição, em cabeçalhos, por HTTPS.

## Sumário

1. [Configurar a Pluggy](#1-configurar-a-pluggy)
2. [Rodar localmente](#2-rodar-localmente)
3. [Testes e qualidade](#3-testes-e-qualidade)
4. [Docker](#4-docker)
5. [Deploy no Render](#5-deploy-no-render)
6. [A rota /sync](#6-a-rota-sync)
7. [Estrutura do código](#7-estrutura-do-código)

## 1. Configurar a Pluggy

Você vai precisar de quatro coisas, que depois serão informadas **no app** (não na API):

| O quê | Onde pegar |
|---|---|
| Client ID e Client Secret | Dashboard da Pluggy, na sua aplicação |
| Item IDs (um por banco) | Dashboard da Pluggy, na Demo da aplicação |
| Finais dos seus cartões (opcional) | Fatura ou app do banco |

### 1.1 Conectar os bancos no Meu Pluggy

1. Crie uma conta em [meu.pluggy.ai](https://meu.pluggy.ai) (pede CPF).
2. Em **Conexões**, conecte cada banco pelo open finance (Nubank, C6, Bradesco etc.). O banco abre, você
   autoriza o compartilhamento e volta para o Meu Pluggy.
3. O Meu Pluggy atualiza os dados de cada banco uma vez por dia. Não dá para forçar a atualização por aqui.

### 1.2 Criar a aplicação no dashboard

1. Crie uma conta de desenvolvedor em [dashboard.pluggy.ai](https://dashboard.pluggy.ai).
2. Em **Applications**, crie uma aplicação (a de desenvolvimento serve).
3. Abra a aplicação e copie o **Client ID** e o **Client Secret**. Guarde o secret em lugar seguro: ele dá
   acesso aos seus dados bancários.

### 1.3 Copiar os Item IDs

Cada banco conectado vira um *item* na sua aplicação.

1. Na aplicação, clique em **Ir para Demo**.
2. Conecte o conector **MeuPluggy**, entre com a conta do Meu Pluggy e autorize. Cada banco do Meu Pluggy
   aparece como uma conexão.
3. Em cada conexão, abra o menu **⋮** e use **Copiar Item ID**. Repita para todos os bancos.

Para incluir um banco novo depois: conecte no Meu Pluggy, repita a Demo e copie o novo Item ID.

### 1.4 Informar tudo no app

No app, abra **Perfil > Conexão com a Pluggy** (no primeiro acesso essa tela abre sozinha) e preencha:

- **Client ID** e **Client Secret**;
- **Item IDs**, um por linha (ou separados por vírgula);
- **Finais dos seus cartões** (opcional), com 4 dígitos, por exemplo `1234, 5678`.

Toque em **Testar e salvar**. O app faz a primeira sincronização com essas credenciais e só salva se a Pluggy
aceitar.

Os finais dos cartões servem para quem tem cartões adicionais na mesma fatura. Num cartão em que alguma compra
traz um desses finais, **Meus gastos** conta só as compras desses finais (compras sem final, como anuidade e IOF,
contam como suas). Os outros cartões contam tudo. O valor inteiro da fatura continua aparecendo no detalhe do
cartão.

## 2. Rodar localmente

Pré-requisitos: Go 1.26.5 (o `go.mod` pede essa versão; com goenv, `goenv install 1.26.5`) e `make`.

```bash
cp .env.example .env
openssl rand -hex 32     # cole o resultado em APP_API_TOKEN no .env
make run                 # sobe em http://localhost:8080
```

O Go não lê o `.env` sozinho: o `make run` exporta as variáveis antes de rodar. Para rodar sem o make,
exporte as variáveis no shell e use `go run .`.

### Variáveis (.env)

| Variável | Padrão | Para que serve |
|---|---|---|
| `PORT` | `8080` | Porta HTTP. No Render, não defina (ele define sozinho). |
| `ENVIRONMENT` | `dev` | `dev` ou `prod`. |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` ou `error`. |
| `CORS_ORIGINS` | `*` | Origens aceitas pelo CORS. |
| `APP_API_TOKEN` | vazio | Token que o app manda em `Authorization: Bearer <token>`. Vazio desliga a checagem, o que só é aceito com `ENVIRONMENT=dev`. |
| `PLUGGY_BASE_URL` | `https://api.pluggy.ai` | Endereço da API da Pluggy. |
| `RATE_LIMIT_IP` | `180` | Requisições por minuto por IP (0 desliga). |
| `RATE_LIMIT_CREDENTIAL` | `120` | Requisições por minuto por conta da Pluggy (0 desliga). |
| `PROXY_HEADER` | vazio | Cabeçalho com o IP real atrás de proxy, por exemplo `X-Forwarded-For`. |

O `.env` está no `.gitignore` e nunca deve ir para o git.

### Testar com curl

```bash
curl localhost:8080/health
```

A rota de dados precisa do token e das credenciais da Pluggy nos cabeçalhos (troque os valores entre `< >`):

```bash
curl "localhost:8080/api/v1/sync?from=2026-11-01" \
  -H "Authorization: Bearer <APP_API_TOKEN>" \
  -H "X-Pluggy-Client-Id: <client id>" \
  -H "X-Pluggy-Client-Secret: <client secret>" \
  -H "X-Pluggy-Item-Ids: <item id 1>,<item id 2>" \
  -H "X-Own-Card-Numbers: 1234,5678"
```

Para o app no celular falar com a API local, use o IP do Mac na mesma rede Wi-Fi
(`http://192.168.x.x:8080`), não `localhost`. Depois de atualizar o código, pare o processo antigo antes de
rodar de novo: ele segura a porta 8080.

## 3. Testes e qualidade

```bash
make test     # go test -race ./...
make lint     # gofmt -l . && go vet ./...
make cover    # cobertura total
make build    # binário estático em bin/api
```

Os testes não chamam a Pluggy de verdade: usam um provedor falso (`internal/shared/testutil`) e servidores HTTP
de teste.

## 4. Docker

O `Dockerfile` compila um binário estático e roda numa imagem Alpine com certificados e fuso horário, como
usuário sem privilégios.

```bash
make docker                                         # docker build -t financeiro-api .
docker run --rm -p 8080:8080 --env-file .env financeiro-api
```

## 5. Deploy no Render

A API roda no [Render](https://render.com) como **Web Service** com runtime **Docker**, usando o `Dockerfile`
deste repositório.

1. No Render, **New > Web Service** e escolha este repositório no GitHub, branch `main`.
2. Runtime: **Docker**. Plano: **Free** serve para uso pessoal.
3. **Health Check Path**: `/health`.
4. Em **Environment**, cadastre:

   | Variável | Valor |
   |---|---|
   | `ENVIRONMENT` | `prod` |
   | `LOG_LEVEL` | `info` |
   | `CORS_ORIGINS` | `*` |
   | `PLUGGY_BASE_URL` | `https://api.pluggy.ai` |
   | `APP_API_TOKEN` | um token novo, gerado com `openssl rand -hex 32` |
   | `RATE_LIMIT_IP` | `180` |
   | `RATE_LIMIT_CREDENTIAL` | `120` |
   | `PROXY_HEADER` | `X-Forwarded-For` |

   **Não defina `PORT`**: o Render escolhe a porta e a passa para o container.
   Não cadastre credenciais da Pluggy: elas vêm do app.
5. Com **Auto-Deploy** ligado, cada push na `main` publica uma versão nova.
6. Copie a URL do serviço (`https://<seu-servico>.onrender.com`) e o token para o `.env` do app
   (`EXPO_PUBLIC_API_URL` e `EXPO_PUBLIC_API_TOKEN`) e gere o app de novo.

O Render já entrega HTTPS, que é obrigatório: as credenciais da Pluggy passam nos cabeçalhos.

**Plano gratuito dorme.** Depois de uns 15 minutos sem uso o serviço para, e a primeira requisição seguinte
demora cerca de um minuto para acordar. Por isso o app faz uma chamada só (`/sync`) e espera até 90 segundos.

Nunca coloque o token, a URL com segredos ou credenciais da Pluggy no git, em issues ou em prints.

## 6. A rota /sync

Rotas:

- `GET /health`: pública, devolve `{"status":"ok"}`.
- `GET /api/v1/sync?from=AAAA-MM-DD`: todos os dados de `from` até hoje. `from` pode ir até 220 dias atrás.

Cabeçalhos de `/api/v1/*`:

| Cabeçalho | Obrigatório | Conteúdo |
|---|---|---|
| `Authorization` | sim (fora de dev) | `Bearer <APP_API_TOKEN>` |
| `X-Pluggy-Client-Id` | sim | Client ID da Pluggy |
| `X-Pluggy-Client-Secret` | sim | Client Secret da Pluggy |
| `X-Pluggy-Item-Ids` | sim | Item IDs separados por vírgula |
| `X-Own-Card-Numbers` | não | Finais (4 dígitos) dos seus cartões, separados por vírgula |

A resposta segue o envelope `{ "data", "code" }`. Em `data` vêm `connections`, `accounts`, `bills` e
`transactions`, já resolvidos: cada lançamento traz `bill_id`, `spend_amount` (quanto conta como gasto) e
`not_spending` (`own_transfer`, `investment`, `bill_payment` ou `additional`) quando não é gasto. O campo
`rules_version` sobe quando uma regra de cálculo muda, e o app refaz a sincronização completa.

Erros saem como `{ "message", "error", "code" }`:

| Status | Quando |
|---|---|
| 400 | `from` ausente, em formato errado ou fora da janela; final de cartão sem 4 dígitos |
| 401 | Token ausente ou errado |
| 403 | A Pluggy recusou o client ID ou o secret |
| 422 | Um dos Item IDs não existe para essas credenciais |
| 428 | Faltam credenciais da Pluggy (app não configurado) |
| 429 | Limite de requisições por minuto |
| 502 | A Pluggy respondeu com erro ou está fora do ar |

### Regras de cálculo

- **Mês da fatura** = mês anterior ao vencimento (a que vence em 08/01 é a de dezembro).
- **Fatura aberta** usa o saldo atual do cartão na Pluggy. Faturas fechadas vêm das bills da Pluggy; as que
  já venceram aparecem como "Vencida", porque a Pluggy não informa se foram pagas.
- **Pagamento de fatura**, transferências entre contas próprias e investimentos não contam como gasto.
- **Categorias** vêm em português da Pluggy e são agrupadas pela categoria de primeiro nível.

## 7. Estrutura do código

```
cmd/api/              servidor Fiber, middlewares e rotas
internal/di/          container de dependências
internal/modules/
  accounts/           regras de gastos das contas
  cards/              faturas, cartões próprios e adicionais
  sync/               rota /sync: use case, mapper, DTOs e handler
internal/shared/
  domain/             modelos, enums, interfaces e erros
  application/        catálogo de categorias, mappers e helpers
  infrastructure/     cliente HTTP e serviço da Pluggy, leitura das variáveis
  presentation/       middlewares (token, credenciais, rate limit, log) e respostas
pkg/logger/           logger (slog)
```

## Licença

MIT. Veja [LICENSE](LICENSE).
