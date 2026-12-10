package main

import (
	"net/url"
	"strings"
	"testing"
)

// clearDBEnv deja el entorno sin variables de base de datos para que cada
// caso parta de un estado conocido. t.Setenv restaura el valor original.
func clearDBEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"DATABASE_URL", "DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE",
	} {
		t.Setenv(key, "")
	}
}

func TestBuildDSNPrefersDatabaseURL(t *testing.T) {
	clearDBEnv(t)
	t.Setenv("DATABASE_URL", "postgres://otro:secreto@db.remota:6543/otra?sslmode=require")
	t.Setenv("DB_USER", "ignorado")
	t.Setenv("DB_PASSWORD", "ignorado")
	t.Setenv("DB_NAME", "ignorado")

	dsn, err := buildDSN()
	if err != nil {
		t.Fatalf("no esperaba error, obtuve: %v", err)
	}

	if dsn != "postgres://otro:secreto@db.remota:6543/otra?sslmode=require" {
		t.Errorf("DATABASE_URL debe tener prioridad, obtuve: %s", dsn)
	}
}

func TestBuildDSNFromPartsWithDefaults(t *testing.T) {
	clearDBEnv(t)
	t.Setenv("DB_USER", "postgres")
	t.Setenv("DB_PASSWORD", "secreto")
	t.Setenv("DB_NAME", "nebulosa")

	dsn, err := buildDSN()
	if err != nil {
		t.Fatalf("no esperaba error, obtuve: %v", err)
	}

	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("el DSN debe ser una URL válida: %v", err)
	}

	if parsed.Scheme != "postgres" {
		t.Errorf("scheme = %q, quiero %q", parsed.Scheme, "postgres")
	}
	if parsed.Host != "localhost:5432" {
		t.Errorf("host = %q, quiero %q (valores por defecto)", parsed.Host, "localhost:5432")
	}
	if parsed.Path != "/nebulosa" {
		t.Errorf("path = %q, quiero %q", parsed.Path, "/nebulosa")
	}
	if got := parsed.Query().Get("sslmode"); got != "disable" {
		t.Errorf("sslmode = %q, quiero %q por defecto", got, "disable")
	}
	if parsed.User.Username() != "postgres" {
		t.Errorf("usuario = %q, quiero %q", parsed.User.Username(), "postgres")
	}
	password, ok := parsed.User.Password()
	if !ok || password != "secreto" {
		t.Errorf("password mal codificada en el DSN: %q", password)
	}
}

func TestBuildDSNEscapesCredentials(t *testing.T) {
	clearDBEnv(t)
	t.Setenv("DB_HOST", "db.local")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_USER", "us@rio")
	t.Setenv("DB_PASSWORD", "p@ss:w/rd %")
	t.Setenv("DB_NAME", "nebulosa")
	t.Setenv("DB_SSLMODE", "require")

	dsn, err := buildDSN()
	if err != nil {
		t.Fatalf("no esperaba error, obtuve: %v", err)
	}

	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("el DSN debe ser una URL válida: %v", err)
	}

	if parsed.User.Username() != "us@rio" {
		t.Errorf("usuario = %q, quiero %q", parsed.User.Username(), "us@rio")
	}
	password, _ := parsed.User.Password()
	if password != "p@ss:w/rd %" {
		t.Errorf("password = %q, quiero %q", password, "p@ss:w/rd %")
	}
	if parsed.Host != "db.local:5433" {
		t.Errorf("host = %q, quiero %q", parsed.Host, "db.local:5433")
	}
	if got := parsed.Query().Get("sslmode"); got != "require" {
		t.Errorf("sslmode = %q, quiero %q", got, "require")
	}
}

func TestBuildDSNFailsWhenConfigIsMissing(t *testing.T) {
	clearDBEnv(t)
	t.Setenv("DB_USER", "postgres") // solo falta password y nombre

	_, err := buildDSN()
	if err == nil {
		t.Fatal("esperaba error por configuración incompleta")
	}

	for _, want := range []string{"DB_PASSWORD", "DB_NAME"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("el error debe mencionar %s, obtuve: %v", want, err)
		}
	}
	if strings.Contains(err.Error(), "DB_USER") {
		t.Errorf("DB_USER sí estaba definida y no debe aparecer como faltante: %v", err)
	}
}

func TestEnvOr(t *testing.T) {
	t.Setenv("VARIABLE_DE_PRUEBA", "valor")

	if got := envOr("VARIABLE_DE_PRUEBA", "respaldo"); got != "valor" {
		t.Errorf("envOr con variable definida = %q, quiero %q", got, "valor")
	}
	if got := envOr("VARIABLE_INEXISTENTE", "respaldo"); got != "respaldo" {
		t.Errorf("envOr sin variable = %q, quiero %q", got, "respaldo")
	}
}
