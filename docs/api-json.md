## Construindo APIs REST em Go com Latte

O Latte foi desenhado para tornar a criação de APIs JSON rápida e direta. As respostas JSON são codificadas em buffers recicláveis (`sync.Pool`) com `SetEscapeHTML(false)`, evitando overhead desnecessário.

---

## Exemplo Completo: API CRUD de Tarefas

Abaixo está uma API REST completa e funcional com criação, listagem, atualização parcial e remoção de tarefas:

```go
package main

import (
	"log"
	"net/http"
	"sync"
	"time"

	latte "github.com/claudiovictors/latte-go"
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type TaskInput struct {
	Title string `json:"title" form:"title"`
	Done  bool   `json:"done" form:"done"`
}

func main() {
	app := latte.New()
	app.Use(
		latte.Recover(),
		latte.Logger(),
		latte.RequestID(),
		latte.CORS(),
	)

	var (
		mu     sync.RWMutex
		nextID = 1
		tasks  = make(map[int]Task)
	)

	api := app.Group("/api/v1")

	// Listar tarefas
	api.GET("/tasks", func(ctx *latte.Ctx) {
		mu.RLock()
		list := make([]Task, 0, len(tasks))
		for _, t := range tasks {
			list = append(list, t)
		}
		mu.RUnlock()

		_ = ctx.JSON(http.StatusOK, latte.Map{
			"total": len(list),
			"data":  list,
		})
	})

	// Buscar uma tarefa por ID
	api.GET("/tasks/:id", func(ctx *latte.Ctx) {
		id, err := ctx.ParamIntOk("id")
		if err != nil {
			_ = ctx.Status(400).Map(latte.Map{"error": "id inválido"})
			return
		}

		mu.RLock()
		task, ok := tasks[id]
		mu.RUnlock()
		if !ok {
			_ = ctx.Status(404).Map(latte.Map{"error": "tarefa não encontrada"})
			return
		}

		_ = ctx.JSON(200, task)
	})

	// Criar tarefa (aceita JSON ou formulário via ctx.Bind)
	api.POST("/tasks", func(ctx *latte.Ctx) {
		var input TaskInput
		if err := ctx.Bind(&input); err != nil {
			_ = ctx.Status(400).Map(latte.Map{"error": err.Error()})
			return
		}
		if input.Title == "" {
			_ = ctx.Status(422).Map(latte.Map{"error": "o campo title é obrigatório"})
			return
		}

		mu.Lock()
		task := Task{
			ID:        nextID,
			Title:     input.Title,
			Done:      input.Done,
			CreatedAt: time.Now().UTC(),
		}
		tasks[nextID] = task
		nextID++
		mu.Unlock()

		_ = ctx.JSON(http.StatusCreated, task)
	})

	// Atualizar tarefa
	api.PATCH("/tasks/:id", func(ctx *latte.Ctx) {
		id, err := ctx.ParamIntOk("id")
		if err != nil {
			_ = ctx.Status(400).Map(latte.Map{"error": "id inválido"})
			return
		}

		var input TaskInput
		if err := ctx.Bind(&input); err != nil {
			_ = ctx.Status(400).Map(latte.Map{"error": err.Error()})
			return
		}

		mu.Lock()
		task, ok := tasks[id]
		if !ok {
			mu.Unlock()
			_ = ctx.Status(404).Map(latte.Map{"error": "tarefa não encontrada"})
			return
		}
		if input.Title != "" {
			task.Title = input.Title
		}
		task.Done = input.Done
		tasks[id] = task
		mu.Unlock()

		_ = ctx.JSON(200, task)
	})

	// Remover tarefa
	api.DELETE("/tasks/:id", func(ctx *latte.Ctx) {
		id, err := ctx.ParamIntOk("id")
		if err != nil {
			_ = ctx.Status(400).Map(latte.Map{"error": "id inválido"})
			return
		}

		mu.Lock()
		_, ok := tasks[id]
		if ok {
			delete(tasks, id)
		}
		mu.Unlock()

		if !ok {
			_ = ctx.Status(404).Map(latte.Map{"error": "tarefa não encontrada"})
			return
		}

		_ = ctx.SendStatus(http.StatusNoContent)
	})

	log.Fatal(app.ListenWithGracefulShutdown(":8080"))
}
```

Testando com `curl`:

```bash
# Criar uma tarefa
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Estudar Latte","done":false}'

# Listar tarefas
curl http://localhost:8080/api/v1/tasks
```

---

## Formas de Enviar JSON (`JSON` e `Map`)

Todas as variações abaixo são válidas:

```go
// Status 200 padrão
_ = ctx.JSON(user)
_ = ctx.JSON(latte.Map{"status": "ok"})

// Status passado como primeiro argumento
_ = ctx.JSON(http.StatusCreated, user)

// Encadeamento com Status() + Map() ou JSON()
_ = ctx.Status(404).Map(latte.Map{"message": "não encontrado"})
_ = ctx.Status(422).JSON(latte.M{"errors": errorsList})
```

> `latte.Map` e `latte.M` são aliases para `map[string]any`.

---

## Binding de Payloads (`Bind`, `BindJSON`, `BindForm`)

O método `ctx.Bind(&dto)` inspeciona o cabeçalho `Content-Type` automaticamente:

- `application/json` -> executa `ctx.BindJSON(&dto)`
- `application/x-www-form-urlencoded` ou `multipart/form-data` -> executa `ctx.BindForm(&dto)`
- Sem `Content-Type` explícito -> tenta decodificar como JSON

```go
type LoginRequest struct {
	Email      string `json:"email" form:"email"`
	Password   string `json:"password" form:"password"`
	RememberMe bool   `json:"remember_me" form:"remember_me"`
}

app.POST("/api/login", func(ctx *latte.Ctx) {
	var req LoginRequest
	if err := ctx.Bind(&req); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			_ = ctx.Status(413).Map(latte.Map{"error": "corpo da requisição muito grande"})
			return
		}
		_ = ctx.Status(400).Map(latte.Map{"error": "payload inválido: " + err.Error()})
		return
	}

	_ = ctx.JSON(200, latte.Map{
		"email":    req.Email,
		"remember": req.RememberMe,
	})
})
```

`BindForm` usa a tag `form` (ou `json`, como fallback, ou o nome do campo em minúsculas) e converte automaticamente campos `string`, `int*`, `uint*`, `float*` e `bool`.

---

## Webhooks Seguros com `WebhookHMAC`

Para receber webhooks assinados por provedores externos (Stripe, GitHub, Mercado Pago), use `latte.WebhookHMAC(secret)`:

```go
secret := app.Env("WEBHOOK_SECRET", "meu-segredo-hmac")

app.With(latte.WebhookHMAC(secret)).WEBHOOK("/webhooks/payments", func(ctx *latte.Ctx) {
	// A assinatura HMAC-SHA256 em X-Hub-Signature-256 já foi verificada!
	// O corpo continua em cache para leitura com ctx.BindJSON ou ctx.Body()
	var event latte.Map
	if err := ctx.BindJSON(&event); err != nil {
		_ = ctx.Status(400).Map(latte.Map{"error": "json inválido"})
		return
	}

	_ = ctx.JSON(200, latte.Map{
		"accepted": true,
		"event":    event["type"],
	})
})
```

Se a assinatura estiver ausente, malformada ou incorreta, `WebhookHMAC` responde `401 Unauthorized` antes mesmo do handler rodar; se o payload ultrapassar `MaxBodyBytes`, responde `413 Payload Too Large`.
