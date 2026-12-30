package services

import (
	"bytes"
	models "cy/vine/internal/model"
	"cy/vine/internal/wrap"
	"cy/vine/pkg/config"
	"cy/vine/pkg/connection"
	"cy/vine/pkg/utils"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
)

const ExpectedEmbeddingDim = 512

var (
	mqttHTTPClientOnce sync.Once
	mqttHTTPClient     *http.Client
)

func CreateCia(cia *models.VinCia, tx *gorm.DB) error {
	var err error

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetTransaction()
	}()
	defer func() {
		if tx == nil && err != nil {
			t.Rollback()
		}
	}()

	err = t.Save(cia).Error
	return err
}

func CreateCiaFromWrap(wrap wrap.CiaWrap) (*wrap.CiaWrap, error) {

	var err error

	if wrap.Nropersona != nil && *wrap.Nropersona != 0 {
		err = errors.New("error.nropersona.existe")
		return nil, err
	}

	if wrap.Persona == nil {
		err = errors.New("error.datos_persona.invalido")
		return nil, err
	}

	perWrap := *wrap.Persona

	if perWrap.Nombreprimero == nil || perWrap.Apellidoprimero == nil {
		err = errors.New("error.nombres.invalido")
		return nil, err
	}

	persona := models.PerPersona{
		Tipnip: func() string {
			if perWrap.Tipnip != nil && *perWrap.Tipnip != "" {
				return *perWrap.Tipnip
			}
			return "A"
		}(),
		Codnip: func() string {
			if perWrap.Codnip != nil {
				return *perWrap.Codnip
			}
			return ""
		}(),
		Nombreprimero:   *perWrap.Nombreprimero,
		Nombresegundo:   perWrap.Nombresegundo,
		Apellidoprimero: *perWrap.Apellidoprimero,
		Apellidosegundo: perWrap.Apellidosegundo,
		Sexocod:         perWrap.Sexocod,
		Estadocivilcod:  perWrap.Estadocivilcod,
		Fechanacimiento: perWrap.Fechanacimiento,
		Email1:          perWrap.Email1,
	}

	t := connection.GetTransaction()
	defer func() {
		if err != nil {
			t.Rollback()
		}
	}()

	err = CreatePersona(&persona, t)
	if err != nil {
		return nil, err
	}

	cia := models.VinCia{
		Nropersona: persona.Nropersona,
		Nombrecorto: func() string {
			if wrap.Nombrecorto != "" {
				return wrap.Nombrecorto
			}
			return persona.Nombrecorto
		}(),
		Nombrelargo: func() string {
			if wrap.Nombrelargo != "" {
				return wrap.Nombrelargo
			}
			return persona.Nombrecompleto
		}(),
		Urlimg1: wrap.Urlimg1,
		Urlimg2: wrap.Urlimg2,
		Urlimg3: wrap.Urlimg3,
		Util1:   wrap.Util1,
		Util2:   wrap.Util2,
		Util3:   wrap.Util3,
		Util4:   wrap.Util4,
	}

	err = t.Create(&cia).Error
	if err != nil {
		return nil, err
	}

	err = t.Commit().Error
	if err != nil {
		return nil, err
	}

	wrap.Nropersona = &cia.Nropersona
	wrap.Nombrecorto = cia.Nombrecorto
	wrap.Nombrelargo = cia.Nombrelargo

	wrap.Persona.Nropersona = &persona.Nropersona
	wrap.Persona.Tipnip = &persona.Tipnip
	wrap.Persona.Codnip = &persona.Codnip
	wrap.Persona.Estadocivilcod = persona.Estadocivilcod
	wrap.Persona.Sexocod = persona.Sexocod
	wrap.Persona.Nombrecorto = &persona.Nombrecorto
	wrap.Persona.Nombrecompleto = &persona.Nombrecompleto

	return &wrap, err
}

func AddCiaPersona(ciaPersona *models.VinPersona, tx *gorm.DB) error {

	var err error

	if ciaPersona.IDCia == 0 {
		err = errors.New("error.cia.invalida")
		return err
	}

	if ciaPersona.Nropersona == 0 {
		err = errors.New("error.persona.invalida")
		return err
	}

	if ciaPersona.Tipopersona == nil || *ciaPersona.Tipopersona == "" {
		err = errors.New("error.tipopersona.invalida")
		return err
	}

	ciaPersona.UUID = func() *string {
		uuid := utils.GetUUID()
		return &uuid
	}()

	ciaPersona.FechaInicio = func() *string {
		fecha := utils.GetFechaYYYYMMDD()
		return &fecha
	}()

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetTransaction()
	}()
	defer func() {
		if err != nil {
			t.Rollback()
		}
	}()

	err = t.Save(&ciaPersona).Error
	if err != nil {
		return err
	}

	if tx == nil {
		err = t.Commit().Error
	}

	return err
}

func AddCiaFullPersona(ciaPersonaWrap *wrap.VinPersonaWrap, tx *gorm.DB) (*wrap.VinPersonaWrap, error) {

	var err error

	if ciaPersonaWrap.Idcia == 0 {
		err = errors.New("error.cia.invalida")
		return nil, err
	}

	if ciaPersonaWrap.Tipopersona == nil || *ciaPersonaWrap.Tipopersona == "" {
		err = errors.New("error.tipopersona.invalida")
		return nil, err
	}

	ciaPersona := models.VinPersona{
		IDCia:       ciaPersonaWrap.Idcia,
		Tipopersona: ciaPersonaWrap.Tipopersona,
		UUID: func() *string {
			uuid := utils.GetUUID()
			return &uuid
		}(),
		FechaInicio: func() *string {
			fecha := utils.GetFechaYYYYMMDD()
			return &fecha
		}(),
	}

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetTransaction()
	}()
	defer func() {
		if err != nil {
			t.Rollback()
		}
	}()

	w, err := GetPersona(&models.PerPersona{
		Nropersona: func() int {
			if ciaPersonaWrap.Nropersona == nil {
				return 0
			}
			return *ciaPersonaWrap.Nropersona
		}(),
		Tipnip: func() string {
			if ciaPersonaWrap.Tipnip == nil {
				return ""
			}
			return *ciaPersonaWrap.Tipnip
		}(),
		Codnip: func() string {
			if ciaPersonaWrap.Codnip == nil {
				return ""
			}
			return *ciaPersonaWrap.Codnip
		}(),
	}, t)

	// Si la persona NO existe
	if err != nil && err.Error() == "404" { // comprobar el error de que la persona NO EXISTE
		if ciaPersonaWrap.Nombreprimero == nil || ciaPersonaWrap.Apellidoprimero == nil {
			err = errors.New("error.nombres.invalido")
			return nil, err
		}

		persona := models.PerPersona{
			Tipnip: func() string {
				if ciaPersonaWrap.Tipnip != nil && *ciaPersonaWrap.Tipnip != "" {
					return *ciaPersonaWrap.Tipnip
				}
				return "A"
			}(),
			Codnip: func() string {
				if ciaPersonaWrap.Codnip != nil {
					return *ciaPersonaWrap.Codnip
				}
				return ""
			}(),
			Nombreprimero:   *ciaPersonaWrap.Nombreprimero,
			Nombresegundo:   ciaPersonaWrap.Nombresegundo,
			Apellidoprimero: *ciaPersonaWrap.Apellidoprimero,
			Apellidosegundo: ciaPersonaWrap.Apellidosegundo,
			Sexocod:         ciaPersonaWrap.Sexocod,
			Estadocivilcod:  ciaPersonaWrap.Estadocivilcod,
			Fechanacimiento: ciaPersonaWrap.Fechanacimiento,
			Email1:          ciaPersonaWrap.Email1,
		}

		err = CreatePersona(&persona, t)
		if err != nil {
			return nil, err
		}
		ciaPersona.Nropersona = persona.Nropersona
	} else {
		ciaPersona.Nropersona = *w.Nropersona
	}

	err = t.Save(&ciaPersona).Error
	if err != nil {
		return nil, err
	}

	pw, err := GetPersonaWrap(ciaPersona.IDCia, ciaPersona.Nropersona, t)
	if err != nil {
		return nil, err
	}

	if tx == nil {
		err = t.Commit().Error
	}

	return pw, err
}

func ListCiaPersona(idcia *int, codnip *string, nombre *string,
	pagina *int, regsXPagina *int, tx *gorm.DB) (*wrap.List[wrap.VinPersonaWrap], error) {

	var err error

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetConnection()
	}()

	result := t.Raw(`
		with t as (
			select pw.nropersona, p.tipnip, p.codnip,
			p.nombreprimero, p.nombresegundo,
			p.apellidoprimero, p.apellidosegundo,
			p.nombrecompleto, p.nombrecorto,
			p.sexocod, p.estadocivilcod, p.fechanacimiento,
			p.email_1, pw.idcia, pw.tipopersona, pw.fecha_inicio,
			pw.url_inf, pw.uuid, t.telefonos, count(*) over() as total
			from vin_persona pw
			inner join per_persona p
				on p.nropersona = pw.nropersona
			left join lateral (
				select json_agg(
					json_build_object(
						'telefono', t.telefono,
						'paiscod', t.paiscod,
						'areacod', t.areacod,
						'numero', t.numero,
						'tipo', t.tipo
					)
				) as telefonos
				from per_persona_telefono t
				where nropersona = pw.nropersona
			) t on true
			where (@idcia ::integer is null or pw.idcia = @idcia ::integer)
			and (@codnip ::text is null or p.codnip = @codnip ::text)
			and (@nombre ::text is null or p.nombrecompleto ilike @nombre ::text)
			order by pw.nropersona desc
			offset ((@pagina -1) * @regs_x_pagina ::integer)
			fetch first (@regs_x_pagina ::integer) row only
		)
		select json_build_object(
			'total_registros', (select coalesce(t.total, 0) from t limit 1),
			'results', coalesce((json_agg(to_jsonb(t) - 'total')), '[]'::json),
			'regs_x_pagina', @regs_x_pagina ::integer,
			'pagina', @pagina ::integer
		)
		from t;
	`, map[string]interface{}{
		"idcia":  idcia,
		"codnip": codnip,
		"nombre": func() *string {
			if nombre != nil && *nombre != "" {
				nombreIlike := fmt.Sprintf("%%%s%%", *nombre)
				return &nombreIlike
			}
			return nil
		}(),
		"pagina": func() int {
			if pagina != nil && *pagina > 0 {
				return *pagina
			}
			return 1
		}(),
		"regs_x_pagina": func() int {
			if regsXPagina != nil && *regsXPagina > 0 {
				return *regsXPagina
			}
			return config.GetRegistrosXPagina()
		}(),
	})

	var resultStr string
	err = result.Scan(&resultStr).Error
	if result.RowsAffected < 1 {
		return nil, err
	}

	if resultStr == "" {
		err = errors.New("404")
		return nil, err
	}

	var resp wrap.List[wrap.VinPersonaWrap]
	err = json.Unmarshal([]byte(resultStr), &resp)
	if err != nil {
		return nil, err
	}

	if resp.TotalRegistros == nil || *resp.TotalRegistros < 1 ||
		resp.Results == nil || len(resp.Results) < 1 {
		err = errors.New("404")
		return nil, err
	}

	resp.GetPaginas()

	return &resp, err
}

func AddCiaPersonaCredencial(ciaPerCred *models.VinPersonaCredencial, embedding *[]float32, tx *gorm.DB) error {

	var err error

	if ciaPerCred.IDCia == 0 {
		err = errors.New("error.idcia.invalido")
		return err
	}

	if ciaPerCred.Nropersona == 0 {
		err = errors.New("error.nropersona.invalido")
		return err
	}

	if ciaPerCred.Tipo == "" {
		err = errors.New("error.tipopersona.invalido")
		return err
	}

	if ciaPerCred.Tipo != "facialEmbedding" && ciaPerCred.Identificador == "" {
		err = errors.New("error.identificador.invalido")
		return err
	}

	if ciaPerCred.FechaCreacion == nil {
		ciaPerCred.FechaCreacion = utils.GetFecha()
	}

	if ciaPerCred.Tipo == "facialEmbedding" {
		if embedding == nil || len(*embedding) != ExpectedEmbeddingDim {
			err = errors.New("error.embedding.invalido")
			return err
		}
		normVec, norm, err := normalizeL2(*embedding)
		if err != nil {
			return err
		}
		vec := pgvector.NewVector(normVec)
		ciaPerCred.Embedding = &vec

		ciaPerCred.Identificador = fmt.Sprintf("%d-%d-facialEmbedding", ciaPerCred.IDCia, ciaPerCred.Nropersona)
		log.Printf("NormApplied: %v", norm)
	}

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetTransaction()
	}()
	defer func() {
		if err != nil {
			t.Rollback()
		}
	}()

	err = t.Save(&ciaPerCred).Error
	if err != nil {
		return err
	}

	if tx == nil {
		err = t.Commit().Error
	}

	return err
}

func GetCiaPersonaCredencial(idcia int, nropersona int, tipo string, tx *gorm.DB) (*wrap.VinPersonaCredencialWrap, error) {

	var err error

	if idcia < 1 {
		err = errors.New("error.idcia.invalido")
		return nil, err
	}

	if nropersona < 1 {
		err = errors.New("error.nropersona.invalido")
		return nil, err
	}

	if tipo == "" {
		err = errors.New("error.tipo.invalido")
		return nil, err
	}

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetConnection()
	}()

	cred := models.VinPersonaCredencial{
		IDCia:      idcia,
		Nropersona: nropersona,
		Tipo:       tipo,
	}

	err = t.Take(&cred).Error
	if err != nil {
		if err.Error() == "record not found" {
			return nil, errors.New("404")
		}
		return nil, err
	}

	credWrap := wrap.VinPersonaCredencialWrap{
		IDCia:            cred.IDCia,
		Nropersona:       cred.IDCia,
		Tipo:             cred.Tipo,
		Identificador:    cred.Identificador,
		Embedding:        nil,
		Activo:           cred.Activo,
		FechaCreacion:    cred.FechaCreacion,
		FechaVencimiento: cred.FechaVencimiento,
	}

	return &credWrap, err
}

func LogAccess(idcia int, tipo string, identificador string, tx *gorm.DB) (*wrap.AccessLogInfo, error) {

	var err error

	if idcia == 0 {
		err = errors.New("error.idcia.invalido")
		return nil, err
	}

	if tipo == "" {
		err = errors.New("error.tipoaccess.invalido")
		return nil, err
	}

	if identificador == "" {
		err = errors.New("error.identificador.invalido")
		return nil, err
	}

	log.Printf("Logeando acceso a\nidcia: %d\ntipo: %s\nidentificador: %s",
		idcia, tipo, identificador)

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetTransaction()
	}()
	defer func() {
		if err != nil {
			t.Rollback()
		}
	}()

	credencial, err := getCredencial(idcia, tipo, identificador, t)

	log.Println(utils.StructToString(credencial))

	if err != nil {
		return nil, err
	}
	if credencial == nil {
		err = errors.New("error.obtencion.credenciales")
		return nil, err
	}
	if !credencial.Activo {
		err = errors.New("error.credencial.inactiva")
		return nil, err
	}
	if credencial.FechaVencimiento != nil && credencial.FechaVencimiento.Before(time.Now()) {
		err = errors.New("error.credencial.vencida")
		return nil, err
	}

	al := models.VinAccessLog{
		IDCia:         idcia,
		Nropersona:    credencial.Nropersona,
		Tipo:          tipo,
		Identificador: identificador,
		Fecha:         *utils.GetFecha(),
	}

	err = t.Save(&al).Error
	if err != nil {
		return nil, err
	}

	logInf, err := getLogAccessInfo(al.ID, t)
	if err != nil {
		return nil, err
	}

	if tx == nil {
		err = t.Commit().Error
		if err != nil {
			return nil, err
		}
	}

	go notificaMQTT(idcia, *logInf)

	return logInf, err
}

func LogAccessEmbedding(idcia int, enbedding []float32, tx *gorm.DB) (*wrap.AccessLogInfo, error) {

	var err error

	if idcia == 0 {
		err = errors.New("error.idcia.invalido")
		return nil, err
	}

	if len(enbedding) != ExpectedEmbeddingDim {
		err = errors.New("error.embedding.invalido")
		return nil, err
	}

	log.Printf("Logeando acceso a\nidcia: %d\ntipo: %s", idcia, "facialEmbedding")

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetTransaction()
	}()
	defer func() {
		if err != nil {
			t.Rollback()
		}
	}()

	credencial, err := getEmbeddingCredencial(idcia, enbedding, t)

	log.Printf("Similarity: %f", credencial.Similarity)

	if err != nil {
		return nil, err
	}
	if credencial == nil {
		err = errors.New("error.obtencion.credenciales")
		return nil, err
	}
	if !credencial.Activo {
		err = errors.New("error.credencial.inactiva")
		return nil, err
	}
	if credencial.FechaVencimiento != nil && credencial.FechaVencimiento.Before(time.Now()) {
		err = errors.New("error.credencial.vencida")
		return nil, err
	}

	if credencial.Similarity < 0.65 {
		err = errors.New("error.facialEmbedding.umbral.bajo")
		return nil, err
	}

	al := models.VinAccessLog{
		IDCia:         idcia,
		Nropersona:    credencial.Nropersona,
		Tipo:          "facialEmbedding",
		Identificador: fmt.Sprintf("%f-%d-%d", credencial.Similarity, credencial.IDCia, credencial.Nropersona),
		Fecha:         *utils.GetFecha(),
	}

	err = t.Save(&al).Error
	if err != nil {
		return nil, err
	}

	logInf, err := getLogAccessInfo(al.ID, t)
	if err != nil {
		return nil, err
	}

	if tx == nil {
		err = t.Commit().Error
		if err != nil {
			return nil, err
		}
	}

	return logInf, err
}

func getCredencial(idcia int, tipo string, identificador string, tx *gorm.DB) (*models.VinPersonaCredencial, error) {

	var err error

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetConnection()
	}()
	defer func() {
		if err != nil {
			t.Rollback()
		}
	}()

	result := t.Raw(`
		select * from vin_persona_credenciales
		where idcia = @idcia
		and tipo = @tipo
		and identificador = @identificador
		limit 1
	`, map[string]interface{}{
		"idcia":         idcia,
		"tipo":          tipo,
		"identificador": identificador,
	})

	var credencial models.VinPersonaCredencial
	err = result.Scan(&credencial).Error

	if err != nil {
		return nil, err
	}

	return &credencial, err
}

func getEmbeddingCredencial(idcia int, embedding []float32, tx *gorm.DB) (*wrap.EmbeddingMatch, error) {

	var err error

	vec := pgvector.NewVector(embedding)

	var match wrap.EmbeddingMatch

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetConnection()
	}()
	defer func() {
		if err != nil {
			t.Rollback()
		}
	}()

	// var row struct {
	// 	IDcia            int64      `gorm:"column:idcia"`
	// 	NroPersona       int64      `gorm:"column:nropersona"`
	// 	Tipo             string     `gorm:"column:tipo"`
	// 	Activo           bool       `gorm:"column:activo"`
	// 	FechaCreacion    *time.Time `gorm:"column:fecha_creacion"`
	// 	FechaVencimiento *time.Time `gorm:"column:fecha_vencimiento"`
	// 	Similarity       float64    `gorm:"column:similarity"`
	// }

	err = t.Raw(`
		select idcia, nropersona, tipo, activo, fecha_creacion, fecha_vencimiento,
		1 - (embedding <=> @embedding) as similarity
		from vin_persona_credenciales
		where idcia = @idcia
		and tipo = 'facialEmbedding'
		and embedding is not null
		order by embedding <=> @embedding
		limit 1
	`, map[string]interface{}{
		"idcia":     idcia,
		"embedding": vec,
	}).Scan(&match).Error

	if err != nil {
		return nil, err
	}

	return &match, err
}

func getLogAccessInfo(id int, tx *gorm.DB) (*wrap.AccessLogInfo, error) {

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetConnection()
	}()

	result := t.Raw(`
		select cia.nombrecorto as cia_nombrecorto, 
		cia.nombrelargo as cia_nombrelargo, cia.urlimg_1 as cia_urlimg_1,
		p.tipnip, p.codnip, p.nombrecorto, p.nombrecompleto,
		al.tipo, al.fecha
		from vin_access_log al
		inner join vin_persona_credenciales pc
			on pc.idcia = al.idcia
			and pc.nropersona = al.nropersona
			and pc.tipo = al.tipo
		inner join vin_persona vp
			on vp.idcia = pc.idcia
			and vp.nropersona = pc.nropersona
		inner join vin_cia cia
			on cia.id = vp.idcia
		inner join per_persona p
			on p.nropersona = vp.nropersona
		where al.id = @id
	`, map[string]interface{}{
		"id": id,
	})

	var err error
	var logInf wrap.AccessLogInfo

	err = result.Scan(&logInf).Error
	if err != nil {
		return nil, err
	}

	return &logInf, nil
}

func normalizeL2(v []float32) ([]float32, float64, error) {
	var sum float64
	for _, x := range v {
		f := float64(x)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, 0, errors.New("embedding contiene NaN o Inf")
		}
		sum += f * f
	}
	if sum == 0 {
		return nil, 0, errors.New("embedding con norma cero")
	}
	norm := math.Sqrt(sum)
	inv := float32(1.0 / norm)

	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = x * inv
	}
	return out, norm, nil
}

func notificaMQTT(idcia int, al wrap.AccessLogInfo) {
	payload := utils.StructToEscapedString(al)
	if payload == "" {
		return
	}

	mqttPublishURL := os.Getenv("MQTT_URL")
	if mqttPublishURL == "" {
		log.Printf("mqtt api error: MQTT_URL empty")
		return
	}

	topic := fmt.Sprintf("%d/esp32-001/rfid", idcia)

	reqBody := struct {
		Topic   string `json:"topic"`
		Payload string `json:"payload"`
		QoS     int    `json:"qos"`
		Retain  bool   `json:"retain"`
	}{
		Topic:   topic,
		Payload: payload,
		QoS:     1, // TODO: obtener este valor de variables de entorno
		Retain:  false,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		log.Printf("marshal publish request: %v", err)
		return
	}

	req, err := http.NewRequest(http.MethodPost, mqttPublishURL, bytes.NewReader(bodyBytes))
	if err != nil {
		log.Printf("create request: %v", err)
		return
	}

	mqttAPIKey := os.Getenv("MQTT_API_KEY")
	mqttAPISecret := os.Getenv("MQTT_SECRET")

	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(mqttAPIKey, mqttAPISecret)

	resp, err := getMQTTHTTPClient().Do(req)
	if err != nil {
		log.Printf("execute request: %v", err)
		return
	}
	defer resp.Body.Close()

	// Drena el cuerpo para devolver la conexión al pool keep-alive
	if _, err = io.ReadAll(resp.Body); err != nil {
		log.Printf("read response: %v", err)
		return
	}

	log.Printf("mqtt response status: %d", resp.StatusCode)
}

func getMQTTHTTPClient() *http.Client {
	mqttHTTPClientOnce.Do(func() {
		transport := &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 20,
			IdleConnTimeout:     90 * time.Second,
			TLSHandshakeTimeout: 5 * time.Second,
		}
		mqttHTTPClient = &http.Client{
			Timeout:   10 * time.Second,
			Transport: transport,
		}
	})
	return mqttHTTPClient
}
