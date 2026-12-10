package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib" // registra el driver "pgx" en database/sql
	"github.com/joho/godotenv"

	"github.com/nebulosa/nebulosa/internal/service"
	"github.com/nebulosa/nebulosa/internal/store"
	"github.com/nebulosa/nebulosa/internal/transport"
)

const (
	defaultPort    = "8080"
	defaultDBHost  = "localhost"
	defaultDBPort  = "5432"
	defaultSSLMode = "disable"

	// Tamaño del pool de conexiones y tiempo máximo de espera al conectar.
	pingTimeout     = 5 * time.Second
	maxOpenConns    = 25
	maxIdleConns    = 5
	connMaxLifetime = 30 * time.Minute
)

func main() {
	// godotenv.Load no sobrescribe variables ya presentes en el entorno:
	// la configuración del sistema (Docker, CI, producción) manda sobre el .env.
	if err := godotenv.Load(); err != nil {
		log.Printf("aviso: no se cargó .env (%v); se usan las variables de entorno del sistema", err)
	}

	// conectar base de datos
	db, err := openDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// inyectar dependencia
	bookStore := store.New(db)
	bookService := service.New(bookStore)
	bookHandler := transport.New(bookService)

	// configurar rutas
	router := gin.Default()
	bookHandler.RegisterRoutes(router)

	// empezar y escuchar servidor
	if err := router.Run(":" + envOr("PORT", defaultPort)); err != nil {
		log.Fatal(err)
	}
}

// openDB abre el pool de conexiones a PostgreSQL y verifica que responda.
func openDB() (*sql.DB, error) {
	dsn, err := buildDSN()
	if err != nil {
		return nil, err
	}

	// sql.Open no abre la conexión: solo valida los argumentos del driver.
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("abrir conexión a postgres: %w", err)
	}

	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleConns)
	db.SetConnMaxLifetime(connMaxLifetime)

	// Ping confirma que la base responde antes de levantar el servidor.
	ctx, cancel := context.WithTimeout(context.Background(), pingTimeout)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("conectar a postgres: %w", err)
	}

	return db, nil
}

// buildDSN arma la cadena de conexión a PostgreSQL.
// DATABASE_URL tiene prioridad; si está vacía se usan las variables DB_*.
func buildDSN() (string, error) {
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		return dsn, nil
	}

	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	name := os.Getenv("DB_NAME")

	var missing []string
	if user == "" {
		missing = append(missing, "DB_USER")
	}
	if password == "" {
		missing = append(missing, "DB_PASSWORD")
	}
	if name == "" {
		missing = append(missing, "DB_NAME")
	}
	if len(missing) > 0 {
		return "", fmt.Errorf(
			"configuración de base de datos incompleta: falta %s (o define DATABASE_URL)",
			strings.Join(missing, ", "),
		)
	}

	// url.URL escapa usuario y contraseña, así que caracteres como @, : o /
	// no rompen el DSN.
	dsn := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, password),
		Host:   net.JoinHostPort(envOr("DB_HOST", defaultDBHost), envOr("DB_PORT", defaultDBPort)),
		Path:   "/" + name,
	}

	query := dsn.Query()
	query.Set("sslmode", envOr("DB_SSLMODE", defaultSSLMode))
	dsn.RawQuery = query.Encode()

	return dsn.String(), nil
}

// envOr devuelve el valor de la variable de entorno o el valor por defecto.
func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
