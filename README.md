# Boilerplate Go - Arquitetura Hexagonal

Um boilerplate moderno em Go que implementa a **Arquitetura Hexagonal (Ports and Adapters)**, com injeção de dependências, ORM, logging estruturado e configuração via variáveis de ambiente.

## 📋 Índice

- [Sobre o Projeto](#-sobre-o-projeto)
- [Arquitetura](#-arquitetura)
- [Tecnologias](#-tecnologias)
- [Estrutura do Projeto](#-estrutura-do-projeto)
- [Pré-requisitos](#-pré-requisitos)
- [Instalação](#-instalação)
- [Como Executar](#-como-executar)
- [Adicionando Novas Entidades](#-adicionando-novas-entidades)

## 🎯 Sobre o Projeto

Este boilerplate foi desenvolvido para servir como ponto de partida para aplicações Go que seguem os princípios da **Arquitetura Hexagonal**, também conhecida como **Ports and Adapters**. Ele promove:

- ✅ Separação clara de responsabilidades
- ✅ Independência de frameworks e ferramentas externas
- ✅ Facilidade para testes unitários
- ✅ Baixo acoplamento e alta coesão
- ✅ Flexibilidade para mudanças de implementação

## 🏗️ Arquitetura

A Arquitetura Hexagonal organiza o código em camadas concêntricas:

```
┌─────────────────────────────────────┐
│         ADAPTERS (INBOUND)          │
│      Handlers HTTP, CLI, gRPC       │
├─────────────────────────────────────┤
│             PORTS                   │
│    Interfaces que definem           │
│    contratos de comunicação         │
├─────────────────────────────────────┤
│         CORE (DOMAIN)               │
│   Lógica de Negócio + Entidades     │
│     (sem dependências externas)     │
├─────────────────────────────────────┤
│             PORTS                   │
│    Interfaces que definem           │
│    contratos de comunicação         │
├─────────────────────────────────────┤
│        ADAPTERS (OUTBOUND)          │
│   Repositories, APIs, Filas         │
└─────────────────────────────────────┘
```

### Camadas

- **Core/Domain**: Contém a lógica de negócio pura (models e services)
- **Ports**: Interfaces que definem os contratos (repositories, queues)
- **Adapters**: Implementações concretas dos ports (handlers, repositories)
- **Bound**: DTOs para comunicação com o mundo externo

## 🚀 Tecnologias

- **[Go](https://golang.org/)** 1.25.5
- **[Bun](https://bun.uptrace.dev/)** - ORM moderno para PostgreSQL
- **[Viper](https://github.com/spf13/viper)** - Gerenciamento de configuração
- **[Zap](https://github.com/uber-go/zap)** - Logger estruturado de alta performance
- **[Dig](https://github.com/uber-go/dig)** - Container de injeção de dependências
- **[PostgreSQL](https://www.postgresql.org/)** - Banco de dados relacional
- **[OpenTelemetry](https://opentelemetry.io/)** - Observabilidade (preparado para uso)

## 📁 Estrutura do Projeto

```
boilerplate-go-architecture-hexagonal/
├── cmd/
│   └── main.go                    # Ponto de entrada da aplicação
├── internal/
│   ├── core/                      # Camada de domínio
│   │   ├── model/                 # Entidades de domínio
│   │   │   └── user.go
│   │   ├── port/                  # Interfaces (contratos)
│   │   │   ├── repository/
│   │   │   │   └── user.go        # Interface do repositório
│   │   │   └── queue/             # Preparado para filas
│   │   └── service/               # Lógica de negócio
│   │       └── user.go
│   ├── adapter/                   # Implementações dos ports
│   │   ├── handler/               # HTTP handlers (inbound)
│   │   │   └── user.go
│   │   ├── repository/            # Database repositories (outbound)
│   │   │   └── user.go
│   │   └── router/                # Configuração de rotas
│   │       └── router.go
│   └── bound/                     # DTOs
│       └── user.go
├── pkg/                           # Pacotes reutilizáveis
│   ├── bun/                       # Configuração do Bun ORM
│   │   └── bun.go
│   ├── database/                  # Configuração do database
│   │   └── database.go
│   ├── log/                       # Configuração do Zap logger
│   │   └── zap.go
│   └── viper/                     # Configuração do Viper
│       └── viper.go
├── go.mod
├── go.sum
└── README.md
```

### Descrição das Camadas

#### Core (Domain)
- **model/**: Entidades de domínio sem dependências externas
- **port/**: Interfaces que definem contratos
- **service/**: Lógica de negócio pura

#### Adapter
- **handler/**: Recebe requisições HTTP e converte para o domínio
- **repository/**: Implementa acesso ao banco de dados
- **router/**: Define as rotas HTTP

#### Bound
- **DTOs**: Objetos de transferência de dados para comunicação externa

#### Pkg
- Pacotes auxiliares reutilizáveis (database, logger, config)

## 📋 Pré-requisitos

- **Go** 1.25.5 ou superior
- **Docker** (opcional, para rodar o PostgreSQL)
- **PostgreSQL** 12+ (se não usar Docker)

## 💾 Banco de Dados

### Usando Docker

Para facilitar o desenvolvimento, você pode rodar o PostgreSQL em um container Docker:

```bash
docker run --name pg-instance \
  -e POSTGRES_USER=user \
  -e POSTGRES_PASSWORD=pass123 \
  -e POSTGRES_DB=meu-postgres \
  -v pg_data:/var/lib/postgresql \
  -p 5432:5432 \
  -d postgres
```

### Criando a Tabela de Exemplo

Conecte ao banco e execute:

```sql
CREATE TABLE "user" (
    name VARCHAR(255),
    cpf VARCHAR(11)
);
```

## 📦 Instalação

1. **Clone o repositório**

```bash
git clone https://github.com/iybe/boilerplate-go-architecture-hexagonal.git
cd boilerplate-go-architecture-hexagonal
```

2. **Instale as dependências**

```bash
go mod download
```

## ⚙️ Configuração

O projeto utiliza **variáveis de ambiente** para configuração. Configure-as diretamente no seu ambiente ou crie um arquivo `.env`.

### Variáveis de Ambiente

#### Servidor
| Variável | Descrição | Valor Padrão | Exemplo |
|----------|-----------|--------------|---------|
| `PORT` | Porta do servidor HTTP | `:8080` | `:8080` |
| `ENVIRONMENT` | Ambiente de execução (dev/prd) | `dev` | `dev` |

#### Banco de Dados
| Variável | Descrição | Obrigatório | Exemplo |
|----------|-----------|-------------|---------|
| `DATABASE_USERNAME` | Usuário do PostgreSQL | ✅ | `user` |
| `DATABASE_PASSWORD` | Senha do PostgreSQL | ✅ | `pass123` |
| `DATABASE_NAME` | Nome do banco de dados | ✅ | `meu-postgres` |
| `DATABASE_HOST` | Host do PostgreSQL | ✅ | `localhost` |
| `DATABASE_PORT` | Porta do PostgreSQL | ✅ | `5432` |
| `DATABASE_MAX_IDLE_CONNS` | Conexões idle máximas | ❌ | `10` |
| `DATABASE_MAX_OPEN_CONNS` | Conexões abertas máximas | ❌ | `100` |
| `DATABASE_CONN_MAX_IDLE_TIME` | Tempo máximo idle | ❌ | `5m` |
| `DATABASE_CONN_MAX_LIFE_TIME` | Tempo de vida da conexão | ❌ | `1h` |

### Exemplo de Configuração (Linux/Mac)

```bash
export PORT=:8080
export ENVIRONMENT=dev
export DATABASE_USERNAME=user
export DATABASE_PASSWORD=pass123
export DATABASE_NAME=meu-postgres
export DATABASE_HOST=localhost
export DATABASE_PORT=5432
export DATABASE_MAX_IDLE_CONNS=10
export DATABASE_MAX_OPEN_CONNS=100
export DATABASE_CONN_MAX_IDLE_TIME=5m
export DATABASE_CONN_MAX_LIFE_TIME=1h
```

## 🏃 Como Executar

### Desenvolvimento

```bash
go run cmd/main.go
```

### Build e Execução

```bash
# Compilar
go build -o app cmd/main.go

# Executar
./app
```

## 🧪 Testes

```bash
# Executar todos os testes
go test ./...

# Testes com cobertura
go test -cover ./...

# Testes verbose
go test -v ./...
```

## 📚 Recursos Adicionais

- [Documentação do Go](https://golang.org/doc/)
- [Arquitetura Hexagonal](https://alistair.cockburn.us/hexagonal-architecture/)
- [Bun ORM](https://bun.uptrace.dev/)
- [Uber Dig](https://github.com/uber-go/dig)

## 🤝 Contribuindo

Contribuições são bem-vindas! Sinta-se à vontade para abrir issues ou pull requests.

## 📄 Licença

Este projeto está sob a licença MIT.

## 👤 Autor

**Iesley Bezerra**
- GitHub: [@iybe](https://github.com/iybe)

---

⭐ Se este projeto foi útil, considere dar uma estrela!
