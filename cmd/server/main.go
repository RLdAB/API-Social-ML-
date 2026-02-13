// @title SocialMeli API
// @version 1.0
// @description API Rest para SocialMeli (followers, posts, promoçōes)
// @BasePath /
// @schemes http

package main

import (
	"log"
	"net/http"
	"os"

	_ "github.com/RLdAB/API-Social-ML/docs"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/RLdAB/API-Social-ML/internal/platform/migrations"
	postApplication "github.com/RLdAB/API-Social-ML/internal/post/application"
	postApi "github.com/RLdAB/API-Social-ML/internal/post/infrastructure/api"
	"github.com/RLdAB/API-Social-ML/internal/post/infrastructure/persistence"
	userApplication "github.com/RLdAB/API-Social-ML/internal/user/application"
	authApplication "github.com/RLdAB/API-Social-ML/internal/user/application/auth"
	userApi "github.com/RLdAB/API-Social-ML/internal/user/infrastructure/api"
	authApi "github.com/RLdAB/API-Social-ML/internal/user/infrastructure/api/auth"
	userPersistence "github.com/RLdAB/API-Social-ML/internal/user/infrastructure/persistence"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/RLdAB/API-Social-ML/internal/platform/http/middlewares"
)

func main() {
	// 1 - Configuraçāo Inicial
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	//2 - Inicializaçāo de Dependências
	log.Println("Porta definida")
	db := userPersistence.NewDB()
	log.Println("Banco conectado")

	err := migrations.Up(db, migrations.Config{
		MigrationsPath: "./migrations",
		DBName:         os.Getenv("DB_NAME"),
	})
	if err != nil {
		log.Fatalf("Falha ao rodar migrations: %v", err)
	}
	log.Println("Migrations OK")

	//Repositório (banco de dados/mock)
	userRepo := userPersistence.NewUserRepository(db)
	authService := authApplication.NewAuthService(userRepo)
	authHandlers := authApi.NewAuthHandlers(authService)
	postRepo := persistence.NewPostRepository(db)
	log.Println("Repo OK")
	//Serviços de Aplicaçāo
	followService := userApplication.NewFollowService(userRepo)
	postService := postApplication.NewPostService(postRepo, userRepo)
	userService := userApplication.NewUserService(userRepo, postRepo)
	log.Println("Services OK")
	//Handlers HTTP
	userHandler := userApi.NewUserHandlers(followService, userService, postService)
	postHandlers := postApi.NewPostHandlers(postService)
	log.Println("Handler OK")
	// 3 - Configuraçāo do Router
	r := chi.NewRouter()

	// 1) middlewares primeiro
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middlewares.ResponseTimeHeader)
	//r.Use(middleware.RedirectSlashes)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// 2) rota do swagger antes ou depois do setupRoutes (tanto faz),
	// desde que ainda não tenha chamado r.Use depois.
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	// 3) rotas da API
	setupRoutes(r, userHandler, postHandlers, authHandlers)
	log.Println("Rotas OK")
	log.Println("Iniciando API Social Meli")
	// 4 - Inicializaçāo do Servidor
	log.Printf("Server running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
