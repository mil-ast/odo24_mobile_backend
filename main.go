package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/mil-ast/odo24_mobile_backend/adapter/apk"
	"github.com/mil-ast/odo24_mobile_backend/adapter/cache"
	httpapi "github.com/mil-ast/odo24_mobile_backend/adapter/http"
	"github.com/mil-ast/odo24_mobile_backend/adapter/jwt"
	"github.com/mil-ast/odo24_mobile_backend/adapter/mail"
	"github.com/mil-ast/odo24_mobile_backend/adapter/password"
	"github.com/mil-ast/odo24_mobile_backend/adapter/pdf"
	"github.com/mil-ast/odo24_mobile_backend/adapter/postgres"
	"github.com/mil-ast/odo24_mobile_backend/config"
	"github.com/mil-ast/odo24_mobile_backend/db"
	"github.com/mil-ast/odo24_mobile_backend/usecase"
)

func main() {
	defer func() {
		if err := recover(); err != nil {
			log.Println(err)
			os.Exit(1)
		}
	}()

	flag.Parse()

	log.Println("Start...")
	log.SetFlags(log.Ldate | log.Ltime | log.Llongfile)

	options, err := config.ReadConfig()
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}

	fmt.Print("Create DB connection... ")
	var connMaxLifetime time.Duration
	if options.Db.ConnMaxLifetimeSec > 0 {
		connMaxLifetime = time.Duration(options.Db.ConnMaxLifetimeSec) * time.Second
	}

	conn, err := db.Open(db.Options{
		DriverName:       options.Db.DriverName,
		ConnectionString: options.Db.ConnectionString,
		ConnMaxLifetime:  connMaxLifetime,
		MaxIdleConns:     options.Db.MaxIdleConns,
		MaxOpenConns:     options.Db.MaxOpenConns,
	})
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}
	defer conn.Close()
	fmt.Println("OK!")

	tokens, err := jwt.Load(
		options.App.JwtAccessPrivateKeyPath,
		options.App.JwtAccessPublicKeyPath,
		options.App.JwtRefreshPrivateKeyPath,
		options.App.JwtRefreshPublicKeyPath,
	)
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}

	mailer, err := mail.New(mail.Options{
		Host:     options.SMTP.Host,
		Port:     options.SMTP.Port,
		From:     options.SMTP.From,
		Password: options.SMTP.Password,
	}, "./sendmail")
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}

	carsRepo := postgres.NewCars(conn)
	groupsRepo := postgres.NewGroups(conn)
	servicesRepo := postgres.NewCarServices(conn)
	usersRepo := postgres.NewUsers(conn)
	codes := cache.New(options.Memcache.Addr)
	hasher := password.New(4)

	router := httpapi.NewRouter(httpapi.Controllers{
		Auth:          usecase.NewAuth(usersRepo, tokens, hasher, codes),
		Register:      usecase.NewRegister(usersRepo, codes, mailer, hasher),
		Cars:          usecase.NewCars(carsRepo),
		Groups:        usecase.NewGroups(groupsRepo),
		CarServices:   usecase.NewCarServices(servicesRepo),
		ServiceBook:   usecase.NewServiceBook(carsRepo, groupsRepo, servicesRepo, pdf.Builder{}),
		PublicCarCard: usecase.NewPublicCarCard(carsRepo, groupsRepo, servicesRepo),
		AppVersion:    usecase.NewAppVersion(apk.NewReader(options.App.ApkMetadataPath)),
	})

	fmt.Printf("Addr: %s\r\n", options.App.ServerAddr)
	if err = router.Run(options.App.ServerAddr); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}
