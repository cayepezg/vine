package config

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)

type conf struct {
	ApiServerPort    string
	ContextPath      string
	DBHost           string
	DBPort           int
	DBUser           string
	DBPassword       string
	DBName           string
	DBSSLMode        string
	DBMaxIdleConns   int
	DBMaxOpenConns   int
	RegistrosXPagina int
	LogLevel         string
	AllowedOrigins   []string
	AllowedHeaders   []string
	AllowedMethods   []string
	DireccionIP      string
	htmlSwagger      string
}

var (
	config conf
	oc     sync.Once
)

// InitConf inicializa la configuración de la aplicación.
func InitConf() {

	oc.Do(func() {
		// Puerto que escuchará el API
		if os.Getenv("API_SERVER_PORT") != "" {
			config.ApiServerPort = os.Getenv("API_SERVER_PORT")
		} else {
			config.ApiServerPort = "80"
		}

		if os.Getenv("CONTEXTPATH") != "" {
			config.ContextPath = os.Getenv("CONTEXTPATH")
			if !strings.HasPrefix(config.ContextPath, "/") {
				config.ContextPath = fmt.Sprintf("/%s", config.ContextPath)
			}

			if before, ok := strings.CutSuffix(config.ContextPath, "/"); ok {
				config.ContextPath = before
			}

		} else {
			config.ContextPath = ""
		}

		config.htmlSwagger = func() string {
			html := `
<!DOCTYPE html>
<html lang="es">
<head>

	<meta charset="utf-8">
	<title>API Xitypay</title>
	<link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">

</head>
<body>

	  <div id="swagger-ui"></div>
	  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
	  <script>
	    window.onload = function() {
		  var url_host = window.location.origin + "%s/swagger.yaml";
	      SwaggerUIBundle({
	        url: url_host,
	        dom_id: "#swagger-ui"
	      });
	    };
	  </script>

</body>
</html>`
			html = fmt.Sprintf(html, config.ContextPath)
			return html
		}()

		if os.Getenv("DB_HOST") != "" {
			config.DBHost = os.Getenv("DB_HOST")
		} else {
			config.DBHost = "localhost"
		}

		if os.Getenv("DB_PORT") != "" {
			dbPort, err := strconv.Atoi(os.Getenv("DB_PORT"))
			if err != nil {
				log.Println("No se suministró un puerto de base de datos válido. Se usará el valor por defecto (5432)")
				config.DBPort = 5432
			} else {
				config.DBPort = dbPort
			}
		}

		if os.Getenv("DB_USER") != "" {
			config.DBUser = os.Getenv("DB_USER")
		} else {
			config.DBUser = "user"
		}

		if os.Getenv("DB_PASSWORD") != "" {
			config.DBPassword = os.Getenv("DB_PASSWORD")
		} else {
			config.DBPassword = "password"
		}

		if os.Getenv("DB_NAME") != "" {
			config.DBName = os.Getenv("DB_NAME")
		} else {
			config.DBName = "knoios"
		}

		if os.Getenv("DB_SSL_MODE") != "" {
			config.DBSSLMode = os.Getenv("DB_SSL_MODE")
		} else {
			config.DBSSLMode = "disable"
		}

		if os.Getenv("DB_MAXIDLECONNS") != "" {
			db_maxidleconns, err := strconv.Atoi(os.Getenv("DB_MAXIDLECONNS"))
			if err == nil {
				config.DBMaxIdleConns = db_maxidleconns
			} else {
				log.Printf("Error parseando DB_MAXIDLECONNS = %s . %s .Se usará el valor 1.\n",
					os.Getenv("DB_MAXIDLECONNS"), err.Error())
				config.DBMaxIdleConns = 1
			}
		} else {
			config.DBMaxIdleConns = 1
		}

		if os.Getenv("DB_MAXOPENCONNS") != "" {
			db_maxopenconns, err := strconv.Atoi(os.Getenv("DB_MAXOPENCONNS"))
			if err == nil {
				config.DBMaxOpenConns = db_maxopenconns
			} else {
				log.Printf("Error parseando DB_MAXOPENCONNS = %s . %s .Se usará el valor 1.\n",
					os.Getenv("DB_MAXOPENCONNS"), err.Error())
				config.DBMaxOpenConns = 1
			}
		} else {
			config.DBMaxOpenConns = 1
		}

		if os.Getenv("REGISTROS_X_PAGINA") != "" {
			registros_x_pagina, err := strconv.Atoi(os.Getenv("REGISTROS_X_PAGINA"))
			if err == nil {
				config.RegistrosXPagina = registros_x_pagina
			} else {
				log.Printf("Error parseando REGISTROS_X_PAGINA = %s . %s .Se usará el valor 25.\n",
					os.Getenv("REGISTROS_X_PAGINA"), err.Error())
				config.RegistrosXPagina = 25
			}
		} else {
			config.RegistrosXPagina = 25
		}

		if os.Getenv("LOG_LEVEL") != "" {
			config.LogLevel = os.Getenv("LOG_LEVEL")
		} else {
			config.LogLevel = "INFO"
		}

		if os.Getenv("ALLOWED_ORIGINS") != "" {
			config.AllowedOrigins = strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",")
		} else {
			config.AllowedOrigins = []string{"*"}
		}

		if os.Getenv("ALLOWED_HEADERS") != "" {
			config.AllowedHeaders = strings.Split(os.Getenv("ALLOWED_HEADERS"), ",")
		} else {
			config.AllowedHeaders = []string{"X-Requested-With", "Content-Type", "Authorization"}
		}

		if os.Getenv("ALLOWED_METHODS") != "" {
			config.AllowedMethods = strings.Split(os.Getenv("ALLOWED_METHODS"), ",")
		} else {
			config.AllowedMethods = []string{
				http.MethodGet,
				http.MethodHead,
				http.MethodPost,
				http.MethodPut,
				http.MethodPatch,
				http.MethodDelete,
				http.MethodOptions}
		}

		if os.Getenv("DIRECCION_IP") != "" {
			config.DireccionIP = os.Getenv("DIRECCION_IP")
		} else {
			config.DireccionIP = "127.0.0.1"
		}

	})
}

func GetContextPath() string {
	return config.ContextPath
}

func GetHTMLSwagger() string {
	return config.htmlSwagger
}

func GetRegistrosXPagina() int {
	return config.RegistrosXPagina
}

func GetConfig() conf {
	return config
}
