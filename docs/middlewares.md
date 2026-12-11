## Como Funcionam os Middlewares

No Latte, um middleware tem exatamente a mesma assinatura de um handler comum: `func(ctx *latte.Ctx)`.

Eles formam uma cadeia sequencial ao redor do handler final:

1. Tudo o que vem **antes** de `ctx.Next()` executa antes da rota.
2. `ctx.Next()` executa os próximos middlewares e o handler final.
3. Tudo o que vem **depois** de `ctx.Next()` executa na volta (ideal para logs, métricas e headers pós-handler).

```go
func timingMiddleware(ctx *latte.Ctx) {
	start := time.Now()

	ctx.Next() // executa o restante da cadeia e a rota

	elapsed := time.Since(start)
	log.Printf("%s %s levou %v (status %d)", ctx.Method(), ctx.Path(), elapsed, ctx.StatusCode())
}
```

### Interrompendo a Cadeia (`Abort`)

Se você quiser bloquear a requisição (por exemplo, token ausente ou rate limit excedido), use `ctx.Abort()`, `ctx.AbortWithStatus(code)` ou `ctx.AbortWithJSON(code, data)`:

```go
func authMiddleware(ctx *latte.Ctx) {
	token := ctx.Header("Authorization")
	if token == "" {
		ctx.AbortWithJSON(401, latte.Map{
			"error": "cabeçalho Authorization obrigatório",
		})
		return
	}

	ctx.Set("user_id", "usr_42")
	ctx.Next()
}
```

> **Atenção:** Um middleware que apenas faz `return` sem chamar `ctx.Next()` **não** interrompe a execução; o próximo handler na fila ainda será chamado. Para parar a cadeia imediatamente, chame `ctx.Abort()` ou `ctx.AbortWith*`.

---

## Quatro Formas de Aplicar Middlewares

O Latte oferece quatro maneiras explícitas e legíveis de registrar middlewares, sem argumentos posicionais confusos:

```go
// 1. Global: executa em todas as requisições (incluindo rotas 404)
app.Use(latte.Recover(), latte.Logger(), latte.CORS())

// 2. Escopo pontual com .With(...)
app.With(authMiddleware, auditMiddleware).GET("/dashboard", dashboardHandler)

// 3. Fluente direto na rota (*Route)
app.GET("/settings", settingsHandler).Use(authMiddleware)

// 4. Por grupo de rotas
api := app.Group("/api/v1", authMiddleware)
api.GET("/me", profileHandler)
api.POST("/orders", createOrder).Use(idempotencyMiddleware)
```

---

## Middlewares Nativos

O Latte inclui um conjunto completo de middlewares prontos para produção com alocação mínima:

| Middleware | Assinatura | Descrição |
| :--- | :--- | :--- |
| `Logger` | `latte.Logger(cfg...)` | Log assíncrono em buffer (método, path, status, latência e IP) sem travar a requisição. |
| `Recover` | `latte.Recover(onPanic...)` | Captura panics, registra stack trace e responde `500` JSON limpo. |
| `CORS` | `latte.CORS(cfg...)` | Configura headers CORS e responde preflight `OPTIONS` com `204`. |
| `RequestID` | `latte.RequestID(header...)` | Lê ou gera um ID único no header (`X-Request-ID`) e salva em `request_id`. |
| `SecureHeaders` | `latte.SecureHeaders()` | Define `X-Content-Type-Options`, `X-Frame-Options`, `X-XSS-Protection` e `Referrer-Policy`. |
| `BasicAuth` | `latte.BasicAuth(fn, realm...)` | Autenticação HTTP Basic (salva o usuário em `ctx.GetString("username")`). |
| `WebhookHMAC` | `latte.WebhookHMAC(secret, header...)` | Valida assinaturas HMAC-SHA256 (`sha256=<hex>`) mantendo o body em cache. |
| `RateLimit` | `latte.RateLimit(max, window)` | Limitador por IP em janela fixa retornando `429` + header `Retry-After`. |

---

## Exemplos Práticos dos Middlewares Nativos

### 1. Logger com arquivo customizado e filtro `Skip`

```go
logFile, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
if err != nil {
	log.Fatal(err)
}

app.Use(latte.Logger(latte.LoggerConfig{
	Output: logFile, // padrão é os.Stdout
	Skip: func(ctx *latte.Ctx) bool {
		// Não poluir o log com health checks
		return ctx.Path() == "/health"
	},
}))
```

### 2. CORS para frontend separado

```go
app.Use(latte.CORS(latte.CORSConfig{
	AllowOrigins:     "https://app.exemplo.com, http://localhost:3000",
	AllowMethods:     "GET, POST, PUT, PATCH, DELETE, OPTIONS",
	AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
	ExposeHeaders:    "X-Request-ID",
	AllowCredentials: true,
	MaxAge:           86400, // cache de preflight por 24h
}))
```

### 3. BasicAuth com comparação em tempo constante

Use `latte.ConstantTimeEquals` para evitar timing attacks na verificação de usuário e senha:

```go
adminAuth := latte.BasicAuth(func(user, pass string) bool {
	okUser := latte.ConstantTimeEquals(user, "admin")
	okPass := latte.ConstantTimeEquals(pass, app.Env("ADMIN_PASS", "segredo"))
	return okUser && okPass
}, "Área Administrativa")

admin := app.Group("/admin", adminAuth)
admin.GET("/stats", func(ctx *latte.Ctx) {
	_ = ctx.JSON(200, latte.Map{
		"operator": ctx.GetString("username"),
	})
})
```

### 4. RateLimit e Proxy Reverso

```go
// Permite até 60 requisições por minuto por IP
api := app.Group("/api", latte.RateLimit(60, time.Minute))
```

> **Dica de segurança:** Se sua aplicação roda atrás de Nginx, Caddy ou Load Balancer, habilite `TrustProxyHeaders: true` em `latte.Config` para que `RateLimit` e `ctx.IP()` usem o IP real do cliente (`X-Forwarded-For` / `X-Real-IP`) em vez do IP do proxy. Nunca habilite isso se o app estiver exposto diretamente à internet.

### 5. RequestID e SecureHeaders

```go
app.Use(latte.RequestID(), latte.SecureHeaders())

app.GET("/whoami", func(ctx *latte.Ctx) {
	_ = ctx.JSON(200, latte.Map{
		"request_id": ctx.GetString("request_id"),
	})
})
```

---

## Compartilhando Dados com `Set` e `Get`

Middlewares podem anexar dados ao contexto da requisição atual para que handlers seguintes os consumam:

```go
func tenantMiddleware(ctx *latte.Ctx) {
	tenant := ctx.Header("X-Tenant-ID")
	if tenant == "" {
		tenant = "default"
	}
	ctx.Set("tenant_id", tenant)
	ctx.Set("is_enterprise", tenant == "acme")
	ctx.Next()
}

app.With(tenantMiddleware).GET("/billing", func(ctx *latte.Ctx) {
	tenant := ctx.GetString("tenant_id")
	enterprise, _ := ctx.Get("is_enterprise").(bool)

	_ = ctx.JSON(200, latte.Map{
		"tenant":     tenant,
		"enterprise": enterprise,
	})
})
```
