## Filosofia de Error Handling no Latte

No Latte, os handlers possuem assinatura `func(ctx *latte.Ctx)` e não retornam `error`. Esse design mantém a assinatura uniforme entre rotas e middlewares:

- **Erros esperados da aplicação** (validação, registro inexistente, não autorizado) são respondidos diretamente no handler com `ctx.Status(...).Map(...)` ou `ctx.JSON(...)`.
- **Erros internos do framework** (falha ao serializar JSON ou renderizar um template) são encaminhados ao `ErrorHandler`.
- **Panics inesperados** são capturados pelo middleware `latte.Recover()`.

---

## Handler Global de Erros (`ErrorHandler`)

Por padrão, quando `ctx.JSON` ou `ctx.Render` encontra um erro interno, o Latte responde `500 Internal Server Error` com `{"error": err.Error()}`.

Você pode personalizar esse comportamento em `latte.Config.ErrorHandler` — por exemplo, para registrar o erro com `request_id` e diferenciar respostas JSON de HTML:

```go
app := latte.New(latte.Config{
	ErrorHandler: func(ctx *latte.Ctx, err error) {
		reqID := ctx.GetString("request_id")
		log.Printf("[error] req=%s %s %s: %v", reqID, ctx.Method(), ctx.Path(), err)

		if strings.HasPrefix(ctx.Path(), "/api") {
			_ = ctx.Status(http.StatusInternalServerError).JSON(latte.Map{
				"error":      "erro interno ao processar a requisição",
				"request_id": reqID,
			})
			return
		}

		_ = ctx.Status(http.StatusInternalServerError).HTML(
			"<h1>500 — Erro interno</h1><p>Tente novamente em instantes.</p>",
		)
	},
})
```

---

## Página 404 Customizada (`NotFound`)

Quando nenhuma rota dinâmica ou arquivo estático corresponde à requisição, o Latte executa os middlewares globais (`Logger`, `CORS`, `RequestID`, etc.) e em seguida chama o handler `NotFound`.

Você pode defini-lo via `latte.Config.NotFoundHandler` ou de forma fluente com `app.NotFound(...)`:

```go
app.NotFound(func(ctx *latte.Ctx) {
	if strings.HasPrefix(ctx.Path(), "/api") {
		_ = ctx.Status(http.StatusNotFound).JSON(latte.Map{
			"error": "endpoint não encontrado",
			"path":  ctx.Path(),
		})
		return
	}

	_ = ctx.Status(http.StatusNotFound).HTML("<h1>404 — Página não encontrada</h1>")
})
```

---

## Recuperação de Panics (`latte.Recover`)

Adicione `latte.Recover()` no topo da pilha global para garantir que um `panic` em qualquer handler ou middleware não derrube o servidor inteiro:

```go
// Comportamento padrão: loga stack trace e retorna 500 JSON
app.Use(latte.Recover())

// Ou com callback customizado para enviar alertas (Sentry, Slack, etc.)
app.Use(latte.Recover(func(ctx *latte.Ctx, rec any) {
	log.Printf("[panic] %s %s: %v", ctx.Method(), ctx.Path(), rec)
	_ = ctx.Status(http.StatusInternalServerError).JSON(latte.Map{
		"error":      "falha inesperada no servidor",
		"request_id": ctx.GetString("request_id"),
	})
}))
```

---

## Tratando Erros Comuns nas Rotas

### 1. Limite de tamanho do corpo (`*http.MaxBytesError`)

Corpos acima de `Config.MaxBodyBytes` (padrão `10 MB`) fazem `ctx.BodyE()`, `ctx.BindJSON()` e `ctx.Bind()` retornarem `*http.MaxBytesError`:

```go
app.POST("/import", func(ctx *latte.Ctx) {
	var payload latte.Map
	if err := ctx.BindJSON(&payload); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			_ = ctx.Status(http.StatusRequestEntityTooLarge).Map(latte.Map{
				"error": "payload excede o limite máximo permitido",
			})
			return
		}

		var syntaxErr *json.SyntaxError
		if errors.As(err, &syntaxErr) {
			_ = ctx.Status(http.StatusBadRequest).Map(latte.Map{
				"error": "JSON malformado",
			})
			return
		}

		_ = ctx.Status(http.StatusBadRequest).Map(latte.Map{
			"error": err.Error(),
		})
		return
	}

	_ = ctx.JSON(http.StatusOK, latte.Map{"imported": true})
})
```

### 2. Helper reutilizável de resposta de erro

Para padronizar todas as respostas de erro da sua API (incluindo `request_id` do middleware `latte.RequestID()`), crie um helper simples no seu projeto:

```go
func apiError(ctx *latte.Ctx, status int, code, message string) {
	_ = ctx.Status(status).JSON(latte.Map{
		"error": latte.Map{
			"code":       code,
			"message":    message,
			"request_id": ctx.GetString("request_id"),
		},
	})
}

// Uso nos handlers:
app.GET("/users/:id", func(ctx *latte.Ctx) {
	id, err := ctx.ParamIntOk("id")
	if err != nil {
		apiError(ctx, 400, "INVALID_ID", "O ID do usuário deve ser um número inteiro.")
		return
	}
	_ = ctx.JSON(200, latte.Map{"id": id})
})
```
