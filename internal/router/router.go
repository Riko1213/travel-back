package router

import (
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
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	userRepo := repository.NewUserRepository(db)
	packageRepo := repository.NewPackageRepository(db)
	bookingRepo := repository.NewBookingRepository(db)
	visaRepo := repository.NewVisaRepository(db)
	visagroupRepo := repository.NewVisaGroupRepository(db)
	visaappRepo := repository.NewVisaApplicationRepository(db)

	authService := service.NewAuthService(userRepo, cfg)
	userService := service.NewUserService(userRepo)
	packageService := service.NewPackageService(packageRepo)
	bookingService := service.NewBookingService(bookingRepo, packageRepo)
	visaService := service.NewVisaService(visaRepo)
	visagroupService := service.NewVisaGroupService(visagroupRepo, visaRepo)
	visaappService := service.NewVisaApplicationService(visaappRepo, visaRepo,userRepo, visagroupRepo)

	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	packageHandler := handler.NewPackageHandler(packageService)
	bookingHandler := handler.NewBookingHandler(bookingService)
	visaHandler := handler.NewVisaHandler(visaService)
	visagroupHandler := handler.NewVisaGroupHandler(visagroupService)
	visaappHandler := handler.NewVisaApplicationHandler(visaappService)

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
			users.GET("",middleware.RequireRole("admin"), userHandler.GetUsers)
			users.GET("/:id",middleware.RequireRole("admin"), userHandler.GetUserByID)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id",middleware.RequireRole("admin"), userHandler.DeleteUser)
		}
		
		packages := api.Group("/packages")
		packages.GET("", packageHandler.GetList)
		packages.GET("/:id", packageHandler.GetByID)
		packages.Use(middleware.AuthMiddleware(cfg))
		{
			packages.PUT("/:id",middleware.RequireRole("admin"), packageHandler.Update)
			packages.POST("",middleware.RequireRole("admin"), packageHandler.Create)
			
		}

		bookings := api.Group("/bookings")
		bookings.Use(middleware.AuthMiddleware(cfg))
		{
			bookings.POST("", bookingHandler.Create)
			bookings.GET("/:id", bookingHandler.GetByID)
			bookings.GET("/my", bookingHandler.GetMyBookings)
			bookings.GET("",middleware.RequireRole("admin"),bookingHandler.AllList)
			bookings.GET("/package/:id", bookingHandler.GetByMyPackageID)
			bookings.PUT("/:id/verify-payment",middleware.RequireRole("admin"),bookingHandler.UpdatePayment)
			bookings.PUT("/:id/status",middleware.RequireRole("admin"),bookingHandler.UpdateBookingStatus)
		}

		visa := api.Group("/visas")
		visa.GET("", visaHandler.GetList)
		visa.GET("/:id", visaHandler.GetByID)
		visa.Use(middleware.AuthMiddleware(cfg))
		{
			visa.POST("",middleware.RequireRole("admin"), visaHandler.Create)
			visa.PUT("/:id",middleware.RequireRole("admin"), visaHandler.Update)
		}

		vgroup := api.Group("/visa-groups")
		vgroup.GET("", visagroupHandler.GetList)
		vgroup.Use(middleware.AuthMiddleware(cfg))
		{
			vgroup.POST("",middleware.RequireRole("admin"), visagroupHandler.Create)
			vgroup.PUT("/:id",middleware.RequireRole("admin"), visagroupHandler.Update)
		}

		visaapp := api.Group("/visa-applications")
		visaapp.Use(middleware.AuthMiddleware(cfg))
		{
			visaapp.GET("",middleware.RequireRole("admin"), visaappHandler.GetList)
			visaapp.GET("/my", visaappHandler.GetMyApplications)
			visaapp.GET("/:id", visaappHandler.GetByID)
			visaapp.DELETE("/:id",middleware.RequireRole("admin"), visaappHandler.Delete)
			visaapp.POST("",middleware.RequireRole("admin"), visaappHandler.Create)
			visaapp.PUT("/:id/status",middleware.RequireRole("admin"), visaappHandler.UpdateStatus)
			
		}
		
	}

	return r
}