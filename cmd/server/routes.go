package main

import (
	"github.com/RLdAB/API-Social-ML/internal/platform/http/middlewares"
	postapi "github.com/RLdAB/API-Social-ML/internal/post/infrastructure/api"
	userapi "github.com/RLdAB/API-Social-ML/internal/user/infrastructure/api"
	authApi "github.com/RLdAB/API-Social-ML/internal/user/infrastructure/api/auth"
	"github.com/go-chi/chi/v5"
)

func setupRoutes(r *chi.Mux, userHandlers *userapi.UserHandlers, postHandlers *postapi.PostHandlers, authHandlers *authApi.AuthHandlers) {
	// ========== USERS ==========
	r.Route("/users", func(r chi.Router) {
		// CRUD
		r.Post("/", userHandlers.CreateUser)
		r.Get("/", userHandlers.ListUsers)

		r.With(middlewares.ValidateIntURLParam("userId")).Get("/{userId}", userHandlers.GetUserByID)
		r.With(middlewares.ValidateIntURLParam("userId")).Put("/{userId}", userHandlers.UpdateUser)

		// follow/unfollow: valida userId e sellerId
		r.With(
			middlewares.ValidateIntURLParam("userId"),
			middlewares.ValidateIntURLParam("sellerId"),
		).Post("/{userId}/follow/{sellerId}", userHandlers.FollowUser)

		r.With(
			middlewares.ValidateIntURLParam("userId"),
			middlewares.ValidateIntURLParam("sellerId"),
		).Put("/{userId}/follow/{sellerId}", userHandlers.UnfollowUser)

		// followers: valida userId
		r.With(middlewares.ValidateIntURLParam("userId")).Get("/{userId}/followers/count", userHandlers.GetFollowersCount)
		r.With(middlewares.ValidateIntURLParam("userId")).Get("/{userId}/followers/list", userHandlers.GetFollowerList)

		// following/followed: valida userId
		r.With(middlewares.ValidateIntURLParam("userId")).Get("/{userId}/following/list", userHandlers.GetFollowingList)
		r.With(middlewares.ValidateIntURLParam("userId")).Get("/{userId}/followed/list", userHandlers.GetFollowingList)

	})

	// valida `userId`
	r.Route("/products/followed", func(r chi.Router) {
		r.With(middlewares.ValidateIntURLParam("userId")).Get("/latest/{userId}", userHandlers.GetRecentFollowedPosts) // latest (últimas 2 semanas)
		r.With(middlewares.ValidateIntURLParam("userId")).Get("/{userId}/list", userHandlers.GetRecentFollowedPosts)   // list + order=date_asc|date_desc
	})

	// Produtos (US-0005) e Promoções (US-0010)
	r.Route("/products", func(r chi.Router) {
		r.Post("/publish", postHandlers.CreateProductPost)
		r.Post("/promo-pub", postHandlers.CreatePromoProductPost)
		// US-0012
		r.Get("/promo-pub/list", postHandlers.ListPromoPostsBySeller)
	})

	// valida `sellerId`
	r.With(middlewares.ValidateIntURLParam("sellerId")).Get("/sellers/{sellerId}/promotions/count", userHandlers.CountPromotionsBySeller)

	r.Post("/auth/login", authHandlers.Login)

}
