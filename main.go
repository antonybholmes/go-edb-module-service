package main

import (
	"context"

	"net/http"
	"time"

	"runtime"

	beddb "github.com/antonybholmes/go-beds/db"
	cytobanddb "github.com/antonybholmes/go-cytobands/db"
	dnadb "github.com/antonybholmes/go-dna/db"
	"github.com/antonybholmes/go-edb-module-service/config"
	accountroutes "github.com/antonybholmes/go-edb-module-service/routes/account"
	"github.com/antonybholmes/go-edb-module-service/routes/modules"
	hubdb "github.com/antonybholmes/go-hubs/db"
	"github.com/antonybholmes/go-sys/env"
	awsauth "github.com/antonybholmes/go-web/auth/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/antonybholmes/go-users/client"
	"github.com/antonybholmes/go-users/middleware/access"
	"github.com/antonybholmes/go-users/session"

	"github.com/antonybholmes/go-web"
	webmiddleware "github.com/antonybholmes/go-web/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	userdb "github.com/antonybholmes/go-users/db"
	usersmiddleware "github.com/antonybholmes/go-users/middleware"

	awsweb "github.com/antonybholmes/go-web/aws"

	geneconvdb "github.com/antonybholmes/go-geneconv/db"
	genomedb "github.com/antonybholmes/go-genome/db"
	gexdb "github.com/antonybholmes/go-gex/db"
	motifsdb "github.com/antonybholmes/go-motifs/db"
	pathwaydb "github.com/antonybholmes/go-pathway/db"
	scrnadb "github.com/antonybholmes/go-scrna/db"
	seqdb "github.com/antonybholmes/go-seqs/db"
	wgsdb "github.com/antonybholmes/go-wgs/db"
	_ "github.com/mattn/go-sqlite3"

	historycache "github.com/antonybholmes/go-users/cache/history"
	usercache "github.com/antonybholmes/go-users/cache/user"

	//ginjson "github.com/gin-gonic/gin/codec/json"

	// Importing this package sets GOMEMLIMIT automatically from the cgroup memory limit.
	// By default, it sets GOMEMLIMIT to 90% of the cgroup memory limit.
	// Set the AUTOMEMLIMIT environment variable to a ratio in (0.0, 1.0], or "off".
	_ "github.com/KimMachineGun/automemlimit"
)

type (
	AboutHandler struct {
		Config *config.AppConfig
	}
)

var (
	rdb *redis.Client
)

func initCaches(cfg *config.AppConfig) {
	usercache.Init(time.Duration(cfg.Cache.Users.TTLmins)*time.Minute,
		cfg.Cache.Users.MaxSize)

	historycache.Init(time.Duration(cfg.Cache.History.TTLmins)*time.Minute,
		cfg.Cache.History.MaxSize)
}

func initDatabases(pool *pgxpool.Pool, cfg *config.AppConfig) {
	userdb.Init(pool)

	dnadb.Init(cfg.Databases.DnaDir)
	genomedb.Init(cfg.Databases.Genomes)
	//microarraydb.InitDB("data/microarray")

	gexdb.Init(cfg.Databases.Gex)

	scrnadb.Init(cfg.Databases.ScrnaDir)

	wgsdb.Init(cfg.Databases.WGS)

	geneconvdb.Init(cfg.Databases.GeneConv)

	motifsdb.Init(cfg.Databases.Motifs)

	pathwaydb.Init(cfg.Databases.Pathway)

	seqdb.Init(cfg.Databases.Seqs)

	cytobanddb.Init(cfg.Databases.CytobandsDir)

	beddb.Init(cfg.Databases.Beds)

	hubdb.Init(cfg.Databases.HubsDir)
}

func (h *AboutHandler) aboutHandler(c *gin.Context) {
	web.MakeDataResp(c, "", h.Config.App.Version)
}

func (h *AboutHandler) infoHandler(c *gin.Context) {

	validator, err := session.NewValidator(c).CheckClientInfo().Ok()

	if err != nil {
		web.BadReqResp(c, err)
		return
	}

	web.MakeDataResp(c, "", client.InfoResp{
		Arch:       runtime.GOARCH,
		ClientInfo: validator.ClientInfo,
	})
}

func setupMiddleware(r *gin.Engine, cfg *config.AppConfig) {

	corsConfig := cors.Config{
		AllowOrigins:     cfg.Cors.AllowOrigins,
		AllowMethods:     cfg.Cors.AllowMethods,
		AllowHeaders:     cfg.Cors.AllowHeaders,
		AllowCredentials: cfg.Cors.AllowCredentials,
		MaxAge:           time.Duration(cfg.Cors.MaxAge) * time.Second,
	}

	env.Debug().Msgf("CORS configuration: %+v", corsConfig)

	r.Use(gin.Recovery()) // Recover from panics

	r.Use(cors.New(corsConfig))                   // Check CORS first
	r.Use(webmiddleware.ErrorHandlerMiddleware()) // Handle errors early
	r.Use(webmiddleware.LoggingMiddleware())      // Log relevant requests only

}

func registerAppRoutesV1(
	r *gin.Engine,
	originMiddleware gin.HandlerFunc,
	rulesMiddleware gin.HandlerFunc,
	appconfig *config.AppConfig) {

	aboutHandler := &AboutHandler{
		Config: appconfig,
	}

	v1 := r.Group("/v1", originMiddleware) //, webmiddleware.ValidateQueryMiddleware())

	v1.GET("/about", aboutHandler.aboutHandler)

	accountroutes.RegisterRoutes(v1, rulesMiddleware, appconfig)
	modules.RegisterRoutes(v1, rulesMiddleware)
}

func main() {
	env.Load()

	if env.IsProduction() {
		env.Debug().Msg("running in production mode")
		gin.SetMode(gin.ReleaseMode)
	} else {
		env.Debug().Msg("running in development mode")
		gin.SetMode(gin.DebugMode)
	}

	ctx := context.Background()

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		env.Fatal().Msgf("load AWS configuration: %v", err)
	}

	ssmClient := ssm.NewFromConfig(awsCfg)

	ssmEdbStore := awsweb.NewSSMStore(ssmClient, "/edb-server")

	appconfig := config.Load(ctx, ssmClient, ssmEdbStore)

	env.SetAppName(config.AppName)

	pool, err := pgxpool.New(ctx, appconfig.Databases.User.DatabaseURL)
	if err != nil {
		env.Fatal().Msgf("configure PostgreSQL pool: %v", err)
	}

	initCaches(appconfig)

	initDatabases(pool, appconfig)

	re := access.NewRuleEngine("access-rules.json")

	ssmKeyStore := awsauth.NewSSMKeyStore(ssmEdbStore)

	key := ssmKeyStore.CurrrentKey(ctx)

	claimsParser := usersmiddleware.NewUserJWTParser(webmiddleware.NewJwtClaimsECDSAParser(key.PublicKey))

	originMiddleware := webmiddleware.VerifyOriginMiddleware(appconfig.Auth.Origin.Secret, env.IsProduction())

	rulesMiddleware := access.AccessTokenRulesMiddleware(claimsParser, re)

	router := gin.New()
	router.RedirectTrailingSlash = false // Prevents 301 redirects that break CORS

	// We should set nginx as a trusted proxy in app.trustedProxies so
	// that we can record ip addresses correctly.
	router.SetTrustedProxies(appconfig.Server.TrustedProxies)

	setupMiddleware(router, appconfig)

	registerAppRoutesV1(router,
		originMiddleware,
		rulesMiddleware,
		appconfig)

	env.Info().Msgf("starting server on %s", appconfig.Server.Port)

	srv := &http.Server{
		Addr:           appconfig.Server.Port,
		Handler:        router, // your *gin.Engine
		ReadTimeout:    time.Duration(appconfig.Server.ReadTimeoutSeconds) * time.Second,
		WriteTimeout:   time.Duration(appconfig.Server.WriteTimeoutSeconds) * time.Second,
		IdleTimeout:    time.Duration(appconfig.Server.IdleTimeoutSeconds) * time.Second,
		MaxHeaderBytes: appconfig.Server.MaxHeaderBytes,
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		env.Fatal().Msgf("server failed: %v", err)
	}
}
