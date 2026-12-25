# alice

Site pessoal "Para Alice": uma página única com uma carta, o tempo de relacionamento e um player de música, servida por uma aplicação Go sem dependências externas.

## Rodando localmente

Requer Go na versão do `go.mod`.

```sh
go run ./cmd/alice
```

A aplicação sobe em `http://localhost:8080`. Defina `PORT` para usar outra porta.

Para desenvolvimento com recarga automática (requer [air](https://github.com/air-verse/air)):

```sh
make dev
```

## Testes e qualidade

```sh
make test   # go test ./...
make vet    # go vet ./...
make build  # gera bin/alice
```

O CI em `.github/workflows/ci.yml` roda build, vet e testes em cada push em `main` e pull request.

## Estrutura

```
├── cmd/alice/           # entrypoint, timeouts e shutdown gracioso
├── internal/
│   ├── content/         # conteúdo editável do site e relação (data + fuso)
│   ├── lovers/          # cálculo do tempo juntos (anos, meses, dias)
│   └── server/          # rotas, templates, headers e testes
├── web/
│   ├── embed.go         # embute templates e assets no binário
│   ├── templates/       # HTML
│   └── assets/          # CSS, fontes e imagens
├── .air.toml            # configuração do air
└── render.yaml          # deploy no Render
```

Para mudar textos, gostos, música ou a data de início, edite `internal/content/content.go`.

## Endpoints

- `GET /` — página principal
- `GET /health` — health check (`ok`)
- `GET /assets/` — arquivos estáticos embutidos
