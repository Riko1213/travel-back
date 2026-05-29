package router

import (
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/Riko1213/travel/internal/config"
	"github.com/Riko1213/travel/internal/handler"
	"github.com/Riko1213/travel/internal/middleware"
	"github.com/Riko1213/travel/internal/repository"
	"github.com/Riko1213/travel/internal/service"
)

func Setup(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://203.217.139.119", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	cld, err := config.NewCloudinary(cfg)
	if err != nil {
		log.Fatal(err)
	}

	userRepo := repository.NewUserRepository(db)
	packageRepo := repository.NewPackageRepository(db)
	bookingRepo := repository.NewBookingRepository(db)
	visaRepo := repository.NewVisaRepository(db)
	visagroupRepo := repository.NewVisaGroupRepository(db)
	visaappRepo := repository.NewVisaApplicationRepository(db)
	adminRepo := repository.NewAdminRepository(db)

	authService := service.NewAuthService(userRepo, cfg)
	userService := service.NewUserService(userRepo, cld)
	packageService := service.NewPackageService(packageRepo, cld)
	bookingService := service.NewBookingService(bookingRepo, packageRepo)
	visaService := service.NewVisaService(visaRepo, cld)
	visagroupService := service.NewVisaGroupService(visagroupRepo, visaRepo)
	visaappService := service.NewVisaApplicationService(visaappRepo, visaRepo, userRepo, visagroupRepo)
	adminService := service.NewAdminService(adminRepo)

	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	packageHandler := handler.NewPackageHandler(packageService)
	bookingHandler := handler.NewBookingHandler(bookingService)
	visaHandler := handler.NewVisaHandler(visaService)
	visagroupHandler := handler.NewVisaGroupHandler(visagroupService)
	visaappHandler := handler.NewVisaApplicationHandler(visaappService)
	adminHandler := handler.NewAdminHandler(adminService)

	r.GET("/health", handler.Health)

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		users := api.Group("/users")
		users.Use(middleware.AuthMiddleware(cfg))
		{
			users.GET("", middleware.RequireRole("admin"), userHandler.GetUsers)
			users.GET("/:id", middleware.RequireRole("admin"), userHandler.GetUserByID)
			users.PUT("/:id", userHandler.UpdateUser)
			users.PUT("/:id/image", userHandler.UploadImage)
			users.DELETE("/:id", middleware.RequireRole("admin"), userHandler.DeleteUser)
			users.DELETE("/:id/image", middleware.RequireRole("admin"), userHandler.DeleteImage)
			users.POST("/:id/documents", userHandler.UploadDocument)
			users.DELETE("/:id/documents/:doc_id", userHandler.DeleteDocument)
		}

		packages := api.Group("/packages")
		packages.GET("", packageHandler.GetList)
		packages.GET("/:id", packageHandler.GetByID)
		packages.GET("/history", packageHandler.GetHistories)

		packages.Use(middleware.AuthMiddleware(cfg))
		{
			packages.PUT("/:id", middleware.RequireRole("admin"), packageHandler.Update)
			packages.POST("", middleware.RequireRole("admin"), packageHandler.Create)
			packages.GET("/admin", middleware.RequireRole("admin"), packageHandler.GetListForAdmin)

			packages.POST("/:id/image", middleware.RequireRole("admin"), packageHandler.UploadImage)
			packages.DELETE("/:id", middleware.RequireRole("admin"), packageHandler.Delete)
			packages.DELETE("/:id/image", middleware.RequireRole("admin"), packageHandler.DeleteImage)
			packages.PUT("/:id/active", middleware.RequireRole("admin"), packageHandler.UpdateActive)

			packages.POST("/:id/history", packageHandler.CreateHistory)
			packages.PUT("/history/:id", packageHandler.UpdateHistory)
			packages.DELETE("/history/:id", packageHandler.DeleteHistory)
		}

		bookings := api.Group("/bookings")
		bookings.Use(middleware.AuthMiddleware(cfg))
		{
			bookings.POST("", bookingHandler.Create)
			bookings.GET("/:id", bookingHandler.GetByID)
			bookings.GET("/my", bookingHandler.GetMyBookings)
			bookings.GET("", middleware.RequireRole("admin"), bookingHandler.AllList)
			bookings.GET("/package/:id", bookingHandler.GetByMyPackageID)
			bookings.PUT("/:id/verify-payment", middleware.RequireRole("admin"), bookingHandler.UpdatePayment)
			bookings.PUT("/:id/status", middleware.RequireRole("admin"), bookingHandler.UpdateBookingStatus)
		}

		visa := api.Group("/visas")
		visa.GET("", visaHandler.GetList)
		visa.GET("/:id", visaHandler.GetByID)
		visa.Use(middleware.AuthMiddleware(cfg))
		{
			visa.POST("", middleware.RequireRole("admin"), visaHandler.Create)
			visa.PUT("/:id", middleware.RequireRole("admin"), visaHandler.Update)
			visa.POST("/:id/image", middleware.RequireRole("admin"), visaHandler.UploadImage)
			visa.DELETE("/:id", middleware.RequireRole("admin"), visaHandler.Delete)
			visa.DELETE("/:id/image", middleware.RequireRole("admin"), visaHandler.DeleteImage)
		}

		vgroup := api.Group("/visa-groups")
		vgroup.GET("", visagroupHandler.GetList)
		vgroup.Use(middleware.AuthMiddleware(cfg))
		{
			vgroup.POST("", middleware.RequireRole("admin"), visagroupHandler.Create)
			vgroup.PUT("/:id", middleware.RequireRole("admin"), visagroupHandler.Update)
			vgroup.DELETE("/:id", middleware.RequireRole("admin"), visagroupHandler.Delete)
		}

		visaapp := api.Group("/visa-applications")
		visaapp.Use(middleware.AuthMiddleware(cfg))
		{
			visaapp.GET("", middleware.RequireRole("admin"), visaappHandler.GetList)
			visaapp.GET("/my", visaappHandler.GetMyApplications)
			visaapp.GET("/:id", visaappHandler.GetByID)
			visaapp.DELETE("/:id", middleware.RequireRole("admin"), visaappHandler.Delete)
			visaapp.POST("", middleware.RequireRole("admin"), visaappHandler.Create)
			visaapp.PUT("/:id/status", middleware.RequireRole("admin"), visaappHandler.UpdateStatus)
		}
		admin := api.Group("/admin")
		admin.Use(middleware.AuthMiddleware(cfg), middleware.RequireRole("admin"))
		{
			admin.GET("/stats", adminHandler.GetDashboardStats)
		}

	}

	return r
}
