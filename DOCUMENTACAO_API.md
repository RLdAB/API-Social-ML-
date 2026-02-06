# 📚 Documentação Completa da API SocialMeli

## 📋 Índice
1. [Visão Geral](#visão-geral)
2. [Arquitetura](#arquitetura)
3. [Entidades e Modelos](#entidades-e-modelos)
4. [Camadas da Aplicação](#camadas-da-aplicação)
5. [Endpoints e Funcionalidades](#endpoints-e-funcionalidades)
6. [Fluxo de Dados](#fluxo-de-dados)
7. [Exemplos Práticos](#exemplos-práticos)

---

## 🎯 Visão Geral

A **API SocialMeli** é uma API REST desenvolvida em **Go (Golang)** que simula uma rede social de e-commerce, onde:
- **Usuários** podem ser **compradores** ou **vendedores**
- **Vendedores** podem publicar **produtos** e **promoções**
- **Compradores** podem **seguir vendedores** e ver um **feed** com produtos dos vendedores seguidos
- A API gerencia relacionamentos de **follow/unfollow**, **publicações**, **promoções** e **métricas**

### Tecnologias Utilizadas
- **Go 1.25.5**
- **GORM** (ORM para Go)
- **PostgreSQL** (banco de dados)
- **Chi Router** (roteador HTTP)
- **Swagger** (documentação da API)

---

## 🏗️ Arquitetura

A API segue o padrão de arquitetura em **camadas (Layered Architecture)**:

```
┌─────────────────────────────────────────┐
│         HTTP Layer (Handlers)           │  ← Recebe requisições HTTP
├─────────────────────────────────────────┤
│      Application Layer (Services)       │  ← Lógica de negócio
├─────────────────────────────────────────┤
│         Domain Layer (Models)           │  ← Entidades e regras
├─────────────────────────────────────────┤
│    Infrastructure Layer (Repositories)  │  ← Acesso ao banco de dados
└─────────────────────────────────────────┘
```

### Estrutura de Pastas

```
API-Social-ML-/
├── cmd/
│   └── server/
│       ├── main.go          # Ponto de entrada da aplicação
│       └── routes.go        # Definição de todas as rotas
├── internal/
│   ├── user/                # Módulo de Usuários
│   │   ├── domain/          # Entidades e interfaces
│   │   ├── application/     # Serviços de negócio
│   │   └── infrastructure/  # Implementações (API e DB)
│   └── post/                # Módulo de Posts
│       ├── domain/          # Entidades e interfaces
│       ├── application/     # Serviços de negócio
│       └── infrastructure/  # Implementações (API e DB)
└── migrations/              # Scripts SQL de migração
```

---

## 📦 Entidades e Modelos

### Diagrama de Relacionamentos

```
┌─────────────┐
│    User     │
│─────────────│
│ id (PK)     │◄─────┐
│ name        │      │
│ is_seller   │      │
└─────────────┘      │
                     │
        ┌────────────┘
        │
        │ (follower_id)
        │
┌───────▼──────────┐
│     Follow       │
│──────────────────│
│ follower_id (PK) │
│ seller_id (PK)   │
└───────┬──────────┘
        │
        │ (seller_id)
        │
        │
┌───────▼──────────┐
│      Post        │
│──────────────────│
│ id (PK)          │
│ user_id (FK)     │───┐
│ product_name     │   │
│ price            │   │
│ has_promo        │   │
│ discount         │   │
└──────────────────┘   │
                       │
                       │ (user_id)
                       │
              ┌────────┘
              │
              │
        ┌─────▼─────┐
        │   User    │
        │ (seller)  │
        └───────────┘
```

**Relacionamentos:**
- Um **User** pode seguir muitos **Users** (através da tabela `Follow`)
- Um **User** (vendedor) pode ter muitos **Posts**
- Um **Post** pertence a um **User** (vendedor)

### 1. **User (Usuário)**

Representa um usuário do sistema, que pode ser um **comprador** ou **vendedor**.

```go
type User struct {
    ID         uint           `json:"id" gorm:"primaryKey"`
    CreatedAt  time.Time      `json:"-"`
    UpdatedAt  time.Time      `json:"-"`
    DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
    
    Name     string `json:"name" validate:"required,max=15"`
    IsSeller bool   `json:"is_seller"`  // true = vendedor, false = comprador
}
```

**Campos:**
- `ID`: Identificador único (chave primária)
- `Name`: Nome do usuário (máximo 15 caracteres)
- `IsSeller`: Indica se é vendedor (`true`) ou comprador (`false`)
- `CreatedAt`, `UpdatedAt`, `DeletedAt`: Timestamps gerenciados pelo GORM

**Regras de Negócio:**
- Nome não pode ser vazio
- Apenas vendedores podem criar posts
- Usuários não podem seguir a si mesmos

---

### 2. **Follow (Relacionamento de Seguir)**

Representa o relacionamento entre um **comprador** (follower) e um **vendedor** (seller).

```go
type Follow struct {
    FollowerID uint `gorm:"primaryKey;autoIncrement:false"`
    SellerID   uint `gorm:"primaryKey;autoIncrement:false"`
}
```

**Campos:**
- `FollowerID`: ID do usuário que está seguindo (comprador)
- `SellerID`: ID do vendedor sendo seguido

**Regras de Negócio:**
- Um usuário não pode seguir a si mesmo
- Só é possível seguir vendedores (`IsSeller = true`)
- Não pode seguir o mesmo vendedor duas vezes (chave primária composta)

---

### 3. **Post (Publicação)**

Representa uma publicação de produto, que pode ser **normal** ou **promocional**.

```go
type Post struct {
    ID        uint           `json:"id" gorm:"primaryKey"`
    CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
    
    UserID       uint      `json:"user_id" gorm:"index"`
    ProductID    uint      `json:"product_id"`
    ProductName  string    `json:"product_name" gorm:"size:100"`
    ProductType  string    `json:"product_type,omitempty"`
    ProductBrand string    `json:"product_brand,omitempty"`
    Category     string    `json:"category"`
    Content      string    `json:"content" gorm:"type:text"`
    Price        float64   `json:"price" gorm:"type:decimal(10,2)"`
    HasPromo     bool      `json:"has_promo"`              // true = promoção
    Discount     float64   `json:"discount" gorm:"type:decimal(5,2)"`
    PromoEndsAt  time.Time `json:"promo_ends_at,omitempty"`
}
```

**Campos Principais:**
- `UserID`: ID do vendedor que publicou
- `ProductName`: Nome do produto
- `Price`: Preço do produto
- `HasPromo`: Indica se é uma promoção
- `Discount`: Desconto (entre 0 e 1, ex: 0.15 = 15%)
- `Category`: Categoria do produto
- `CreatedAt`: Data de criação (pode ser customizada)

**Regras de Negócio:**
- Apenas vendedores podem criar posts
- Produto deve ter nome e preço válidos
- Se `HasPromo = true`, o desconto deve estar entre 0 e 1 (0% a 100%)

---

### 4. **Product (Produto)**

Estrutura auxiliar para receber dados de produto nas requisições.

```go
type Product struct {
    ID    int     `json:"product_id"`
    Name  string  `json:"product_name"`
    Type  string  `json:"type,omitempty"`
    Brand string  `json:"brand,omitempty"`
    Color string  `json:"color,omitempty"`
    Notes string  `json:"notes,omitempty"`
    Price float64 `json:"price,omitempty"`
}
```

---

## 🎯 Camadas da Aplicação

### 1. **Domain Layer (Camada de Domínio)**

Localização: `internal/user/domain/` e `internal/post/domain/`

**Responsabilidades:**
- Define as **entidades** (User, Post, Follow)
- Define as **interfaces** dos repositórios
- Define os **erros** de domínio
- Contém as **regras de negócio** básicas

**Interfaces Principais:**

```go
// UserRepository - Interface para operações de usuário
type UserRepository interface {
    CreateUser(user *User) error
    FindByID(id uint) (*User, error)
    UserExists(id uint) bool
    CreateFollow(followerID, sellerID uint) error
    DeleteFollow(followerID, sellerID uint) error
    GetFollowersCount(userID uint) (int, error)
    GetFollowerList(userID uint, order string) ([]User, error)
    GetFollowingList(userID uint, order string) ([]User, error)
    ListUsers() ([]User, error)
    UpdateUser(id uint, user *User) error
}

// PostRepository - Interface para operações de posts
type PostRepository interface {
    CreatePost(post *Post) error
    GetPostsByUser(userID uint) ([]Post, error)
    GetRecentFollowedPosts(followerID uint, weeks int, order string) ([]Post, error)
    CountPromotionsBySeller(sellerID uint) (int, error)
    GetPromoPostsBySeller(sellerID uint) ([]Post, error)
}
```

**Erros de Domínio:**

```go
// User Domain Errors
ErrUserNotFound     = "user not found"
ErrSelfFollow       = "cannot follow yourself"
ErrNotASeller       = "target user is not a seller"
ErrAlreadyFollowing = "already following"
ErrInvalidUser      = "user name cannot be empty"

// Post Domain Errors
ErrOnlySellerCanPublish = "only sellers can publish products"
ErrInvalidPayload       = "invalid payload"
ErrInvalidDate          = "date must be in format dd-MM-yyyy"
ErrInvalidPromotion     = "invalid promotion data"
```

---

### 2. **Application Layer (Camada de Aplicação)**

Localização: `internal/user/application/` e `internal/post/application/`

**Responsabilidades:**
- Implementa a **lógica de negócio**
- Valida regras de negócio
- Orquestra chamadas aos repositórios
- Não conhece detalhes de HTTP ou banco de dados

#### **UserService**

```go
type UserService struct {
    userRepo userDomain.UserRepository
    postRepo postDomain.PostRepository
}
```

**Métodos Principais:**
- `CreateUser(user *User) error`: Cria um novo usuário
- `GetUserByID(id uint) (*User, error)`: Busca usuário por ID
- `UpdateUser(id uint, updated *User) error`: Atualiza usuário
- `ListUsers() ([]User, error)`: Lista todos os usuários
- `GetRecentFollowedPosts(userID uint, weeks int, order string)`: Busca feed de posts
- `CountPromotionsBySeller(sellerId uint) (int, error)`: Conta promoções de um vendedor

#### **FollowService**

```go
type FollowService struct {
    repo domain.UserRepository
}
```

**Métodos Principais:**
- `Execute(userID, sellerID uint) error`: Cria relacionamento de follow
- `Unfollow(userID, sellerID uint) error`: Remove relacionamento
- `GetFollowersCount(userID uint) (int, error)`: Conta seguidores
- `GetFollowerList(userID uint, order string)`: Lista seguidores
- `GetFollowingList(userID uint, order string)`: Lista vendedores seguidos

#### **PostService**

```go
type PostService struct {
    postRepo postdomain.PostRepository
    userRepo userDomain.UserRepository
}
```

**Métodos Principais:**
- `CreatePost(post *Post) error`: Cria um post normal
- `CreateProduct(payload ProductPayload) (*Post, error)`: Cria post de produto
- `CreatePromoProduct(payload *PromoProductPayload) error`: Cria post promocional
- `ListPromoPostsBySeller(userID uint) ([]Post, string, error)`: Lista promoções de um vendedor

---

### 3. **Infrastructure Layer (Camada de Infraestrutura)**

#### **3.1. API Layer (Handlers HTTP)**

Localização: `internal/user/infrastructure/api/` e `internal/post/infrastructure/api/`

**Responsabilidades:**
- Recebe requisições HTTP
- Valida dados de entrada
- Chama os serviços de aplicação
- Formata respostas HTTP
- Trata erros e retorna códigos HTTP apropriados

**UserHandlers:**

```go
type UserHandlers struct {
    followService *userApp.FollowService
    userService   *userApp.UserService
    postService   *postApp.PostService
}
```

**Métodos HTTP:**
- `CreateUser`: `POST /users`
- `ListUsers`: `GET /users`
- `GetUserByID`: `GET /users/{userId}`
- `UpdateUser`: `PUT /users/{userId}`
- `FollowUser`: `POST /users/{userId}/follow/{sellerId}`
- `UnfollowUser`: `PUT /users/{userId}/follow/{sellerId}`
- `GetFollowersCount`: `GET /users/{userId}/followers/count`
- `GetFollowerList`: `GET /users/{userId}/followers/list`
- `GetFollowingList`: `GET /users/{userId}/following/list`
- `GetRecentFollowedPosts`: `GET /products/followed/{userId}/list`
- `CountPromotionsBySeller`: `GET /sellers/{sellerId}/promotions/count`

**PostHandlers:**

```go
type PostHandlers struct {
    postService *application.PostService
}
```

**Métodos HTTP:**
- `CreateProductPost`: `POST /products/publish`
- `CreatePromoProductPost`: `POST /products/promo-pub`
- `ListPromoPostsBySeller`: `GET /products/promo-pub/list`

#### **3.2. Persistence Layer (Repositórios)**

Localização: `internal/user/infrastructure/persistence/` e `internal/post/infrastructure/persistence/`

**Responsabilidades:**
- Implementa as interfaces dos repositórios
- Acessa o banco de dados usando GORM
- Executa queries SQL
- Converte dados do banco para entidades de domínio

**GormUserRepository:**

```go
type GormUserRepository struct {
    db *gorm.DB
}
```

**Métodos Implementados:**
- `CreateUser`: Insere novo usuário no banco
- `FindByID`: Busca usuário por ID
- `UserExists`: Verifica se usuário existe
- `CreateFollow`: Cria relacionamento de follow
- `DeleteFollow`: Remove relacionamento
- `GetFollowersCount`: Conta seguidores (JOIN com tabela follows)
- `GetFollowerList`: Lista seguidores com ordenação
- `GetFollowingList`: Lista vendedores seguidos com ordenação
- `ListUsers`: Lista todos os usuários
- `UpdateUser`: Atualiza dados do usuário

**GormPostRepository:**

```go
type GormPostRepository struct {
    db *gorm.DB
}
```

**Métodos Implementados:**
- `CreatePost`: Insere novo post no banco
- `GetPostsByUser`: Busca posts de um usuário
- `GetRecentFollowedPosts`: Busca posts dos vendedores seguidos (JOIN com follows)
- `CountPromotionsBySeller`: Conta promoções de um vendedor
- `GetPromoPostsBySeller`: Lista todas as promoções de um vendedor

---

## 🛣️ Endpoints e Funcionalidades

### **Rotas de Usuários**

#### 1. Criar Usuário
```
POST /users
Body: { "name": "João", "is_seller": true }
Response: 201 { "id": 1, "name": "João", "is_seller": true }
```

#### 2. Listar Usuários
```
GET /users
Response: 200 { "users": [...] }
```

#### 3. Buscar Usuário por ID
```
GET /users/{userId}
Response: 200 { "id": 1, "name": "João", "is_seller": true }
```

#### 4. Atualizar Usuário
```
PUT /users/{userId}
Body: { "name": "João Silva", "is_seller": true }
Response: 204 (No Content)
```

### **Rotas de Follow/Unfollow**

#### 5. Seguir Vendedor
```
POST /users/{userId}/follow/{sellerId}
Response: 201 { "message": "follow relationship created successfully" }
```

**Validações:**
- `userId` não pode ser igual a `sellerId`
- Ambos os usuários devem existir
- `sellerId` deve ser um vendedor (`is_seller = true`)
- Não pode seguir o mesmo vendedor duas vezes

#### 6. Deixar de Seguir
```
PUT /users/{userId}/follow/{sellerId}
Response: 204 (No Content)
```

#### 7. Contar Seguidores
```
GET /users/{userId}/followers/count
Response: 200 { "followers_count": 5 }
```

#### 8. Listar Seguidores
```
GET /users/{userId}/followers/list?order=name_asc
Response: 200 { "followers": [...] }
```

**Parâmetros de Query:**
- `order`: `name_asc` ou `name_desc` (opcional)

#### 9. Listar Vendedores Seguidos
```
GET /users/{userId}/following/list?order=name_asc
GET /users/{userId}/followed/list?order=name_asc  (alias)
Response: 200 { "following": [...] }
```

### **Rotas de Produtos e Posts**

#### 10. Publicar Produto
```
POST /products/publish
Body: {
  "user_id": 1,
  "date": "15-01-2026",
  "product": {
    "product_id": 100,
    "product_name": "Notebook",
    "type": "Eletrônicos",
    "brand": "Dell"
  },
  "category": 1,
  "price": 3500.00,
  "has_promo": false
}
Response: 201 { "id": 1, "user_id": 1, ... }
```

**Validações:**
- `user_id` deve ser um vendedor
- `product_name` e `price` são obrigatórios
- `date` formato: `dd-MM-yyyy` (ex: "15-01-2026")

#### 11. Publicar Produto Promocional
```
POST /products/promo-pub
Body: {
  "user_id": 1,
  "product": {
    "product_name": "Notebook",
    "type": "Eletrônicos",
    "brand": "Dell"
  },
  "category": "1",
  "price": 3500.00,
  "has_promo": true,
  "discount": 0.15,
  "date": "2026-01-15"
}
Response: 201 { "message": "promo published" }
```

**Validações:**
- `user_id` deve ser um vendedor
- `has_promo` deve ser `true`
- `discount` deve estar entre 0 e 1 (0% a 100%)
- `date` formato: `yyyy-MM-dd` (ex: "2026-01-15")

#### 12. Listar Promoções de um Vendedor
```
GET /products/promo-pub/list?user_id=1
Response: 200 {
  "user_id": 1,
  "user_name": "João",
  "posts": [...]
}
```

### **Rotas de Feed**

#### 13. Feed de Posts dos Vendedores Seguidos
```
GET /products/followed/latest/{userId}?weeks=2&order=date_desc
GET /products/followed/{userId}/list?weeks=2&order=date_desc
Response: 200 {
  "user_id": 1,
  "weeks": 2,
  "count": 5,
  "posts": [...]
}
```

**Parâmetros de Query:**
- `weeks`: Número de semanas para buscar (padrão: 2)
- `order`: `date_asc` ou `date_desc` (padrão: `date_desc`)

**Funcionalidade:**
- Busca posts dos vendedores que o usuário segue
- Filtra apenas posts das últimas N semanas
- Ordena por data de criação

### **Rotas de Métricas**

#### 14. Contar Promoções de um Vendedor
```
GET /sellers/{sellerId}/promotions/count
Response: 200 { "seller_id": 1, "promo_count": 10 }
```

---

## 🔄 Fluxo de Dados

### Exemplo 1: Criar um Usuário

```
1. Cliente faz requisição HTTP
   POST /users
   Body: { "name": "Maria", "is_seller": false }

2. Handler (user_handler.go)
   - Recebe requisição HTTP
   - Decodifica JSON para struct User
   - Valida dados básicos (nome não vazio)

3. Service (user_service.go)
   - Valida regras de negócio (nome válido)
   - Chama repositório

4. Repository (gorm_user_repository.go)
   - Executa INSERT no banco de dados
   - Retorna erro ou sucesso

5. Resposta HTTP
   - Handler formata resposta JSON
   - Retorna 201 Created com dados do usuário
```

### Exemplo 2: Seguir um Vendedor

```
1. Cliente faz requisição
   POST /users/1/follow/2

2. Handler (user_handler.go)
   - Extrai userId=1 e sellerId=2 da URL
   - Chama FollowService.Execute(1, 2)

3. FollowService (follow_service.go)
   - Valida: userId != sellerId
   - Valida: ambos usuários existem
   - Valida: sellerId é vendedor
   - Chama repository.CreateFollow(1, 2)

4. Repository (gorm_user_repository.go)
   - Verifica se já existe follow
   - Se não existe, insere na tabela follows
   - Retorna erro ou sucesso

5. Resposta HTTP
   - Handler retorna 201 Created
```

### Exemplo 3: Buscar Feed de Posts

```
1. Cliente faz requisição
   GET /products/followed/1/list?weeks=2&order=date_desc

2. Handler (user_handler.go)
   - Extrai userId=1 da URL
   - Extrai weeks=2 e order=date_desc da query
   - Chama UserService.GetRecentFollowedPosts(1, 2, "date_desc")

3. UserService (user_service.go)
   - Valida: usuário existe
   - Chama PostRepository.GetRecentFollowedPosts(1, 2, "date_desc")

4. PostRepository (gorm_post_repository.go)
   - Executa JOIN entre posts e follows
   - Filtra por follower_id = 1
   - Filtra por created_at >= (hoje - 2 semanas)
   - Ordena por created_at DESC
   - Retorna lista de posts

5. Handler formata resposta
   - Converte posts para DTOs
   - Retorna JSON com posts
```

---

## 💡 Exemplos Práticos

### Cenário 1: Setup Inicial

```bash
# 1. Criar um vendedor
POST /users
{
  "name": "Loja Tech",
  "is_seller": true
}
# Response: { "id": 1, "name": "Loja Tech", "is_seller": true }

# 2. Criar um comprador
POST /users
{
  "name": "João",
  "is_seller": false
}
# Response: { "id": 2, "name": "João", "is_seller": false }

# 3. Comprador segue vendedor
POST /users/2/follow/1
# Response: { "message": "follow relationship created successfully" }
```

### Cenário 2: Vendedor Publica Produtos

```bash
# 1. Publicar produto normal
POST /products/publish
{
  "user_id": 1,
  "date": "20-01-2026",
  "product": {
    "product_id": 100,
    "product_name": "iPhone 15",
    "type": "Smartphone",
    "brand": "Apple"
  },
  "category": 1,
  "price": 8000.00,
  "has_promo": false
}

# 2. Publicar produto em promoção
POST /products/promo-pub
{
  "user_id": 1,
  "product": {
    "product_name": "MacBook Pro",
    "type": "Notebook",
    "brand": "Apple"
  },
  "category": "1",
  "price": 12000.00,
  "has_promo": true,
  "discount": 0.20,
  "date": "2026-01-20"
}
```

### Cenário 3: Comprador Vê Feed

```bash
# Buscar feed dos últimos 2 semanas
GET /products/followed/2/list?weeks=2&order=date_desc

# Response:
{
  "user_id": 2,
  "weeks": 2,
  "count": 2,
  "posts": [
    {
      "id": 2,
      "user_id": 1,
      "product": {
        "product_name": "MacBook Pro",
        ...
      },
      "price": 12000.00,
      "has_promo": true,
      "discount": 0.20,
      "created_at": "2026-01-20T00:00:00Z"
    },
    {
      "id": 1,
      "user_id": 1,
      "product": {
        "product_name": "iPhone 15",
        ...
      },
      "price": 8000.00,
      "has_promo": false,
      "created_at": "2026-01-20T00:00:00Z"
    }
  ]
}
```

### Cenário 4: Consultar Métricas

```bash
# Contar seguidores de um vendedor
GET /users/1/followers/count
# Response: { "followers_count": 5 }

# Contar promoções de um vendedor
GET /sellers/1/promotions/count
# Response: { "seller_id": 1, "promo_count": 3 }

# Listar todas as promoções de um vendedor
GET /products/promo-pub/list?user_id=1
# Response: { "user_id": 1, "user_name": "Loja Tech", "posts": [...] }
```

---

## 🔍 Conceitos Importantes

### 1. **Injeção de Dependências**

A aplicação usa injeção de dependências para facilitar testes e manutenção:

```go
// main.go
db := userPersistence.NewDB()
userRepo := userPersistence.NewUserRepository(db)
postRepo := persistence.NewPostRepository(db)
followService := userApplication.NewFollowService(userRepo)
userService := userApplication.NewUserService(userRepo, postRepo)
userHandler := userApi.NewUserHandlers(followService, userService, postService)
```

### 2. **Interfaces vs Implementações**

- **Domain** define **interfaces** (contratos)
- **Infrastructure** implementa essas interfaces
- Isso permite trocar implementações (ex: mock para testes)

### 3. **DTOs (Data Transfer Objects)**

Os handlers convertem entidades de domínio para DTOs antes de retornar:

```go
// Entidade de domínio (interna)
type User struct {
    ID uint
    Name string
    IsSeller bool
}

// DTO (resposta HTTP)
type UserResponse struct {
    ID       uint   `json:"id"`
    Name     string `json:"name"`
    IsSeller bool   `json:"is_seller"`
}
```

### 4. **Tratamento de Erros**

Erros são mapeados para códigos HTTP apropriados:

```go
func handleServiceError(w http.ResponseWriter, err error) {
    switch err {
    case domain.ErrUserNotFound:
        writeError(w, http.StatusNotFound, err.Error())
    case domain.ErrAlreadyFollowing:
        writeError(w, http.StatusBadRequest, err.Error())
    case domain.ErrSelfFollow:
        writeError(w, http.StatusBadRequest, err.Error())
    default:
        writeError(w, http.StatusInternalServerError, "internal server error")
    }
}
```

### 5. **GORM e Migrations**

O GORM gerencia automaticamente as tabelas:

```go
db.AutoMigrate(
    &userdomain.User{},
    &userdomain.Follow{},
    &postdomain.Post{},
)
```

Isso cria as tabelas automaticamente baseado nas structs.

---

## 🚀 Como Executar

### Opção 1: Usando Docker Compose (Recomendado)

A forma mais simples de executar a aplicação é usando Docker Compose, que já configura o banco de dados PostgreSQL:

```bash
# 1. Subir os containers (aplicação + banco de dados)
docker-compose up -d

# 2. Verificar se os containers estão rodando
docker-compose ps

# 3. Ver logs da aplicação
docker-compose logs -f app

# 4. Parar os containers
docker-compose down
```

A API estará disponível em `http://localhost:8080`

**Vantagens:**
- Não precisa instalar PostgreSQL localmente
- Configuração automática do banco de dados
- Ambiente isolado e reproduzível

### Opção 2: Executar Localmente

#### 1. Configurar Banco de Dados

Você precisa ter o PostgreSQL instalado e rodando. Configure as variáveis de ambiente:

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=socialmeli
export DB_PASSWORD=socialmeli
export DB_NAME=socialmeli
```

Ou crie um arquivo `.env` (se a aplicação suportar).

#### 2. Instalar Dependências

```bash
go mod download
```

#### 3. Executar Aplicação

```bash
go run cmd/server/main.go
```

A API estará disponível em `http://localhost:8080`

### 3. Acessar Documentação Swagger

```
http://localhost:8080/swagger/index.html
```

### 4. Testar Endpoints

Você pode testar os endpoints usando:

**cURL:**
```bash
# Criar um usuário
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name": "João", "is_seller": true}'

# Listar usuários
curl http://localhost:8080/users
```

**Postman:**
- Importe a coleção do Swagger: `http://localhost:8080/swagger/doc.json`
- Ou crie requisições manualmente seguindo a documentação

### Estrutura Docker

A aplicação usa um **Dockerfile multi-stage**:

1. **Build Stage**: Compila a aplicação Go
2. **Runtime Stage**: Imagem Alpine leve apenas com o binário

O `docker-compose.yml` define:
- **Serviço `app`**: Aplicação Go na porta 8080
- **Serviço `postgres`**: Banco de dados PostgreSQL na porta 5432
- **Healthcheck**: Garante que o PostgreSQL está pronto antes de iniciar a app

---

## 📝 Resumo para Estagiário

### O que você precisa entender:

1. **Arquitetura em Camadas**: Cada camada tem uma responsabilidade específica
   - **Handlers**: Recebem HTTP, validam entrada, chamam serviços
   - **Services**: Implementam lógica de negócio
   - **Repositories**: Acessam banco de dados

2. **Fluxo de uma Requisição**:
   ```
   HTTP Request → Handler → Service → Repository → Database
   Database → Repository → Service → Handler → HTTP Response
   ```

3. **Entidades Principais**:
   - **User**: Usuário (comprador ou vendedor)
   - **Follow**: Relacionamento de seguir
   - **Post**: Publicação de produto

4. **Regras de Negócio Importantes**:
   - Apenas vendedores criam posts
   - Não pode seguir a si mesmo
   - Feed mostra apenas posts dos vendedores seguidos

5. **Padrões Utilizados**:
   - **Repository Pattern**: Abstrai acesso ao banco
   - **Service Layer**: Centraliza lógica de negócio
   - **DTO Pattern**: Separa modelos internos de respostas HTTP

---

## 🎓 Próximos Passos

Para entender melhor, recomendo:

1. **Ler o código** seguindo o fluxo de uma requisição simples (ex: criar usuário)
2. **Testar os endpoints** usando Postman ou curl
3. **Adicionar logs** para ver o fluxo de execução
4. **Ler os testes** para entender casos de uso
5. **Explorar o Swagger** para ver todos os endpoints disponíveis

---

## ✅ Checklist de Aprendizado

Use este checklist para garantir que você entendeu os conceitos principais:

### Conceitos Fundamentais
- [ ] Entendo o que é uma arquitetura em camadas
- [ ] Sei a diferença entre Domain, Application e Infrastructure
- [ ] Compreendo o padrão Repository
- [ ] Entendo o que são DTOs e por que são usados

### Entidades
- [ ] Sei o que é um User e suas propriedades
- [ ] Entendo o relacionamento Follow (follower/seller)
- [ ] Compreendo a estrutura de um Post
- [ ] Sei a diferença entre post normal e promocional

### Fluxo de Dados
- [ ] Consigo rastrear uma requisição do Handler até o Banco
- [ ] Entendo como os Services validam regras de negócio
- [ ] Sei como os Repositories acessam o banco
- [ ] Compreendo o tratamento de erros

### Endpoints
- [ ] Sei criar e listar usuários
- [ ] Entendo como funciona follow/unfollow
- [ ] Sei publicar produtos normais e promocionais
- [ ] Compreendo como funciona o feed de posts
- [ ] Sei consultar métricas (seguidores, promoções)

### Prática
- [ ] Consegui executar a aplicação localmente ou com Docker
- [ ] Testei pelo menos 3 endpoints diferentes
- [ ] Li e entendi pelo menos um handler completo
- [ ] Entendi como o GORM funciona (migrations, queries)

---

## 🔗 Referências Úteis

### Documentação das Tecnologias
- [Go Documentation](https://go.dev/doc/)
- [GORM Documentation](https://gorm.io/docs/)
- [Chi Router](https://github.com/go-chi/chi)
- [Swagger/OpenAPI](https://swagger.io/specification/)

### Padrões de Arquitetura
- **Clean Architecture**: Separação de responsabilidades
- **Repository Pattern**: Abstração de acesso a dados
- **Service Layer**: Lógica de negócio centralizada
- **DTO Pattern**: Transferência de dados entre camadas

---

## 📞 Dúvidas Comuns

### Por que usar interfaces nos repositórios?
**Resposta**: Interfaces permitem trocar implementações facilmente. Por exemplo, você pode criar um mock para testes sem precisar de um banco de dados real.

### Por que separar Handlers, Services e Repositories?
**Resposta**: Cada camada tem uma responsabilidade única:
- **Handlers**: Lidam com HTTP (protocolo de comunicação)
- **Services**: Implementam regras de negócio (lógica da aplicação)
- **Repositories**: Acessam dados (banco de dados)

Isso facilita manutenção, testes e mudanças futuras.

### O que é GORM?
**Resposta**: GORM é um ORM (Object-Relational Mapping) para Go. Ele converte structs Go em tabelas SQL e facilita operações no banco de dados sem escrever SQL manualmente.

### Por que usar DTOs?
**Resposta**: DTOs separam os modelos internos (domínio) das respostas HTTP. Isso permite:
- Mudar modelos internos sem quebrar a API
- Adicionar campos calculados nas respostas
- Esconder campos sensíveis

---

**Boa sorte no aprendizado! 🚀**
