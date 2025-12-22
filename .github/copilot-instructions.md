# Instruções do GitHub Copilot - Boilerplate Go Arquitetura Hexagonal

## Visão Geral do Projeto

Este é um boilerplate Go que implementa a **Arquitetura Hexagonal (Ports and Adapters)**. O projeto usa injeção de dependências com Uber Dig, PostgreSQL com Bun ORM, logging estruturado com Zap, e configuração via Viper.

## Arquitetura e Estrutura

### Princípios da Arquitetura Hexagonal

- **Core (Domain)**: Contém a lógica de negócio pura, sem dependências externas
- **Ports**: Interfaces que definem contratos entre o core e o mundo externo
- **Adapters**: Implementações concretas que conectam o core aos sistemas externos
- **Inbound Adapters**: Recebem requisições (ex: handlers HTTP)
- **Outbound Adapters**: Fazem chamadas externas (ex: repositories)

### Estrutura de Diretórios

```
cmd/                    # Ponto de entrada da aplicação
internal/
  ├── core/            # Camada de domínio (lógica de negócio)
  │   ├── model/       # Entidades de domínio
  │   ├── port/        # Interfaces (contratos)
  │   │   ├── repository/
  │   │   └── queue/
  │   └── service/     # Serviços de domínio
  ├── adapter/         # Implementações dos ports
  │   ├── handler/     # HTTP handlers (inbound)
  │   ├── repository/  # Database repositories (outbound)
  │   └── router/      # Roteamento HTTP
  └── bound/          # DTOs para comunicação externa
pkg/                  # Pacotes reutilizáveis
  ├── bun/           # Configuração do Bun ORM
  ├── database/      # Configuração do banco de dados
  ├── log/           # Configuração do logger Zap
  └── viper/         # Configuração do Viper
```

## Padrões de Código

### 1. Criação de Novas Entidades

#### Model (Domain Entity)
```go
// internal/core/model/<entity>.go
package model

type Entity struct {
    Field1 string
    Field2 int
}
```

#### Port (Interface)
```go
// internal/core/port/repository/<entity>.go
package repository

import (
    "boilerplate-go-architecture-hexagonal/internal/core/model"
    "context"
)

type EntityRepository interface {
    Create(ctx context.Context, entity model.Entity) error
    GetByID(ctx context.Context, id string) (*model.Entity, error)
    Update(ctx context.Context, entity model.Entity) error
    Delete(ctx context.Context, id string) error
}
```

#### Service (Business Logic)
```go
// internal/core/service/<entity>.go
package service

import (
    "boilerplate-go-architecture-hexagonal/internal/core/model"
    portRepository "boilerplate-go-architecture-hexagonal/internal/core/port/repository"
    "context"
)

type EntityService struct {
    entityR portRepository.EntityRepository
}

func NewEntityService(entityR portRepository.EntityRepository) *EntityService {
    return &EntityService{
        entityR: entityR,
    }
}

func (s *EntityService) Create(ctx context.Context, entity model.Entity) error {
    // Lógica de negócio aqui
    err := s.entityR.Create(ctx, entity)
    if err != nil {
        return err
    }
    return nil
}
```

#### Repository Adapter
```go
// internal/adapter/repository/<entity>.go
package repository

import (
    "boilerplate-go-architecture-hexagonal/internal/core/model"
    portRepository "boilerplate-go-architecture-hexagonal/internal/core/port/repository"
    "context"
    "errors"
    "github.com/uptrace/bun"
)

// Modelo de banco (com tags bun)
type Entity struct {
    bun.BaseModel `bun:"table:entity"`
    
    Field1 string `bun:"field1"`
    Field2 int    `bun:"field2"`
}

func toEntityDB(e model.Entity) *Entity {
    return &Entity{
        Field1: e.Field1,
        Field2: e.Field2,
    }
}

type EntityRepositoryAdapter struct {
    db bun.IDB
}

func NewEntityRepositoryAdapter(db bun.IDB) portRepository.EntityRepository {
    return &EntityRepositoryAdapter{
        db: db,
    }
}

func (r *EntityRepositoryAdapter) Create(ctx context.Context, entity model.Entity) error {
    _, err := r.db.NewInsert().Model(toEntityDB(entity)).Exec(ctx)
    if err != nil {
        return errors.Join(errors.New("error in create entity"), err)
    }
    return nil
}
```

#### DTO (Boundary)
```go
// internal/bound/<entity>.go
package bound

import "boilerplate-go-architecture-hexagonal/internal/core/model"

type EntityDTO struct {
    Field1 string `json:"field1"`
    Field2 int    `json:"field2"`
}

func EntityDTOtoModel(dto EntityDTO) model.Entity {
    return model.Entity{
        Field1: dto.Field1,
        Field2: dto.Field2,
    }
}
```

#### Handler (HTTP)
```go
// internal/adapter/handler/<entity>.go
package handler

import (
    "boilerplate-go-architecture-hexagonal/internal/bound"
    "boilerplate-go-architecture-hexagonal/internal/core/model"
    "boilerplate-go-architecture-hexagonal/internal/core/service"
    "encoding/json"
    "net/http"
)

type EntityHandler struct {
    entityS *service.EntityService
}

func NewEntityHandler(entityS *service.EntityService) *EntityHandler {
    return &EntityHandler{
        entityS: entityS,
    }
}

func (h *EntityHandler) CreateEntity(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    var dto bound.EntityDTO
    err := json.NewDecoder(r.Body).Decode(&dto)
    if err != nil {
        http.Error(w, "Requisição inválida", http.StatusBadRequest)
        return
    }

    err = h.entityS.Create(ctx, model.Entity(dto))
    if err != nil {
        http.Error(w, "Falha ao criar entidade", http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusCreated)
}
```

### 2. Registro de Dependências (Dependency Injection)

No arquivo `cmd/main.go`, adicione as novas dependências seguindo a ordem:

```go
// Adapters (implementações de ports)
c.Provide(repository.NewEntityRepositoryAdapter)

// Services
c.Provide(service.NewEntityService)

// Handlers
c.Provide(handler.NewEntityHandler)
```

### 3. Registro de Rotas

No arquivo `internal/adapter/router/router.go`:

```go
func NewRouter(
    userHandler *handler.UserHandler,
    entityHandler *handler.EntityHandler, // Nova dependência
) http.Handler {
    router := http.NewServeMux()

    router.HandleFunc("POST /user", userHandler.CreateUser)
    router.HandleFunc("POST /entity", entityHandler.CreateEntity)

    return router
}
```

## Convenções de Código

### Naming Conventions

- **Packages**: usar lowercase, nomes curtos e descritivos
- **Interfaces**: sufixo do tipo (ex: `UserRepository`, `UserService`)
- **Structs**: PascalCase para públicos, camelCase para privados
- **Métodos**: PascalCase para públicos, camelCase para privados
- **Constantes**: UPPER_SNAKE_CASE

### Error Handling

- Sempre usar `errors.Join()` para adicionar contexto aos erros
- Exemplo: `return errors.Join(errors.New("error in create user"), err)`
- Não usar panic exceto na inicialização da aplicação

### Context

- Sempre passar `context.Context` como primeiro parâmetro
- Usar `r.Context()` em handlers HTTP
- Propagar o context através de todas as camadas

### Logging

- Usar a variável global `pkgLog.L` (zap logger)
- Níveis: `Info`, `Error`, `Debug`, `Warn`
- Exemplo: `pkgLog.L.Info("mensagem")`
- Para erros: `pkgLog.L.Error("mensagem", zapcore.Field{Key: "err", Interface: err})`

### Database

- Usar tags `bun` nos structs de repository
- Sempre incluir `bun.BaseModel` nos modelos de banco
- Nome da tabela: `bun:"table:nome_tabela"`
- Campos: `bun:"nome_campo"`

### HTTP

- Usar novos route patterns do Go 1.22+: `"POST /path"`, `"GET /path/{id}"`
- Status codes apropriados:
  - 200 OK: sucesso com resposta
  - 201 Created: criação bem-sucedida
  - 400 Bad Request: erro de validação
  - 500 Internal Server Error: erro do servidor

## Stack Tecnológica

- **Go**: 1.25.5
- **Framework HTTP**: net/http (stdlib)
- **ORM**: Bun (github.com/uptrace/bun)
- **Database Driver**: lib/pq (PostgreSQL)
- **Config**: Viper (spf13/viper) - Lê variáveis de ambiente
- **Logging**: Zap (go.uber.org/zap)
- **DI Container**: Dig (go.uber.org/dig)
- **Observability**: OpenTelemetry (pronto para uso)

## Variáveis de Ambiente

Configurar via `.env` ou variáveis de ambiente:

```bash
# Server
PORT=:8080
ENVIRONMENT=dev  # dev ou prd

# Database
DATABASE_USERNAME=postgres
DATABASE_PASSWORD=password
DATABASE_NAME=dbname
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_MAX_IDLE_CONNS=10
DATABASE_MAX_OPEN_CONNS=100
DATABASE_CONN_MAX_IDLE_TIME=5m
DATABASE_CONN_MAX_LIFE_TIME=1h
```

## Fluxo de Dados

```
HTTP Request → Handler → Service → Repository → Database
                  ↓         ↓          ↓
                DTO → Domain Model → DB Model
```

1. **Handler** recebe requisição HTTP e converte DTO para Model
2. **Service** executa lógica de negócio com Models
3. **Repository** converte Model para DB Model e persiste
4. Resposta segue o caminho inverso

## Boas Práticas

1. **Separation of Concerns**: Cada camada tem responsabilidade única
2. **Dependency Rule**: Dependências apontam sempre para dentro (core não depende de adapters)
3. **Interface Segregation**: Interfaces pequenas e focadas
4. **Testabilidade**: Services e handlers devem ser facilmente testáveis
5. **Imutabilidade**: Preferir structs imutáveis quando possível
6. **Graceful Shutdown**: O projeto já implementa shutdown gracioso para server e database

## Quando Gerar Código

### Criar nova entidade completa:
1. Model em `internal/core/model/`
2. Port em `internal/core/port/repository/`
3. Service em `internal/core/service/`
4. Repository Adapter em `internal/adapter/repository/`
5. DTO em `internal/bound/`
6. Handler em `internal/adapter/handler/`
7. Registrar no DI container em `cmd/main.go`
8. Adicionar rota em `internal/adapter/router/router.go`

### Adicionar novo método a entidade existente:
1. Adicionar método na interface Port
2. Implementar no Service
3. Implementar no Repository Adapter
4. Criar handler se necessário
5. Adicionar rota se necessário

## Observações Importantes

- O projeto está preparado para OpenTelemetry mas ainda não totalmente implementado
- Existe uma pasta `internal/core/port/queue/` preparada para futuros adapters de fila
- O logger é configurado como Development ou Production baseado na env `ENVIRONMENT`
- O servidor usa graceful shutdown com timeout de 20 segundos
- Todas as queries de banco devem usar context para timeout e cancelamento
