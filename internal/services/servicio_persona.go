package services

import (
	models "cy/vine/internal/model"
	"cy/vine/internal/wrap"
	"cy/vine/pkg/connection"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

func CreatePersona(per *models.PerPersona, tx *gorm.DB) error {
	var err error

	if per.Nombreprimero == "" || per.Apellidoprimero == "" {
		err = errors.New("error.campos.requeridos")
	}

	if per.Nombrecorto == "" {
		per.Nombrecorto = fmt.Sprintf("%s, %s", per.Apellidoprimero, per.Nombreprimero)
	}

	if per.Nombrecompleto == "" {
		per.Nombrecompleto = fmt.Sprintf("%s%s, %s%s",
			per.Apellidoprimero,
			func() string {
				if per.Apellidosegundo != nil && *per.Apellidosegundo != "" {
					return fmt.Sprintf(" %s", *per.Apellidosegundo)
				}
				return ""
			}(),
			per.Nombreprimero,
			func() string {
				if per.Nombresegundo != nil && *per.Nombresegundo != "" {
					return fmt.Sprintf(" %s", *per.Nombresegundo)
				}
				return ""
			}())
	}

	per.Estadocivilcod = func() *string {
		if per.Estadocivilcod != nil {
			return per.Estadocivilcod
		}
		ec := "O"
		return &ec
	}()

	per.Sexocod = func() *string {
		if per.Estadocivilcod != nil {
			return per.Sexocod
		}
		s := "O"
		return &s
	}()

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

	if per.Codnip == "" {
		if per.Tipnip == "" {
			per.Tipnip = "A"
		}
		pt, err := GetPersonaTipo(per.Tipnip, t)
		if err != nil {
			return err
		}

		if !pt.Autonumerico {
			err = errors.New("error.tipnip_codnip.invalido")
			return err
		}

		proxCodnip, err := GetProximoPersonaTipo(pt.Pertipocod, t)
		if err != nil {
			return err
		}
		per.Codnip = fmt.Sprintf("%s", *proxCodnip)
	}

	err = t.Save(per).Error

	if err != nil {
		return err
	}
	if tx == nil {
		err = t.Commit().Error
	}

	return err
}

func GetPersonaTipo(tipnip string, tx *gorm.DB) (models.PerPersonaTipo, error) {

	var persTipo models.PerPersonaTipo
	var err error

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetConnection()
	}()

	result := t.Raw(`
		select pt.* from per_tipnip tn
		inner join per_personatipo pt
			on pt.pertipocod = tn.pertipocod
		where tn.tipnip = @tipnip
	`, map[string]interface{}{
		"tipnip": tipnip,
	})

	err = result.Scan(&persTipo).Error

	return persTipo, err
}

func GetProximoPersonaTipo(pertipocod string, tx *gorm.DB) (*int, error) {

	var err error

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetTransaction()
	}()

	result := t.Exec(`
		update per_personatipo set proximonumero = (proximonumero + 1)
		where pertipocod = @pertipocod
		and autonumerico
		returning proximonumero
	`, map[string]interface{}{
		"pertipocod": pertipocod,
	})

	var proximo *int
	err = result.Scan(&proximo).Error
	if err != nil {
		return nil, err
	}

	if proximo == nil {
		err = errors.New("error.tipopersona.invalido")
		return nil, err
	}

	if result.RowsAffected < 1 {
		err = errors.New("error.tipopersona.invalido")
		return nil, err
	}

	return proximo, nil
}

func GetPersona(per *models.PerPersona, tx *gorm.DB) (*wrap.PersonaWrap, error) {
	var err error

	if per.Nropersona == 0 && (per.Tipnip == "" || per.Codnip == "") {
		err = errors.New("error.parametros_busqueda.invalidos")
		return nil, err
	}

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetConnection()
	}()

	if per.Nropersona != 0 {
		err = t.First(&per).Error
		if err != nil {
			if strings.Contains(err.Error(), "record not found") {
				err = errors.New("404")
			}
			return nil, err
		}

		wrap := getPersonaWrapFromModel(*per)
		return &wrap, nil
	}

	var resultStr string
	err = t.Raw(
		`
			select to_json(t) from (
				select p.*, t.telefonos
				from per_persona p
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
					where t.nropersona = p.nropersona
				) t on true
				where p.tipnip = @tipnip
				and p.codnip = @codnip ) as t
		`, map[string]interface{}{
			"tipnip": per.Tipnip,
			"codnip": per.Codnip,
		}).Scan(&resultStr).Error

	if err != nil {
		return nil, err
	}

	if resultStr == "" {
		err = errors.New("404")
		return nil, err
	}

	var pw wrap.PersonaWrap
	err = json.Unmarshal([]byte(resultStr), &pw)

	return &pw, err
}

func GetPersonaWrap(idcia, nropersona int, tx *gorm.DB) (*wrap.VinPersonaWrap, error) {
	var err error

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetConnection()
	}()

	var resultStr string
	err = t.Raw(
		`
			select to_json(t) from (
				select p.nropersona, p.tipnip, p.codnip, p.nombreprimero, 
				p.nombresegundo, p.apellidoprimero, p.apellidosegundo, 
				p.nombrecompleto, p.nombrecorto, p.sexocod, p.estadocivilcod,
				p.fechanacimiento, p.email_1, pw.idcia, pw.tipopersona,
				pw.fecha_inicio, pw.url_inf, pw.uuid, t.telefonos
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
						where t.nropersona = pw.nropersona
					) t on true
				where pw.idcia = @idcia
				and pw.nropersona = @nropersona) as t
		`, map[string]interface{}{
			"idcia":      idcia,
			"nropersona": nropersona,
		}).Scan(&resultStr).Error

	if err != nil {
		return nil, err
	}

	if resultStr == "" {
		err = errors.New("404")
		return nil, err
	}

	var vinPerWrap wrap.VinPersonaWrap
	err = json.Unmarshal([]byte(resultStr), &vinPerWrap)

	return &vinPerWrap, err
}

func getPersonaWrapFromModel(per models.PerPersona) wrap.PersonaWrap {
	return wrap.PersonaWrap{
		Nropersona:      &per.Nropersona,
		Tipnip:          &per.Tipnip,
		Codnip:          &per.Codnip,
		Nombreprimero:   &per.Nombreprimero,
		Nombresegundo:   per.Nombresegundo,
		Apellidoprimero: &per.Apellidoprimero,
		Apellidosegundo: per.Apellidosegundo,
		Nombrecompleto:  &per.Nombrecompleto,
		Nombrecorto:     &per.Nombrecorto,
		Sexocod:         per.Sexocod,
		Estadocivilcod:  per.Estadocivilcod,
		Fechanacimiento: per.Fechanacimiento,
		Email1:          per.Email1,
	}
}

func AddPerTlf(tlf *models.PerPersonaTefono, tx *gorm.DB) error {
	var err error

	if tlf == nil {
		err = errors.New("400")
		return err
	}

	if tlf.Nropersona < 1 {
		err = errors.New("error.nropersona.invalida")
		return err
	}

	if tlf.Tipo == "" {
		err = errors.New("error.tipo.invalido")
		return err
	}

	if tlf.Areacod == "" {
		err = errors.New("error.areacod.invalido")
		return err
	}

	if tlf.Paiscod == "" {
		err = errors.New("error.pais.invalido")
		return err
	}

	if tlf.Numero == "" {
		err = errors.New("error.numero.invalido")
		return err
	}

	tlf.Telefono = fmt.Sprintf("%s%s%s", tlf.Paiscod, tlf.Areacod, tlf.Numero)

	t := func() *gorm.DB {
		if tx != nil {
			return tx
		}
		return connection.GetConnection()
	}()
	defer func() {
		if tx == nil && err != nil {
			t.Rollback()
		}
	}()

	err = t.Save(tlf).Error
	if err != nil {
		return err
	}

	if tx == nil {
		err = t.Commit().Error
	}

	return err
}

func AddVinPerTlf(idcia int, nropersona int, tlfs *[]wrap.PersonaTefonoWrap, tx *gorm.DB) (*wrap.VinPersonaWrap, error) {
	var err error

	if idcia < 1 {
		err = errors.New("error.idcia.invalido")
		return nil, err
	}

	if tlfs == nil || len(*tlfs) < 1 {
		err = errors.New("error.telefonos.invalido")
		return nil, err
	}

	if tlfs == nil || len(*tlfs) > 3 {
		err = errors.New("error.maximo_telefonos.superado")
		return nil, err
	}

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

	for _, tel := range *tlfs {
		telefono := &models.PerPersonaTefono{
			Nropersona: nropersona,
			Tipo:       tel.Tipo,
			Paiscod:    tel.Paiscod,
			Areacod:    tel.Areacod,
			Numero:     tel.Numero,
		}
		err = AddPerTlf(telefono, t)
		if err != nil {
			return nil, err
		}
	}

	vinPerWrap, err := GetPersonaWrap(idcia, nropersona, t)

	if err != nil {
		return nil, err
	}

	if tx == nil {
		err = t.Commit().Error
	}

	return vinPerWrap, err
}

func DelVinPerTlf(nropersona int, telefono string, tx *gorm.DB) error {
	var err error

	if nropersona < 1 {
		err = errors.New("error.nropersona.invalido")
		return err
	}

	if telefono == "" {
		err = errors.New("error.telefono.invalido")
		return err
	}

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

	err = t.Delete(&models.PerPersonaTefono{
		Nropersona: nropersona,
		Telefono:   telefono,
	}).Error

	if err != nil {
		return err
	}

	if tx == nil {
		err = t.Commit().Error
	}

	return err
}
