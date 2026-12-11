## O Contexto `*latte.Ctx`

Todo handler e middleware recebe `*latte.Ctx`, que unifica acesso aos dados da requisição (`*http.Request`) e escrita na resposta (`http.ResponseWriter`).

> **Importante sobre Pooling:** Instâncias de `*latte.Ctx` são recicladas via `sync.Pool` assim que o handler termina. Nunca guarde `ctx` em variáveis globais nem o passe para goroutines em background — copie antes os valores (`string`, `struct`, etc.) de que precisar:
>
> ```go
> app.POST("/jobs", func(ctx *latte.Ctx) {
> 	userID := ctx.Query("user_id") // copia a string antes
> 	go processJob(userID)          // seguro!
> 	_ = ctx.SendStatus(202)
> })
> ```

---

## Parâmetros de Rota (`Param`)

Extraia segmentos dinâmicos (`:param` ou `*wildcard`) já convertidos para o tipo desejado, com suporte a valor padrão ou retorno explícito de erro:

```go
app.GET("/orders/:id", func(ctx *latte.Ctx) {
	// String com fallback opcional
	rawID := ctx.Param("id")
	region := ctx.Param("region", "br")

	// Conversão estrita (recomendado quando precisa retornar 400/404)
	id, err := ctx.ParamIntOk("id")
	if err != nil {
		_ = ctx.Status(400).Map(latte.Map{"error": "id inválido"})
		return
	}

	_ = ctx.JSON(200, latte.Map{
		"raw":    rawID,
		"id":     id,
		"region": region,
	})
})
```

### Todos os métodos de `Param`

| Método | Retorno | Uso típico |
| :--- | :--- | :--- |
| `ctx.Param(name, def...)` | `string` | Parâmetro de texto ou fallback. |
| `ctx.ParamOk(name)` | `(string, bool)` | Verifica se o parâmetro existe na rota. |
| `ctx.ParamInt(name, def...)` | `int` | Converte para `int` (usa default ou `0` se falhar). |
| `ctx.ParamIntOk(name)` | `(int, error)` | Converte para `int` e retorna o erro. |
| `ctx.ParamInt64(name, def...)` | `int64` | IDs grandes (64 bits). |
| `ctx.ParamFloat(name, def...)` | `float64` | Valores decimais. |
| `ctx.ParamFloatOk(name)` | `(float64, error)` | Float com erro explícito. |
| `ctx.ParamBool(name, def...)` | `bool` | Flags booleanas (`true`, `false`, `1`, `0`). |
| `ctx.Params()` | `map[string]string` | Mapa com todos os parâmetros casados. |

---

## Query Strings (`Query`)

Para URLs como `/search?q=latte&page=2&limit=20&in_stock=true`:

```go
app.GET("/search", func(ctx *latte.Ctx) {
	q := ctx.Query("q")
	page := ctx.QueryInt("page", 1)
	limit := ctx.QueryInt("limit", 20)
	maxPrice := ctx.QueryFloat("max_price", 0)
	inStock := ctx.QueryBool("in_stock", false)

	// Verifica se a chave estava presente mesmo vazia (?debug=)
	_, hasDebug := ctx.QueryOk("debug")

	_ = ctx.JSON(200, latte.Map{
		"q":         q,
		"page":      page,
		"limit":     limit,
		"max_price": maxPrice,
		"in_stock":  inStock,
		"has_debug": hasDebug,
		"all":       ctx.Queries(),
	})
})
```

---

## Formulários e Upload de Arquivos

O Latte processa formulários `application/x-www-form-urlencoded` e `multipart/form-data` respeitando `Config.MaxBodyBytes`.

### Campos de formulário

```go
app.POST("/signup", func(ctx *latte.Ctx) {
	name := ctx.Form("name")
	age := ctx.FormInt("age", 18)
	newsletter := ctx.FormBool("newsletter", false)

	_ = ctx.JSON(201, latte.Map{
		"name":       name,
		"age":        age,
		"newsletter": newsletter,
	})
})
```

### Upload de arquivo único (`FormFile` + `Move`)

`ctx.Move(dstDir, file, customName...)` cria o diretório de destino caso não exista e sanitiza automaticamente o nome com `filepath.Base`, impedindo path traversal:

```go
app.POST("/avatar", func(ctx *latte.Ctx) {
	file, err := ctx.FormFileE("avatar")
	if err != nil {
		_ = ctx.Status(400).Map(latte.Map{"error": "arquivo avatar é obrigatório"})
		return
	}

	// Metadados disponíveis em *latte.UploadedFile
	if file.Size > 2<<20 {
		_ = ctx.Status(400).Map(latte.Map{"error": "tamanho máximo é 2 MB"})
		return
	}

	savedPath, err := ctx.Move("uploads/avatars", file)
	if err != nil {
		_ = ctx.Status(500).Map(latte.Map{"error": err.Error()})
		return
	}

	_ = ctx.JSON(201, latte.Map{
		"filename": file.Filename,
		"ext":      file.Ext(),
		"mime":     file.MIME(),
		"size":     file.Size,
		"saved_to": savedPath,
	})
})
```

### Upload de múltiplos arquivos (`FormFiles`)

```go
app.POST("/gallery", func(ctx *latte.Ctx) {
	files, err := ctx.FormFiles("photos")
	if err != nil {
		_ = ctx.Status(400).Map(latte.Map{"error": "envie ao menos uma foto em photos"})
		return
	}

	saved := make([]string, 0, len(files))
	for _, f := range files {
		path, err := ctx.Move("uploads/gallery", f)
		if err != nil {
			_ = ctx.Status(500).Map(latte.Map{"error": err.Error()})
			return
		}
		saved = append(saved, path)
	}

	_ = ctx.JSON(201, latte.Map{"files": saved})
})
```

---

## Corpo Bruto, Headers e Cookies

```go
app.POST("/raw", func(ctx *latte.Ctx) {
	// BodyE retorna erro se exceder Config.MaxBodyBytes (*http.MaxBytesError)
	body, err := ctx.BodyE()
	if err != nil {
		_ = ctx.Status(413).Map(latte.Map{"error": err.Error()})
		return
	}

	// Leitura de metadados e headers
	clientIP := ctx.IP()
	userAgent := ctx.UserAgent()
	token := ctx.Header("Authorization")
	session := ctx.Cookie("session_id")
	isAjax := ctx.IsAJAX()

	// Escrita de header e cookie na resposta
	ctx.SetHeader("X-Served-By", "Latte")
	ctx.SetCookie(&http.Cookie{
		Name:     "session_id",
		Value:    "sess_abc123",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	_ = ctx.JSON(200, latte.Map{
		"bytes":   len(body),
		"ip":      clientIP,
		"ua":      userAgent,
		"token":   token != "",
		"session": session,
		"ajax":    isAjax,
	})
})
```

---

## Respostas Encadeáveis

Todos os métodos de resposta suportam encadeamento com `Status`, `SetHeader` e `ContentType`:

```go
// JSON (200 ou status explícito)
_ = ctx.JSON(latte.Map{"ok": true})
_ = ctx.JSON(201, latte.Map{"created": true})
_ = ctx.Status(404).Map(latte.Map{"message": "registro não encontrado"})

// Smart sender (string -> text/plain, []byte -> octet-stream, int -> text, struct/map -> JSON)
_ = ctx.Send("Olá!")
_ = ctx.Send(201, latte.Map{"id": 10})

// Texto e HTML
_ = ctx.Text("pong")
_ = ctx.String("Bem-vindo, %s!", name)
_ = ctx.HTML("<h1>Latte Framework</h1>")
_ = ctx.Render("index", latte.Map{"title": "Home"})

// Redirecionamento, arquivo, download e status vazio
_ = ctx.Redirect("/login", http.StatusFound)
_ = ctx.SendFile("storage/manual.pdf")
_ = ctx.Download("storage/manual.pdf", "manual-usuário.pdf")
_ = ctx.SendStatus(http.StatusNoContent)
```
