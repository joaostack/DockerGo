# DockerGo

Uma API pequena para consultar e gerenciar imagens Docker. Ela também permite conferir se o serviço está respondendo.

## O que você precisa

- Go instalado
- Docker instalado e em execução

## Como iniciar

Na pasta do projeto, rode:

```bash
go run .
```

A API ficará disponível em `http://localhost:8080`. As rotas começam com `/api/docker`.

> A aplicação usa a configuração do Docker disponível no ambiente. Se o Docker não estiver acessível, as operações relacionadas a containers e imagens podem retornar erro.

## Endpoints

### Verificar se a API está ativa

`GET /api/docker/health`

```bash
curl http://localhost:8080/api/docker/health
```

Resposta:

```json
{"message":"Health check passed"}
```

### Listar containers

`GET /api/docker/containers`

```bash
curl http://localhost:8080/api/docker/containers
```

Quando houver containers, a resposta traz seus nomes:

```json
{"containers":["/meu-container"]}
```

Se não houver nenhum, a API responde `{"message":"No containers found"}`.

### Listar imagens

`GET /api/docker/images`

```bash
curl http://localhost:8080/api/docker/images
```

Exemplo de resposta:

```json
{"images":["nginx:latest","alpine:3.20"]}
```

Se não houver imagens, a API responde `{"message":"No images found"}`.

### Baixar uma imagem

`POST /api/docker/images/pull?image=<nome-da-imagem>`

Por exemplo:

```bash
curl -X POST "http://localhost:8080/api/docker/images/pull?image=nginx:latest"
```

Resposta em caso de sucesso:

```json
{"message":"Image pulled successfully"}
```

### Remover uma imagem

`DELETE /api/docker/images?image=<nome-da-imagem>`

Por exemplo:

```bash
curl -X DELETE "http://localhost:8080/api/docker/images?image=nginx:latest"
```

A resposta informa que a imagem foi removida e inclui o resultado devolvido pelo Docker:

```json
{"message":"Image removed successfully","result":{}}
```

## Erros

As respostas de erro usam o campo `error`. As operações de baixar e remover imagem retornam `400` se o parâmetro `image` estiver vazio. Erros ao conversar com o Docker retornam `500`.

```json
{"error":"Image name is required"}
```

## Observações

- As respostas usam JSON.
- A API lista containers em execução, conforme a consulta padrão do Docker.
- O log de cada requisição (método, caminho, status e duração) aparece no terminal onde o serviço está rodando.
