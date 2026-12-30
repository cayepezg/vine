package main

import (
	"cy/vine/internal/controllers"
	"cy/vine/internal/interceptors"
	"cy/vine/pkg/config"
	"cy/vine/pkg/connection"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

func main() {

	path := config.GetContextPath()
	router := mux.NewRouter().StrictSlash(false)
	protected := router.PathPrefix(path).Subrouter()
	protected.Use(interceptors.ResponseContentTypeInterceptor)

	protected.HandleFunc("/cia", controllers.CreateCia).Methods(http.MethodPost)
	protected.HandleFunc("/cia_persona", controllers.AddCiaPersona).Methods(http.MethodPost)
	protected.HandleFunc("/cia_persona_telefono", controllers.AddCiaPerTlf).Methods(http.MethodPost)
	protected.HandleFunc("/cia_persona_telefono", controllers.DelCiaPerTlf).Methods(http.MethodDelete)

	protected.HandleFunc("/cia_full_persona", controllers.AddCiaFullPersona).Methods(http.MethodPost)
	protected.HandleFunc("/cia_full_persona/list", controllers.ListCiaPersona).Methods(http.MethodPost)
	protected.HandleFunc("/cia_persona_credencial", controllers.AddCiaPersonaCredencia).Methods(http.MethodPost)
	protected.HandleFunc("/cia_persona_credencial/{idcia}/{nropersona}/{tipo}", controllers.GetCiaPersonaCredencia).Methods(http.MethodGet)

	protected.HandleFunc("/access", controllers.LogAccess).Methods(http.MethodPost)
	protected.HandleFunc("/access_embedding", controllers.LogAccessEmbedding).Methods(http.MethodPost)

	protected.HandleFunc("/persona_consulta", controllers.GetPersona).Methods(http.MethodPost)

	// DOCS
	router.HandleFunc("/doc", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(config.GetHTMLSwagger()))
	})
	router.HandleFunc("/swagger.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		http.ServeFile(w, r, "./swagger.yaml")
	})

	router.HandleFunc("/shoot", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		http.ServeFile(w, r, "./index.html")
	})

	router.HandleFunc("/registro", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		http.ServeFile(w, r, "./registro_cia_persona.html")
	})

	h := handlers.CORS(handlers.AllowedHeaders([]string{"X-Requested-With", "Content-Type", "Authorization"}),
		handlers.AllowedHeaders([]string{"X-Requested-With", "Content-Type", "Authorization"}),
		handlers.AllowedMethods([]string{
			http.MethodGet,
			http.MethodHead,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions}))
	log.Printf("Doc: http://localhost%s:%s/doc\n", path, config.GetConfig().ApiServerPort)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", config.GetConfig().ApiServerPort), h(router)))

}

func init() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	config.InitConf()
	connection.GetConnection()
}
