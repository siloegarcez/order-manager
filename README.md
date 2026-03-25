# Order Manager

Serviço backend para gerenciamento de pedidos de e-commerce, desenvolvido como parte de processo seletivo da rankMyAPP.

O projeto implementa uma API em Golang com foco em qualidade, escalabilidade e organização arquitetural (Hexagonal/Clean Architecture), com persistência em MongoDB e comunicação assíncrona via RabbitMQ.


## Stack utilizada

- **Linguagem:** Go
- **HTTP:** Gin (com Huma para contrato da API)
- **Banco de dados:** MongoDB
- **Mensageria:** RabbitMQ
- **Arquitetura:** Hexagonal / Ports & Adapters
- **Testes:** `go test` + cobertura
- **Qualidade:** `golangci-lint`
- **Containerização:** Docker + Docker Compose

## Decisões técnicas

-  **[Huma](https://huma.rocks/)**: Escolhi utilizar Huma para definir a API de forma declarativa, garantindo documentação automática e validação de entrada consistente. Além disso, Huma facilita a manutenção da documentação e a evolução da API sem quebrar contratos. Gin atua como servidor HTTP leve e eficiente, enquanto Huma gerencia a definição da API e a documentação. Caso exista no futuro algum caso de uso que não se encaixe bem com Huma, é possível criar handlers customizados no Gin sem perder a estrutura geral da aplicação.

- **[Testify](https://github.com/stretchr/testify)** Uma ótima biblioteca para facilitar a escrita de testes unitários e de integração, com recursos como asserções e mocks.

- **[Decimal](https://github.com/shopspring/decimal)**: Para lidar com valores monetários de forma precisa, evitando problemas de arredondamento comuns com tipos de ponto flutuante.

- **[Zerolog](https://github.com/rs/zerolog)**: Uma biblioteca de logging leve e eficiente com zero alocação, que suporta logs estruturados e é fácil de configurar para diferentes níveis de log além de existir suporte para integração com os principais sistemas de logs (Axiom, Datadog, etc).

## Arquitetura e organização

A estrutura foi organizada em camadas para manter baixo acoplamento e facilitar testes:

- `internal/domain`: regras de negócio e entidades
- `internal/application`: serviços de aplicação/orquestração de casos de uso
- `internal/ports`: contratos (interfaces de entrada e saída)
- `internal/adapters/http`: entrada HTTP (handlers, rotas, middlewares)
- `internal/adapters/mongodb`: persistência no MongoDB
- `internal/adapters/rabbitmq`: publicação de eventos no RabbitMQ
- `cmd/api`: ponto de entrada da aplicação

Esse desenho permite testar as regras de negócio sem depender de infraestrutura externa e facilita evolução do sistema (troca de adapter sem reescrever domínio).

## Endpoints

### `POST /orders`
Cria um novo pedido.
Ao criar um pedido, o serviço publica um evento `order.created` no RabbitMQ para integração assíncrona com outros sistemas (ex: notificações, análise de dados).

### `GET /orders/{id}`
Consulta um pedido por ID.

### `PATCH /orders/{id}/status`
Atualiza o status do pedido.
Verifica a validade da transição de status, bloqueando mudanças inválidas.
Ao atualizar o status, o serviço publica um evento `order.status_updated` no RabbitMQ para integração assíncrona.

### `GET /health`
Healthcheck da aplicação.
Verifica a conectividade com MongoDB e RabbitMQ, retornando status `200 OK` se ambos estiverem acessíveis.

### `GET /docs`
Documentação interativa da API gerada pelo Huma.

## Fluxo de status do pedido

Fluxo válido implementado:

`created -> processing -> sent -> delivered`

Transições inválidas são bloqueadas pela camada de domínio.

## Eventos assíncronos (RabbitMQ)

O serviço publica eventos para integração assíncrona:

- `order.created`
- `order.status_updated`

Os eventos são enviados pelo adapter RabbitMQ após operações de negócio.

## Como executar

### Pré-requisitos

- Docker
- Docker Compose

### Subir todo o ambiente

```bash
docker-compose up --build
```

Ou via Make:

```bash
make compose-up
```

Serviços esperados:

- API: `http://localhost:8080`
- MongoDB: `localhost:27017`
- RabbitMQ AMQP: `localhost:5672`
- RabbitMQ Management: `http://localhost:15672`

## Execução local (sem Docker da API)

Com infraestrutura já disponível (Mongo + RabbitMQ), você pode rodar a API localmente:

```bash
make run
```

Para build do binário:

```bash
make build
```

## Testes e qualidade

### Rodar testes com cobertura

```bash
make test
```

### Rodar lint

```bash
make lint
```

### Formatação

```bash
make fmt
```

## Cobertura de testes

Cobertura atual do projeto:

- **Total:** `62.7%`
