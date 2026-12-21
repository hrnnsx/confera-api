package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	_ "github.com/joho/godotenv/autoload"

	"confera/cmd/handler"
	"confera/cmd/repository"
	services "confera/cmd/service"
	"confera/internal/database"
)

type Server struct {
	port   int
	db     database.Service
	jwks   keyfunc.Keyfunc
	issuer string

	authHandler          *handler.AuthHandler
	userHandler          *handler.UserHandler
	adminHandler         *handler.AdminHandler
	categoryHandler      *handler.CategoryHandler
	eventHandler         *handler.EventHandler
	registrationHandler  *handler.RegistrationHandler
	attendanceHandler    *handler.AttendanceHandler
	eventDocumentHandler *handler.EventDocumentHandler
	reviewHandler        *handler.ReviewHandler
	certificateHandler   *handler.CertificateHandler
	sessionHandler       *handler.SessionHandler
	agendaHandler        *handler.AgendaHandler
	dashboardHandler     *handler.DashboardHandler
}

func NewServer() *http.Server {
	port, err := strconv.Atoi(os.Getenv("PORT"))
	if err != nil || port <= 0 {
		port = 8080
	}

	jwksURL := os.Getenv("SUPABASE_JWKS_URL")
	if jwksURL == "" {
		log.Fatal("SUPABASE_JWKS_URL is not configured")
	}

	jwks, err := keyfunc.NewDefault([]string{jwksURL})
	if err != nil {
		log.Fatalf("Failed to initialize Supabase JWKS: %v", err)
	}

	supabaseURL := os.Getenv("SUPABASE_URL")
	if supabaseURL == "" {
		log.Fatal("SUPABASE_URL is not configured")
	}

	serviceRoleKey := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	if serviceRoleKey == "" {
		log.Fatal("SUPABASE_SERVICE_ROLE_KEY is not configured")
	}

	storageBucket := os.Getenv("SUPABASE_STORAGE_BUCKET")
	if storageBucket == "" {
		storageBucket = "event-documents"
	}

	certificateBucket := os.Getenv("SUPABASE_CERTIFICATE_STORAGE_BUCKET")
	if certificateBucket == "" {
		certificateBucket = "event-certificates"
	}

	certificateStorageRepo := repository.NewStorageRepository(
		supabaseURL,
		serviceRoleKey,
		certificateBucket,
	)

	db := database.New()

	// ** Auth dependencies
	authRepo := &repository.SupabaseAuthRepository{
		BaseURL: supabaseURL,
		APIKey:  os.Getenv("SUPABASE_API_KEY"),
		Client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
	authService := &services.AuthService{AuthRepo: authRepo}
	authHandler := &handler.AuthHandler{AuthService: authService}

	// ** User dependencies
	userRepo := &repository.UserRepository{DB: db.DB()}
	userService := &services.UserService{UserRepo: userRepo}
	userHandler := &handler.UserHandler{UserService: userService}

	// ** Admin dependencies
	adminRepo := &repository.AdminRepository{DB: db.DB()}
	adminService := &services.AdminService{AdminRepo: adminRepo}
	adminHandler := &handler.AdminHandler{AdminService: adminService}

	// ** Category dependencies
	categoryRepo := &repository.CategoryRepository{DB: db.DB()}
	categoryService := &services.CategoryService{CategoryRepo: categoryRepo}
	categoryHandler := &handler.CategoryHandler{CategoryService: categoryService}

	// ** Event dependencies
	eventRepo := &repository.EventRepository{DB: db.DB()}
	eventService := &services.EventService{EventRepo: eventRepo}
	eventHandler := &handler.EventHandler{EventService: eventService}

	// ** Registration dependencies
	registrationRepo := &repository.RegistrationRepository{DB: db.DB()}
	registrationService := &services.RegistrationService{RegistrationRepo: registrationRepo}
	registrationHandler := &handler.RegistrationHandler{RegistrationService: registrationService}

	// ** Attendance dependencies
	attendanceRepo := &repository.AttendanceRepository{DB: db.DB()}
	attendanceService := &services.AttendanceService{AttendanceRepo: attendanceRepo}
	attendanceHandler := &handler.AttendanceHandler{AttendanceService: attendanceService}

	// ** Document dependencies
	documentRepo := &repository.EventDocumentRepository{DB: db.DB()}
	storageRepo := repository.NewStorageRepository(
		supabaseURL,
		serviceRoleKey,
		storageBucket,
	)
	documentService := &services.EventDocumentService{DocumentRepo: documentRepo, StorageRepo: storageRepo}
	documentHandler := &handler.EventDocumentHandler{DocumentService: documentService}

	// ** Review dependencies
	reviewRepo := &repository.ReviewRepository{DB: db.DB()}
	reviewService := &services.ReviewService{ReviewRepo: reviewRepo}
	reviewHandler := &handler.ReviewHandler{ReviewService: reviewService}

	// ** Certificate dependencies
	certificateRepo := &repository.CertificateRepository{DB: db.DB()}
	certificateService := &services.CertificateService{CertificateRepo: certificateRepo, StorageRepo: certificateStorageRepo}
	certificateHandler := &handler.CertificateHandler{CertificateService: certificateService}

	// ** Session dependencies
	sessionRepo := &repository.SessionRepository{DB: db.DB()}
	sessionService := &services.SessionService{SessionRepo: sessionRepo}
	sessionHandler := &handler.SessionHandler{SessionService: sessionService}

	// ** Agenda dependencies
	agendaRepo := &repository.AgendaRepository{DB: db.DB()}
	agendaService := &services.AgendaService{AgendaRepo: agendaRepo}
	agendaHandler := &handler.AgendaHandler{AgendaService: agendaService}

	// ** Dashboard dependencies
	dashboardRepo := &repository.DashboardRepository{DB: db.DB()}
	dashboardService := &services.DashboardService{DashboardRepo: dashboardRepo}
	dashboardHandler := &handler.DashboardHandler{DashboardService: dashboardService}

	app := &Server{
		port:   port,
		db:     db,
		jwks:   jwks,
		issuer: supabaseURL + "/auth/v1",

		authHandler:          authHandler,
		userHandler:          userHandler,
		adminHandler:         adminHandler,
		categoryHandler:      categoryHandler,
		eventHandler:         eventHandler,
		registrationHandler:  registrationHandler,
		attendanceHandler:    attendanceHandler,
		eventDocumentHandler: documentHandler,
		reviewHandler:        reviewHandler,
		certificateHandler:   certificateHandler,
		sessionHandler:       sessionHandler,
		agendaHandler:        agendaHandler,
		dashboardHandler:     dashboardHandler,
	}

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", app.port),
		Handler:      app.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}
