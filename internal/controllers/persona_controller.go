package controllers

import (
	models "cy/vine/internal/model"
	"cy/vine/internal/services"
	"cy/vine/internal/wrap"
	"encoding/json"
	"io"
	"net/http"
)

// GetPersona
func GetPersona(w http.ResponseWriter, r *http.Request) {

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var persona struct {
		Nropersona int    `json:"nropersona,omitempty"`
		Tipnip     string `json:"tipnip,omitempty"`
		Codnip     string `json:"codnip,omitempty"`
	}

	if err := json.Unmarshal(body, &persona); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	per := models.PerPersona{
		Nropersona: persona.Nropersona,
		Tipnip:     persona.Tipnip,
		Codnip:     persona.Codnip,
	}

	perWrap, err := services.GetPersona(&per, nil)
	if err != nil {
		errStr := err.Error()
		msg := wrap.Mensaje{
			Mensaje:   err.Error(),
			ErrorCode: &errStr,
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(msg)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(perWrap)
}
