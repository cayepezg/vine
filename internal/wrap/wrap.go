package wrap

import (
	models "cy/vine/internal/model"
	"math"
	"time"
)

type CiaWrap struct {
	Persona     *PersonaWrap `json:"persona"`
	Nropersona  *int         `json:"nropersona"`
	Nombrecorto string       `json:"nombrecorto"`
	Nombrelargo string       `json:"nombrelargo"`
	Urlimg1     *string      `json:"urlimg_1,omitempty"`
	Urlimg2     *string      `json:"urlimg_2,omitempty"`
	Urlimg3     *string      `json:"urlimg_3,omitempty"`
	Util1       *string      `json:"util_1,omitempty"`
	Util2       *string      `json:"util_2,omitempty"`
	Util3       *string      `json:"util_3,omitempty"`
	Util4       *string      `json:"util_4,omitempty"`
}

type PersonaWrap struct {
	Nropersona      *int                 `json:"nropersona"`
	Tipnip          *string              `json:"tipnip"`
	Codnip          *string              `json:"codnip"`
	Nombreprimero   *string              `json:"nombreprimero"`
	Nombresegundo   *string              `json:"nombresegundo,omitempty"`
	Apellidoprimero *string              `json:"apellidoprimero"`
	Apellidosegundo *string              `json:"apellidosegundo,omitempty"`
	Nombrecompleto  *string              `json:"nombrecompleto"`
	Nombrecorto     *string              `json:"nombrecorto"`
	Sexocod         *string              `json:"sexocod"`
	Estadocivilcod  *string              `json:"estadocivilcod,omitempty"`
	Fechanacimiento *string              `json:"fechanacimiento,omitempty"`
	Email1          *string              `json:"email_1,omitempty"`
	Telefonos       *[]PersonaTefonoWrap `json:"telefonos,omitempty"`
}

type PersonaTefonoWrap struct {
	Nropersona *int    `json:"nropersona,omitempty"`
	Telefono   *string `json:"telefono"` // Paiscod + Areacod + Numero
	Tipo       string  `json:"tipo"`     // P: Principal, M: Movil, O: Otro
	Paiscod    string  `json:"paiscod"`
	Areacod    string  `json:"areacod"`
	Numero     string  `json:"numero"`
}

type VinPersonaWrap struct {
	PersonaWrap
	Idcia       int     `json:"idcia"`
	Tipopersona *string `json:"tipopersona,omitempty"`
	FechaInicio *string `json:"fecha_inicio,omitempty"`
	URLInf      *string `json:"url_inf,omitempty"`
	UUID        *string `json:"uuid,omitempty"`
}

type VinPersonaCredencialWrap struct {
	IDCia            int        `json:"idcia"`
	Nropersona       int        `json:"nropersona"`
	Tipo             string     `json:"tipo"`
	Identificador    string     `json:"identificador"`
	Embedding        *[]float32 `json:"embedding"`
	Activo           bool       `json:"activo"`
	FechaCreacion    *time.Time `json:"fecha_creacion,omitempty"`
	FechaVencimiento *time.Time `json:"fecha_vencimiento,omitempty"`
}

type EmbeddingMatch struct {
	models.VinPersonaCredencial
	Similarity float64 `gorm:"column:similarity"`
}

type AccessLogRequest struct {
	IDCia         int    `json:"idcia"`
	Tipo          string `json:"tipo"`
	Identificador string `json:"identificador"`
}

type AccessLogInfo struct {
	CiaNombrecorto string    `json:"cia_nombrecorto"`
	CiaNombrelargo string    `json:"cia_nombrelargo"`
	CiaUrlimg_1    string    `json:"cia_urlimg_1"`
	Tipnip         string    `json:"tipnip"`
	Codnip         string    `json:"codnip"`
	Nombrecorto    string    `json:"nombrecorto"`
	Nombrecompleto string    `json:"nombrecompleto"`
	Tipo           string    `json:"tipo"`
	Fecha          time.Time `json:"fecha"`
}

type ListRequest struct {
	Pagina      *int `json:"pagina,omitzero"`
	RegsXPagina *int `json:"regs_x_pagina,omitzero"`
}

type List[T any] struct {
	TotalRegistros *int `json:"total_registros,omitzero"`
	Pagina         *int `json:"pagina,omitzero"`
	RegsXPagina    *int `json:"regs_x_pagina,omitzero"`
	Paginas        *int `json:"paginas,omitzero"`
	Results        []T  `json:"results,omitempty"`
}

func (l *List[T]) GetPaginas() {
	paginas := 0
	if l.TotalRegistros == nil || *l.TotalRegistros < 1 ||
		l.RegsXPagina == nil || *l.RegsXPagina < 1 {
		l.Paginas = &paginas
		return
	}
	paginas = int(math.Ceil(float64(*l.TotalRegistros) / float64(*l.RegsXPagina)))
	l.Paginas = &paginas
}

type Mensaje struct {
	Mensaje      string  `json:"mensaje,omitempty"`
	Descripcion  *string `json:"descripcion,omitempty"`
	ErrorCode    *string `json:"error_code,omitempty"`
	ErrorMensaje *string `json:"error_mesaje,omitempty"`
}
