## Visão Geral do Roteamento

O roteador do Latte é construído sobre uma **Radix Tree** (árvore de prefixo comprimida) separada por método HTTP. Isso garante busca rápida sem alocações no heap durante o matching de rotas e detecção imediata de conflitos no startup.

### Métodos HTTP Suportados

Você pode registrar handlers para todos os verbos HTTP padrão, além dos atalhos `WEBHOOK`, `ANY` e `Match`:

```go
package main

import (
	"log"

	latte "github.com/claudiovictors/latte-go"
)

func main() {
	app := latte.New()

	app.GET("/users", listUsers)
	app.POST("/users", createUser)
	app.PUT("/users/:id", replaceUser)
	app.PATCH("/users/:id", updateUser)
	app.DELETE("/users/:id", deleteUser)
	app.OPTIONS("/users", optionsUsers)
	app.HEAD("/health", healthHead)

	// Atalho semântico para webhooks (registra POST)
	app.WEBHOOK("/hooks/stripe", handleStripeWebhook)

	// Responde a todos os métodos padrão (GET, POST, PUT, DELETE, PATCH, OPTIONS, HEAD)
	app.ANY("/ping", func(ctx *latte.Ctx) {
		_ = ctx.JSON(latte.Map{
			"method": ctx.Method(),
			"pong":   true,
		})
	})

	// Registra apenas os métodos informados
	app.Match([]string{"GET", "POST"}, "/contact", handleContact)

	log.Fatal(app.Listen(":8080"))
}
```

---

## Parâmetros de Rota e Wildcards

O Latte suporta três tipos de segmento de rota:

| Tipo | Padrão | Exemplo de URL | Parâmetros Extraídos |
| :--- | :--- | :--- | :--- |
| Estática | `/users/me` | `/users/me` | — |
| Parâmetro | `/users/:id` | `/users/42` | `id = "42"` |
| Múltiplos parâmetros | `/users/:id/posts/:pid` | `/users/7/posts/99` | `id = "7"`, `pid = "99"` |
| Wildcard (catch-all) | `/files/*filepath` | `/files/css/app.css` | `filepath = "css/app.css"` |

### Exemplo prático com parâmetros tipados

```go
app.GET("/users/:id", func(ctx *latte.Ctx) {
	// Retorna erro se "id" não for um inteiro válido
	id, err := ctx.ParamIntOk("id")
	if err != nil {
		_ = ctx.Status(400).Map(latte.Map{
			"error": "o parâmetro id deve ser numérico",
		})
		return
	}

	_ = ctx.JSON(200, latte.Map{
		"user_id": id,
		"pattern": ctx.FullPath(), // "/users/:id"
	})
})

app.GET("/users/:id/score/:val", func(ctx *latte.Ctx) {
	_ = ctx.JSON(200, latte.Map{
		"id":    ctx.ParamInt("id"),
		"score": ctx.ParamFloat("val"),
	})
})

app.GET("/files/*filepath", func(ctx *latte.Ctx) {
	_ = ctx.Text("Arquivo solicitado: " + ctx.Param("filepath"))
})
```

> **Wildcards vazios:** Um wildcard como `/files/*filepath` também casa com `/files` retornando `filepath = ""`.

---

## Precedência e Backtracking na Radix Tree

Quando mais de uma rota poderia atender a um caminho, o Latte sempre resolve nesta ordem de prioridade:

1. **Estática** (`/users/me`)
2. **Parâmetro nomeado** (`/users/:id`)
3. **Wildcard** (`/files/*filepath`)

Se um ramo estático falhar no meio do caminho, o roteador faz **backtracking** automático e restaura os parâmetros acumulados para tentar o ramo com `:parâmetro`:

```go
app.GET("/users/admin/dashboard", func(ctx *latte.Ctx) {
	_ = ctx.Send("painel admin")
})

app.GET("/users/:id/edit", func(ctx *latte.Ctx) {
	_ = ctx.Send("editar usuário " + ctx.Param("id"))
})

// GET /users/admin/dashboard -> "painel admin"
// GET /users/admin/edit      -> "editar usuário admin" (backtracking!)
```

---

## Normalização de Barra Final (`StrictRouting`)

Por padrão (`StrictRouting: false`), barras finais são removidas tanto no registro quanto na requisição:

- `/users/42/` casa normalmente com `/users/:id`.
- `/about/` casa com `/about`.

Para exigir correspondência exata com a barra final, habilite `StrictRouting: true`:

```go
app := latte.New(latte.Config{
	StrictRouting: true,
})
```

---

## Conflitos de Rota Detectados no Startup

Para evitar bugs silenciosos em produção, o Latte gera `panic` imediatamente no startup quando encontra rotas duplicadas ou parâmetros com nomes diferentes na mesma posição:

```go
app.GET("/users/:id", showUser)
app.GET("/users/:id", showUser)      // panic: duplicate route
app.GET("/users/:name/posts", posts) // panic: :name conflita com :id
```

---

## Grupos de Rotas e Escopos

Use `app.Group` para organizar endpoints sob um mesmo prefixo e compartilhar middlewares. Grupos podem ser aninhados livremente:

```go
func main() {
	app := latte.New()
	app.Use(latte.Recover(), latte.Logger())

	// Grupo público v1
	v1 := app.Group("/api/v1")
	v1.GET("/health", healthHandler) // GET /api/v1/health

	// Grupo autenticado
	auth := v1.Group("", authMiddleware)
	auth.GET("/profile", getProfile)    // GET /api/v1/profile
	auth.POST("/tokens", issueToken)    // POST /api/v1/tokens

	// Grupo aninhado com middleware adicional
	admin := auth.Group("/admin", adminOnlyMiddleware)
	admin.DELETE("/users/:id", banUser) // DELETE /api/v1/admin/users/:id
}
```

Você também pode usar `.With(...)` dentro de um grupo para aplicar um middleware extra apenas às rotas registradas naquela chamada:

```go
v1.With(latte.RateLimit(10, time.Minute)).POST("/login", loginHandler)
```

---

## Nomeação e Inspeção de Rotas

Dê nomes lógicos às rotas com `.Name(...)` e consulte todas as rotas registradas usando `app.Routes()`:

```go
app.GET("/users/:id", showUser).Name("users.show")
app.POST("/users", createUser).Name("users.store")

// Exemplo: listar rotas no startup ou expor em ambiente dev
app.GET("/debug/routes", func(ctx *latte.Ctx) {
	_ = ctx.JSON(200, app.Routes())
})
```

Cada item retornado por `app.Routes()` possui `Method`, `Pattern` e `Name`.

---

## Testando Rotas com `httptest`

Como `*latte.App` implementa `http.Handler` (`ServeHTTP`), você testa suas rotas sem abrir porta TCP:

```go
func TestUserRoute(t *testing.T) {
	app := latte.New(latte.Config{DisableBanner: true})

	app.GET("/users/:id", func(ctx *latte.Ctx) {
		id, err := ctx.ParamIntOk("id")
		if err != nil {
			_ = ctx.Status(400).Map(latte.Map{"error": "invalid id"})
			return
		}
		_ = ctx.JSON(200, latte.Map{"id": id})
	})

	req := httptest.NewRequest(http.MethodGet, "/users/42", nil)
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"id":42`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}
```
