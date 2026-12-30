package controllers

import (
	models "cy/vine/internal/model"
	"cy/vine/internal/services"
	"cy/vine/internal/wrap"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func CreateCia(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var ciaWrap wrap.CiaWrap
	if err := json.Unmarshal(body, &ciaWrap); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := services.CreateCiaFromWrap(ciaWrap)
	if err != nil {
		errStr := err.Error()
		msg := wrap.Mensaje{
			Mensaje:   "Fallo en creación de Compañía",
			ErrorCode: &errStr,
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(msg)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

func AddCiaPersona(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var ciaPersona models.VinPersona

	if err := json.Unmarshal(body, &ciaPersona); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = services.AddCiaPersona(&ciaPersona, nil)
	if err != nil {
		errStr := err.Error()
		msg := wrap.Mensaje{
			Mensaje:   "Fallo en adición de Persona a Compañía",
			ErrorCode: &errStr,
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(msg)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ciaPersona)
}

func AddCiaFullPersona(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var ciaPersonaWrap wrap.VinPersonaWrap
	if err := json.Unmarshal(body, &ciaPersonaWrap); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	pw, err := services.AddCiaFullPersona(&ciaPersonaWrap, nil)
	if err != nil {
		errStr := err.Error()
		msg := wrap.Mensaje{
			Mensaje:   "Fallo en adición de Persona a Compañía",
			ErrorCode: &errStr,
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(msg)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(pw)
}

func AddCiaPerTlf(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var tlfs struct {
		Idcia      int                       `json:"idcia"`
		Nropersona int                       `json:"nropersona"`
		Telefonos  *[]wrap.PersonaTefonoWrap `json:"telefonos"`
	}
	if err := json.Unmarshal(body, &tlfs); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	pw, err := services.AddVinPerTlf(tlfs.Idcia, tlfs.Nropersona, tlfs.Telefonos, nil)
	if err != nil {
		errStr := err.Error()
		msg := wrap.Mensaje{
			Mensaje:   "Fallo en adición teléfono",
			ErrorCode: &errStr,
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(msg)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(pw)
}

func DelCiaPerTlf(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var tlfs struct {
		Nropersona int    `json:"nropersona"`
		Telefono   string `json:"telefono"`
	}
	if err := json.Unmarshal(body, &tlfs); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = services.DelVinPerTlf(tlfs.Nropersona, tlfs.Telefono, nil)
	if err != nil {
		errStr := err.Error()
		msg := wrap.Mensaje{
			Mensaje:   "Fallo en adición teléfono",
			ErrorCode: &errStr,
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(msg)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func ListCiaPersona(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var filtro struct {
		wrap.ListRequest
		Idcia  *int    `json:"idcia,omitzero"`
		Codnip *string `json:"codnip,omitempty"`
		Nombre *string `json:"nombre,omitempty"`
	}

	if err := json.Unmarshal(body, &filtro); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	list, err := services.ListCiaPersona(filtro.Idcia, filtro.Codnip,
		filtro.Nombre, filtro.Pagina, filtro.RegsXPagina, nil)
	if err != nil {
		errStr := err.Error()
		msg := wrap.Mensaje{
			Mensaje: func() string {
				if errStr == "404" {
					return "No se consiguieron resultados"
				}
				return errStr
			}(),
			ErrorCode: &errStr,
		}
		if errStr == "404" {
			w.WriteHeader(http.StatusNotFound)
		} else {
			w.WriteHeader(http.StatusBadRequest)
		}
		json.NewEncoder(w).Encode(msg)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(list)
}

func AddCiaPersonaCredencia(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var ciaPerCredWrap wrap.VinPersonaCredencialWrap

	if err := json.Unmarshal(body, &ciaPerCredWrap); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ciaPerCred := models.VinPersonaCredencial{
		IDCia:            ciaPerCredWrap.IDCia,
		Nropersona:       ciaPerCredWrap.Nropersona,
		Tipo:             ciaPerCredWrap.Tipo,
		Identificador:    ciaPerCredWrap.Identificador,
		Activo:           ciaPerCredWrap.Activo,
		FechaCreacion:    ciaPerCredWrap.FechaCreacion,
		FechaVencimiento: ciaPerCredWrap.FechaVencimiento,
	}

	err = services.AddCiaPersonaCredencial(&ciaPerCred, ciaPerCredWrap.Embedding, nil)
	if err != nil {
		errStr := err.Error()
		msg := wrap.Mensaje{
			Mensaje:   "Fallo adicionando Credencial a Persona",
			ErrorCode: &errStr,
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(msg)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ciaPerCred)
}

func GetCiaPersonaCredencia(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)

	idcia := func() *int {
		idciaStr := vars["idcia"]
		r, e := strconv.Atoi(idciaStr)
		if e != nil {
			return nil
		}
		return &r
	}()
	if idcia == nil || *idcia < 1 {
		msg := wrap.Mensaje{
			Mensaje: "Idcia inválido",
			ErrorCode: func() *string {
				e := "400"
				return &e
			}(),
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(msg)
		return
	}

	nropersona := func() *int {
		nropersonaStr := vars["nropersona"]
		r, e := strconv.Atoi(nropersonaStr)
		if e != nil {
			return nil
		}
		return &r
	}()
	if nropersona == nil || *nropersona < 1 {
		msg := wrap.Mensaje{
			Mensaje: "nropersona inválido",
			ErrorCode: func() *string {
				e := "400"
				return &e
			}(),
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(msg)
		return
	}

	tipo := vars["tipo"]
	if tipo == "" {
		msg := wrap.Mensaje{
			Mensaje: "tipo inválido",
			ErrorCode: func() *string {
				e := "400"
				return &e
			}(),
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(msg)
		return
	}

	cred, err := services.GetCiaPersonaCredencial(*idcia, *nropersona, tipo, nil)
	if err != nil {
		errStr := err.Error()

		if errStr == "404" {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		msg := wrap.Mensaje{
			Mensaje:   "Fallo consultando Credencial de Persona",
			ErrorCode: &errStr,
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(msg)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(cred)
}

func LogAccess(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var logAcc wrap.AccessLogRequest

	if err := json.Unmarshal(body, &logAcc); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	logInf, err := services.LogAccess(logAcc.IDCia, logAcc.Tipo, logAcc.Identificador, nil)
	if err != nil {
		errStr := err.Error()
		msg := wrap.Mensaje{
			Mensaje:   "Fallo en registro de Log",
			ErrorCode: &errStr,
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(msg)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(logInf)
}

func LogAccessEmbedding(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var logAcc struct {
		IDCia     int       `json:"idcia"`     // Identificador de la empresa
		Embedding []float32 `json:"embedding"` // Vector facial normalizado L2 de 512 dimensiones
	}

	if err := json.Unmarshal(body, &logAcc); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	logInf, err := services.LogAccessEmbedding(logAcc.IDCia, logAcc.Embedding, nil)
	if err != nil {
		errStr := err.Error()
		msg := wrap.Mensaje{
			Mensaje:   "Fallo en registro de Log",
			ErrorCode: &errStr,
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(msg)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(logInf)
}
