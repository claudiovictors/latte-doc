## Servindo Arquivos Estáticos

O Latte serve arquivos estáticos (CSS, JavaScript, imagens, fontes ou SPAs) com proteção nativa contra path traversal e sem exposição automática de listagem de diretórios.

### Configuração rápida via `latte.Config`

```go
app := latte.New(latte.Config{
	Static:       "public/",
	StaticPrefix: "/assets", // opcional; padrão é "/"
})
```

Com `StaticPrefix: "/assets"`, uma requisição para `GET /assets/css/style.css` serve o arquivo `public/css/style.css`.

### Montando múltiplos diretórios (`app.Static`)

Você pode montar quantos diretórios precisar diretamente no `*latte.App`:

```go
app := latte.New()

app.Static("/assets", "./assets")
app.Static("/uploads", "./storage/uploads")
app.Static("/", "./dist") // ex: build de um frontend SPA
```

---

## Regras de Precedência e Segurança

O servidor de arquivos estáticos do Latte segue quatro garantias importantes:

1. **Rotas dinâmicas têm prioridade**: o Latte só procura arquivos estáticos quando nenhuma rota registrada casa com o caminho.
2. **Apenas `GET` e `HEAD`**: outros verbos HTTP (`POST`, `DELETE`, etc.) ignoram montagens estáticas e seguem para o handler `404`.
3. **Sem listagem de diretórios**: acessar uma pasta sem `index.html` retorna `404` em vez de listar os arquivos do disco.
4. **Bloqueio de Path Traversal**: qualquer caminho contendo `..` é rejeitado antes de acessar o sistema de arquivos.

---

## Envio Direto e Downloads (`SendFile` e `Download`)

Para entregar arquivos protegidos por autenticação (ex: apenas após validar permissões do usuário), use `ctx.SendFile` ou `ctx.Download`:

```go
app.With(authMiddleware).GET("/invoices/:id/pdf", func(ctx *latte.Ctx) {
	id, err := ctx.ParamIntOk("id")
	if err != nil {
		_ = ctx.Status(400).Map(latte.Map{"error": "id inválido"})
		return
	}

	// Construa o caminho de forma controlada (nunca passe input cru do usuário)
	filePath := fmt.Sprintf("storage/invoices/fatura-%d.pdf", id)

	// Abre inline no navegador com suporte a Range e If-Modified-Since
	_ = ctx.SendFile(filePath)
})

app.With(authMiddleware).GET("/invoices/:id/download", func(ctx *latte.Ctx) {
	id := ctx.ParamInt("id")
	filePath := fmt.Sprintf("storage/invoices/fatura-%d.pdf", id)

	// Envia Content-Disposition: attachment com suporte a UTF-8 (RFC 2231)
	_ = ctx.Download(filePath, fmt.Sprintf("relatório-fatura-%d.pdf", id))
})
```

> **Segurança:** Sempre valide ou derive o caminho no servidor a partir de IDs verificados. Nunca faça `ctx.SendFile(ctx.Query("file"))` sem validar contra uma allowlist ou diretório seguro.

---

## Templates HTML (`View`)

O Latte compila templates `html/template` uma única vez no startup e os executa em buffers recicláveis (`sync.Pool`). Como a renderização acontece primeiro no buffer, um erro de sintaxe ou variável ausente nunca envia HTML quebrado pela metade ao cliente.

### Configuração e Reload em Desenvolvimento

```go
app := latte.New(latte.Config{
	View:            "views/**/*.html", // suporta subdiretórios recursivos
	ReloadTemplates: true,              // verifica mtime no máximo 2x/segundo (use false em produção)
	ViewFuncs: template.FuncMap{
		"currency": func(cents int) string {
			return fmt.Sprintf("R$ %.2f", float64(cents)/100)
		},
	},
})

app.GET("/", func(ctx *latte.Ctx) {
	_ = ctx.Render("index", latte.Map{
		"title": "Painel Latte",
		"price": 4990,
	})
})
```

Você pode chamar `ctx.Render("index", data)` ou `ctx.Render("admin/users.html", data)` — a extensão `.html` é opcional.

### Funções embutidas nos templates

Todos os templates já recebem estes helpers prontos:

| Função | Exemplo no Template | Resultado |
| :--- | :--- | :--- |
| `upper` | `{{upper .Title}}` | Converte para maiúsculas |
| `lower` | `{{lower .Title}}` | Converte para minúsculas |
| `trim` | `{{trim .Name}}` | Remove espaços das pontas |
| `safeHTML` | `{{safeHTML .Content}}` | Renderiza HTML confiável sem escapar |
| `json` | `const d = {{json .Data}}` | Serializa valor como literal JS |
| `now` | `{{now}}` | `time.Now()` atual |
| `year` | `{{year}}` | Ano corrente (ex: `2026`) |
| `formatDate` | `{{formatDate .CreatedAt "02/01/2006"}}` | Formata `time.Time` |

Exemplo de arquivo `views/index.html`:

```html
<!DOCTYPE html>
<html lang="pt-BR">
<head>
  <meta charset="UTF-8">
  <title>{{.title}}</title>
</head>
<body>
  <h1>{{upper .title}}</h1>
  <p>Valor: {{currency .price}}</p>
  <footer>© {{year}}</footer>
</body>
</html>
```
