## Go Rate Limiter

Middleware de rate limiting em Go com Redis, seguindo boas práticas idiomáticas e uma arquitetura limpa baseada em camadas internas.

### Visão geral

- **Limitação por IP**: número máximo de requisições por segundo por IP.
- **Limitação por Token**: número máximo de requisições por segundo por token.
- **Precedência**: quando o header `API_KEY` está presente, o limite configurado para Token é aplicado e **se sobrepõe** ao limite por IP.
- **Persistência**: Redis (padrão Strategy via interface de storage).
- **Bloqueio**: quando o limite é excedido, o IP ou Token é bloqueado por um tempo configurável.

### Estrutura de pastas

- `cmd/server`: ponto de entrada da aplicação (`main.go`).
- `internal/config`: carregamento de configuração via variáveis de ambiente / `.env`.
- `internal/limiter`: lógica de negócio do rate limiter (serviço + Strategy).
- `internal/storage/redisstorage`: implementação da Strategy usando Redis.
- `internal/httpserver`: middleware HTTP que usa o serviço de limiter.

### Configuração

Todas as configurações são feitas via variáveis de ambiente (podem ser definidas em um arquivo `.env` na raiz):

- **HTTP_PORT**: porta HTTP da aplicação (padrão `8080`).
- **REDIS_ADDR**: endereço do Redis (padrão `redis:6379` no Docker Compose).
- **REDIS_PASSWORD**: senha do Redis (opcional).
- **REDIS_DB**: índice do banco Redis (padrão `0`).
- **RATE_LIMIT_IP**: limite de requisições por segundo por IP (padrão `10`).
- **RATE_LIMIT_TOKEN**: limite de requisições por segundo por Token (padrão `100`).
- **BLOCK_DURATION_SECONDS**: tempo de bloqueio em segundos (padrão `300`).

### Endpoints expostos

- `GET /health`: health check simples, sem rate limiting relevante.
- `GET /resource`: endpoint protegido pelo middleware de rate limiting.

Para testar o comportamento:

- Sem header `API_KEY`, o rate limit é feito por IP (`RATE_LIMIT_IP`).
- Com header `API_KEY: <TOKEN>`, o rate limit é feito por Token (`RATE_LIMIT_TOKEN`), independentemente do limite por IP.

### Como executar com Docker e Docker Compose

Pré-requisitos:

- Docker
- Docker Compose

Passos:

```bash
docker compose up --build
```

Isso irá subir:

- A aplicação Go na porta `8080`.
- O Redis na porta `6379`.

### Como testar manualmente

Em outro terminal, após o `docker compose up`:

```bash
# Health check
curl http://localhost:8080/health

# Requisição sem token (limite por IP)
curl http://localhost:8080/resource

# Requisição com token (limite por Token, com precedência)
curl -H "API_KEY: my-token" http://localhost:8080/resource
```

Envie várias requisições rapidamente para observar o status `429` e a mensagem:

`you have reached the maximum number of requests or actions allowed within a certain time frame`

### Testes automatizados

Os testes são **unitários**, rodam sem Redis e usam fakes/spies da Strategy (`Storage`) para exercitar a lógica de negócio e do middleware, incluindo a **precedência Token > IP**.

Arquivos de teste existentes no projeto:

- `internal/limiter/service_test.go`: precedência **Token > IP** na lógica do serviço.
- `internal/limiter/service_allow_test.go`: comportamento de permitir/bloquear e TTL de bloqueio.
- `internal/httpserver/middleware_test.go`: seleção de sujeito (Token/IP) e resposta `429` com corpo **exato**.

Para rodar os testes dentro de um container (sem precisar de Go instalado localmente):

```bash
docker build --target builder -t go-rate-limiter-test .
docker run --rm go-rate-limiter-test go test ./...
```

Observação: o build padrão da aplicação (imagem final) é “distroless”/runtime (sem o toolchain Go). Por isso os testes usam o estágio `builder`.

### Estratégia de persistência (Strategy)

A interface `Storage` em `internal/limiter` define o contrato que qualquer mecanismo de persistência precisa implementar:

- `Increment(ctx, key, window)`
- `IsBlocked(ctx, key)`
- `Block(ctx, key, ttl)`

`internal/storage/redisstorage` implementa essa interface usando Redis. Para trocar o backend, basta criar outra implementação dessa interface e injetá-la ao construir o `Service` em `cmd/server/main.go`.

