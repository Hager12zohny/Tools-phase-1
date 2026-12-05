package platform

import (
    "bufio"
    "net/url"
    "os"
    "strings"
)

type Config struct {
    Port          string
    DatabaseURL   string
    JWTSecret     string
    AdminEmail    string
    AdminPassword string
    CORSOrigin    string
}

func LoadConfig() Config {
    loadDotEnv(".env")
    return Config{
        Port:          getenv("PORT", "8080"),
        DatabaseURL:   databaseURL(),
        JWTSecret:     getenv("JWT_SECRET", "dev-secret-change-me"),
        AdminEmail:    getenv("ADMIN_EMAIL", "admin@bostalite.local"),
        AdminPassword: getenv("ADMIN_PASSWORD", "admin12345"),
        CORSOrigin:    getenv("CORS_ORIGIN", "http://localhost:5173"),
    }
}

// databaseURL builds the URL from DB_* vars when DB_HOST is set (containers,
// password from a Podman secret); otherwise uses DATABASE_URL (local dev).
func databaseURL() string {
    host := getenv("DB_HOST", "")
    if host == "" {
        return getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/bosta_lite?sslmode=disable")
    }
    u := url.URL{
        Scheme:   "postgres",
        User:     url.UserPassword(getenv("DB_USER", "postgres"), getenv("DB_PASSWORD", "")),
        Host:     host + ":" + getenv("DB_PORT", "5432"),
        Path:     "/" + getenv("DB_NAME", "bosta_lite"),
        RawQuery: "sslmode=disable",
    }
    return u.String()
}

// getenv reads KEY, else the file named by KEY_FILE (a Podman secret
// mounted under /run/secrets), else returns fallback.
func getenv(key, fallback string) string {
    if v, ok := os.LookupEnv(key); ok && v != "" {
        return v
    }
    if path, ok := os.LookupEnv(key + "_FILE"); ok && path != "" {
        if b, err := os.ReadFile(path); err == nil {
            return strings.TrimSpace(string(b))
        }
    }
    return fallback
}

func loadDotEnv(path string) {
    f, err := os.Open(path)
    if err != nil {
        return
    }
    defer f.Close()
    sc := bufio.NewScanner(f)
    for sc.Scan() {
        line := strings.TrimSpace(sc.Text())
        if line == "" || strings.HasPrefix(line, "#") {
            continue
        }
        k, v, ok := strings.Cut(line, "=")
        if !ok {
            continue
        }
        k = strings.TrimSpace(k)
        v = strings.Trim(strings.TrimSpace(v), `"'`)
        if _, exists := os.LookupEnv(k); !exists {
            os.Setenv(k, v)
        }
    }
}
