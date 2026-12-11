## O que é o Latte?

O **Latte** é um framework web minimalista, rápido e ergonômico escrito em **Go**, construído diretamente sobre `net/http`. Seu nome vem do italiano *latte* (leite): simples, suave e combina com qualquer arquitetura.

Ele foi projetado para quem quer construir **APIs REST**, **microsserviços** e **aplicações web** com alta performance, baixo consumo de memória e código limpo — sem magia oculta nem dezenas de dependências externas.

---

## Por que escolher o Latte?

O Latte combina a fluência de rotas estilo Express/Laravel com a velocidade e segurança de tipos do Go, sendo ideal para:

- Construir **APIs REST de alto throughput** com serialização JSON em buffers recicláveis.
- Desenvolver **microsserviços** que precisam lidar com muitas requisições concorrentes sem pressão no Garbage Collector.
- Criar **aplicações web server-rendered** com templates HTML pré-compilados e arquivos estáticos.
- Prototipar serviços web rapidamente com **mínimo boilerplate**.

### Principais recursos do Latte

- **Radix Tree Router zero-alloc** — Roteamento por árvore de prefixo comprimida por método HTTP, sem alocações no matching e com precedência automática (`estática` > `:parâmetro` > `*wildcard`).
- **Hot Path Lock-Free** — Cadeias de middleware são pré-construídas por rota e lidas via `atomic.Pointer`, evitando disputa de mutex no núcleo.
- **Contexto em Pool (`*latte.Ctx`)** — Contextos e buffers de resposta são reciclados com `sync.Pool`, armazenando até 16 parâmetros de rota inline sem alocar no heap.
- **Proteção contra crashes** — O middleware `latte.Recover()` captura panics, registra o stack trace e devolve `500` JSON limpo.
- **Binding & Uploads** — `ctx.Bind` decodifica JSON ou formulários automaticamente, e `ctx.Move` salva uploads com sanitização segura de nomes.
- **Grupos e Middlewares Fluentes** — Organize rotas com `app.Group` e componha middlewares via `app.Use`, `app.With` ou `route.Use`.
- **Configuração `.env` e `.toml`** — Leitura nativa de `.env` (com `export` e expansão `${VAR}`) e suporte a `.toml` via `BurntSushi/toml`.
- **Núcleo sem bloat** — Todo o core usa apenas a biblioteca padrão do Go (exceto `github.com/BurntSushi/toml` para `.toml`).

---

## Pré-requisitos

- **Go**: versão **1.22 ou superior** ([go.dev](https://go.dev/)).
- Conhecimento básico da sintaxe Go e módulos (`go mod`).

---

## Instalação

Com suporte a Go Modules, inicialize seu módulo (se ainda não tiver um `go.mod`) e instale o Latte:

```bash
mkdir meu-app && cd meu-app
go mod init meu-app
go get github.com/claudiovictors/latte-go@latest
```

Em seguida, importe o pacote no seu código:

```go
import latte "github.com/claudiovictors/latte-go"
```

Para fixar uma versão específica:

```bash
go get github.com/claudiovictors/latte-go@v1.0.8
```

### Trabalhando com cópia local

Se estiver modificando o código do Latte localmente e quiser apontar sua aplicação para essa pasta, adicione um `replace` ao `go.mod`:

```go
replace github.com/claudiovictors/latte-go => ../latte-go
```

---

## Sua Primeira Aplicação Latte

Aqui está um exemplo completo que demonstra a simplicidade do Latte. Crie um arquivo `main.go`:

```go
package main

import (
	"log"
	"net/http"

	latte "github.com/claudiovictors/latte-go"
)

func main() {
	// Cria a instância do Latte
	app := latte.New()

	// Middlewares globais recomendados: recuperação de panic e log assíncrono
	app.Use(latte.Recover(), latte.Logger())

	// Define um endpoint GET simples
	app.GET("/ping", func(ctx *latte.Ctx) {
		_ = ctx.JSON(http.StatusOK, latte.Map{
			"message": "pong",
		})
	})

	// Inicia o servidor na porta 8080 com graceful shutdown
	log.Fatal(app.ListenWithGracefulShutdown(":8080"))
}
```

### Como executar

1. Salve o código acima como `main.go`.
2. Execute a aplicação no terminal:

```bash
go run main.go
```

3. Abra o navegador ou use `curl` em `http://localhost:8080/ping`.

Você verá a seguinte resposta JSON:

```json
{"message":"pong"}
```

### O que este exemplo demonstra

- Criação de uma aplicação com `latte.New()`.
- Registro de middlewares globais com `app.Use(latte.Recover(), latte.Logger())`.
- Definição de um endpoint HTTP `GET` usando `func(ctx *latte.Ctx)`.
- Retorno de resposta JSON usando `ctx.JSON` e `latte.Map`.
- Inicialização do servidor com encerramento gracioso (`ListenWithGracefulShutdown`).

---

## Exemplo Completo com Templates, Parâmetros e Config

Em projetos reais, você normalmente combina arquivos estáticos, templates HTML, `.env`/`.toml` e rotas parametrizadas:

```go
package main

import (
	"log"
	"net/http"

	latte "github.com/claudiovictors/latte-go"
)

func main() {
	app := latte.New(latte.Config{
		View:            "views/*.html",
		ReloadTemplates: true, // apenas em desenvolvimento
		Static:          "public/",
		StaticPrefix:    "/public",
		EnvFiles:        []string{".env", "config.toml"},
	})

	app.Use(latte.Recover(), latte.Logger(), latte.RequestID())

	// Leia variáveis de configuração no startup, não a cada requisição
	appName := app.Env("APP_NAME", "Latte App")

	app.GET("/", func(ctx *latte.Ctx) {
		_ = ctx.Render("index", latte.Map{
			"title": appName,
		})
	})

	app.GET("/users/:id", func(ctx *latte.Ctx) {
		id, err := ctx.ParamIntOk("id")
		if err != nil {
			_ = ctx.Status(http.StatusNotFound).Map(latte.Map{
				"message": "usuário não encontrado",
			})
			return
		}

		_ = ctx.JSON(http.StatusOK, latte.Map{
			"id":         id,
			"request_id": ctx.GetString("request_id"),
		})
	})

	port := app.Env("APP_PORT", ":8080")
	log.Fatal(app.ListenWithGracefulShutdown(port))
}
```

> **Importante:** Registre todas as rotas e middlewares antes de chamar `Listen`, `ListenTLS` ou `ListenWithGracefulShutdown`.

---

## Configuração da Aplicação (`latte.Config`)

A struct `latte.Config` aceita zero-value válido e permite ajustar todos os aspectos do servidor:

| Campo | Padrão | Descrição |
| :--- | :--- | :--- |
| `View` | `""` | Padrão glob para templates (`views/*.html` ou `views/**/*.html`). |
| `ViewFuncs` | `nil` | `template.FuncMap` com helpers customizados para os templates. |
| `ReloadTemplates` | `false` | Recompila templates alterados no disco (ideal em desenvolvimento). |
| `Static` | `""` | Diretório de arquivos estáticos montado automaticamente. |
| `StaticPrefix` | `"/"` | Prefixo de URL para o diretório `Static`. |
| `Env` / `Ambient` | `""` | Caminho de um arquivo `.env` ou `.toml` carregado no startup. |
| `EnvFiles` | `nil` | Lista de arquivos `.env` ou `.toml` carregados em sequência. |
| `MaxBodyBytes` | `10 MB` | Limite máximo do corpo da requisição (`*http.MaxBytesError`). |
| `ReadHeaderTimeout` | `10s` | Protege contra clientes lentos (Slowloris). |
| `ReadTimeout` | `0` | Timeout máximo de leitura da requisição no servidor HTTP. |
| `WriteTimeout` | `0` | Timeout máximo de escrita da resposta. |
| `IdleTimeout` | `0` | Tempo limite de conexões keep-alive ociosas. |
| `StrictRouting` | `false` | Quando `false`, normaliza barras finais (`/users/` -> `/users`). |
| `TrustProxyHeaders` | `false` | Permite que `ctx.IP()` leia `X-Forwarded-For` e `X-Real-IP` atrás de proxy. |
| `DisableBanner` | `false` | Suprime o banner de inicialização no console. |
| `ErrorHandler` | padrão JSON | Callback global para erros internos do framework. |
| `NotFoundHandler` | padrão JSON | Handler customizado para requisições sem rota correspondente (`404`). |

---

## Arquivos `.env` e `.toml`

O Latte carrega arquivos `.env` nativamente (com suporte a comentários `#`, `export KEY=VALUE`, aspas simples literais, aspas duplas com escapes e expansão `${VAR}`) e arquivos `.toml`:

```ini
# .env
APP_NAME="Latte API"
APP_PORT=:8080
DEBUG=true
BASE_URL=http://localhost${APP_PORT}
```

```toml
# config.toml
[app]
name = "Latte API"
version = "1.0.8"

[server]
port = 8080
```

Leitura tipada e binding em struct:

```go
port := app.Env("APP_PORT", ":8080")
workers := app.EnvInt("WORKERS", 4)
ratio := app.EnvFloat("SAMPLE_RATE", 0.5)
debug := app.EnvBool("DEBUG", false)

// Chaves aninhadas do TOML são achatadas automaticamente
tomlPort := app.EnvInt("server.port") // ou app.EnvInt("SERVER_PORT")

// Ou decodifique o TOML diretamente para uma struct tipada
var cfg struct {
	App struct {
		Name    string `toml:"name"`
		Version string `toml:"version"`
	} `toml:"app"`
	Server struct {
		Port int `toml:"port"`
	} `toml:"server"`
}
_ = app.BindConfig(&cfg)
```

Ordem de precedência: **Variável do SO** -> **`.env` / `.toml` carregado** -> **Valor padrão opcional**. Variáveis já definidas no sistema operacional nunca são sobrescritas.

---

## Ciclo de Vida do Servidor

```go
// HTTP padrão
app.Listen(":8080") // ou app.Listen("8080")

// HTTPS com certificado TLS
app.ListenTLS(":8443", "cert.pem", "key.pem")

// Graceful shutdown (espera SIGINT/SIGTERM e aguarda requisições em andamento por até 10s)
app.ListenWithGracefulShutdown(":8080")

// Timeout customizado para o shutdown (ex: 30s)
app.ListenWithGracefulShutdown(":8080", 30*time.Second)
```

---

## Benchmarks

Medidos com `go test -v -bench=. -benchmem ./...` em `linux/amd64` (`Intel Core m5-6Y54 @ 1.10GHz`, Go 1.26.8):

| Benchmark | Tempo / op | Bytes / op | Alocações / op |
| :--- | :--- | :--- | :--- |
| `BenchmarkCtxParamNoAlloc-4` | **439.1 ns/op** | 24 B/op | 2 allocs/op |
| `BenchmarkParamRoute-4` | **1915 ns/op** | 1008 B/op | 9 allocs/op |
| `BenchmarkStaticJSON-4` | **2648 ns/op** | 1136 B/op | 13 allocs/op |

*(Em `BenchmarkStaticJSON` e `BenchmarkParamRoute`, as alocações são dominadas por `httptest.NewRecorder()` e `encoding/json`.)*

---

## Próximos Passos

Explore cada módulo da documentação para aprofundar o uso do Latte:

- [Roteamento](/docs/roteamento) — Parâmetros, wildcards, grupos e testes de rota.
- [Middlewares](/docs/middlewares) — Fluxo de execução e middlewares nativos prontos para produção.
- [Request & Response](/docs/request-response) — Leitura de dados, uploads e respostas encadeáveis.
- [API JSON](/docs/api-json) — CRUD REST completo, binding e webhooks HMAC.
- [Arquivos Estáticos](/docs/arquivos-estaticos) — Assets estáticos, downloads seguros e templates HTML.
- [Error Handling](/docs/error-handling) — Erros centralizados, 404 customizado e `Recover`.
