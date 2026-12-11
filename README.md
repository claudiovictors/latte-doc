# Latte Docs

Documentação oficial do framework web **Latte** (`github.com/claudiovictors/latte-go`), construída com o próprio framework em Go.

## Executar localmente

```bash
go run .
```

Acesse `http://localhost:8080` (ou defina a variável de ambiente `PORT`).

## Deploy na Vercel

O projeto já inclui:

- [`api/index.go`](api/index.go) — entrypoint Go Serverless (`Handler`)
- [`vercel.json`](vercel.json) — roteamento de `/assets`, `robots.txt`, `sitemap.xml` e `includeFiles` para `docs/`, `views/` e `public/`

Basta enviar para o GitHub (`git push`) e importar o repositório na Vercel.
