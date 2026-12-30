package models

import (
	"time"

	"github.com/pgvector/pgvector-go"
)

// PerPersonaTipo representa los tipos de persona (Natural, Jurídica, Autogenerado) y controla la numeración automática.
type PerPersonaTipo struct {
	Pertipocod    string  `json:"pertipocod" gorm:"column:pertipocod;primaryKey;type:varchar(8);not null"`
	Nombre        string  `json:"nombre" gorm:"column:nombre;type:varchar(128);not null"`
	Descripcion   *string `json:"descripcion,omitempty" gorm:"column:descripcion;type:varchar(256)"`
	Autonumerico  bool    `json:"autonumerico" gorm:"column:autonumerico;type:boolean;not null;default:false"`
	Proximonumero *int    `json:"proximonumero,omitempty" gorm:"column:proximonumero;type:integer;default:0"`
}

func (PerPersonaTipo) TableName() string { return "per_personatipo" }

// PerTipNip representa los tipos de documento de identidad (V, E, J, A) asociados a un tipo de persona.
type PerTipNip struct {
	Tipnip      string  `json:"tipnip" gorm:"column:tipnip;primaryKey;type:varchar(8);not null"`
	Pertipocod  string  `json:"pertipocod" gorm:"column:pertipocod;type:varchar(8);not null"`
	Nombre      string  `json:"nombre" gorm:"column:nombre;type:varchar(64);not null"`
	Descripcion *string `json:"descripcion,omitempty" gorm:"column:descripcion;type:varchar(256)"`
}

func (PerTipNip) TableName() string { return "per_tipnip" }

// PerSexo representa el catálogo de sexos de las personas.
type PerSexo struct {
	Sexocod     string  `json:"sexocod" gorm:"column:sexocod;primaryKey;type:varchar(8);not null"`
	Nombre      string  `json:"nombre" gorm:"column:nombre;type:varchar(128);not null"`
	Descripcion *string `json:"descripcion,omitempty" gorm:"column:descripcion;type:varchar(256)"`
}

func (PerSexo) TableName() string { return "per_sexo" }

// PerEstadoCivil representa el catálogo de estados civiles de las personas.
type PerEstadoCivil struct {
	Estadocivilcod string  `json:"estadocivilcod" gorm:"column:estadocivilcod;primaryKey;type:varchar(8);not null"`
	Nombre         string  `json:"nombre" gorm:"column:nombre;type:varchar(128);not null"`
	Descripcion    *string `json:"descripcion,omitempty" gorm:"column:descripcion;type:varchar(256)"`
}

func (PerEstadoCivil) TableName() string { return "per_estadocivil" }

// PerPersona representa los datos maestros de una persona física o jurídica.
type PerPersona struct {
	Nropersona      int     `json:"nropersona" gorm:"column:nropersona;primaryKey;autoIncrement"`
	Tipnip          string  `json:"tipnip" gorm:"column:tipnip;type:varchar(8);not null"`
	Codnip          string  `json:"codnip" gorm:"column:codnip;type:varchar(64);not null"`
	Nombreprimero   string  `json:"nombreprimero" gorm:"column:nombreprimero;type:varchar(256);not null"`
	Nombresegundo   *string `json:"nombresegundo,omitempty" gorm:"column:nombresegundo;type:varchar(256)"`
	Apellidoprimero string  `json:"apellidoprimero" gorm:"column:apellidoprimero;type:varchar(256);not null"`
	Apellidosegundo *string `json:"apellidosegundo,omitempty" gorm:"column:apellidosegundo;type:varchar(256)"`
	Nombrecompleto  string  `json:"nombrecompleto" gorm:"column:nombrecompleto;type:varchar(256);not null"`
	Nombrecorto     string  `json:"nombrecorto" gorm:"column:nombrecorto;type:varchar(256);not null"`
	Sexocod         *string `json:"sexocod" gorm:"column:sexocod;type:varchar(8);not null;default:'O'"`
	Estadocivilcod  *string `json:"estadocivilcod,omitempty" gorm:"column:estadocivilcod;type:varchar(8)"`
	Fechanacimiento *string `json:"fechanacimiento,omitempty" gorm:"column:fechanacimiento;type:varchar(10)"`
	Email1          *string `json:"email_1,omitempty" gorm:"column:email_1;type:varchar(256)"`
}

func (PerPersona) TableName() string { return "per_persona" }

type PerPersonaTefono struct {
	Nropersona int    `json:"nropersona" gorm:"column:nropersona;primaryKey;type:integer;not null"`
	Telefono   string `json:"telefono" gorm:"column:telefono;primaryKey;type:text;not null"` // Paiscod + Areacod + Numero
	Tipo       string `json:"tipo" gorm:"column:tipo;type:text;not null"`                    // P: Principal, M: Movil, O: Otro
	Paiscod    string `json:"paiscod" gorm:"column:paiscod;type:text;not null"`
	Areacod    string `json:"areacod" gorm:"column:areacod;type:text;not null"`
	Numero     string `json:"numero" gorm:"column:numero;type:text;not null"`
}

func (PerPersonaTefono) TableName() string { return "per_persona_telefono" }

// VinCia representa la empresa o compañía asociada a una persona (propietaria/representante).
type VinCia struct {
	ID          int     `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	Nropersona  int     `json:"nropersona" gorm:"column:nropersona;type:integer;not null"`
	Nombrecorto string  `json:"nombrecorto" gorm:"column:nombrecorto;type:varchar(256);not null"`
	Nombrelargo string  `json:"nombrelargo" gorm:"column:nombrelargo;type:varchar(256);not null"`
	Urlimg1     *string `json:"urlimg_1,omitempty" gorm:"column:urlimg_1;type:text"`
	Urlimg2     *string `json:"urlimg_2,omitempty" gorm:"column:urlimg_2;type:text"`
	Urlimg3     *string `json:"urlimg_3,omitempty" gorm:"column:urlimg_3;type:text"`
	Util1       *string `json:"util_1,omitempty" gorm:"column:util_1;type:text"`
	Util2       *string `json:"util_2,omitempty" gorm:"column:util_2;type:text"`
	Util3       *string `json:"util_3,omitempty" gorm:"column:util_3;type:text"`
	Util4       *string `json:"util_4,omitempty" gorm:"column:util_4;type:text"`
}

func (VinCia) TableName() string { return "vin_cia" }

// VinTipoPersona representa el catálogo de roles o tipos de persona dentro de la compañía (Alumno, Profesor, etc.).
type VinTipoPersona struct {
	Tipopersona string  `json:"tipopersona" gorm:"column:tipopersona;primaryKey;type:varchar(64);not null"`
	Nombre      string  `json:"nombre" gorm:"column:nombre;type:varchar(256);not null"`
	Descripcion *string `json:"descripcion,omitempty" gorm:"column:descripcion;type:varchar(256)"`
}

func (VinTipoPersona) TableName() string { return "vin_tipo_persona" }

// VinPersona representa la vinculación de una persona con una compañía, indicando su rol, fecha de inicio y datos adicionales.
type VinPersona struct {
	IDCia       int     `json:"idcia" gorm:"column:idcia;primaryKey;type:integer;not null"`
	Nropersona  int     `json:"nropersona" gorm:"column:nropersona;primaryKey;type:integer;not null"`
	Tipopersona *string `json:"tipopersona,omitempty" gorm:"column:tipopersona;type:varchar(64)"`
	FechaInicio *string `json:"fecha_inicio,omitempty" gorm:"column:fecha_inicio;type:varchar(10)"`
	URLInf      *string `json:"url_inf,omitempty" gorm:"column:url_inf;type:text"`
	UUID        *string `json:"uuid,omitempty" gorm:"column:uuid;type:text"`
}

func (VinPersona) TableName() string { return "vin_persona" }

// VinPersonaCredencial representa los mecanismos de autenticación asociados a una persona dentro de una compañía (RFID, QR, huella, llavero).
type VinPersonaCredencial struct {
	IDCia            int              `json:"idcia" gorm:"column:idcia;primaryKey;type:integer;not null"`
	Nropersona       int              `json:"nropersona" gorm:"column:nropersona;primaryKey;type:integer;not null"`
	Tipo             string           `json:"tipo" gorm:"column:tipo;primaryKey;type:varchar(20);not null"`
	Identificador    string           `json:"identificador" gorm:"column:identificador;type:text;not null"`
	Embedding        *pgvector.Vector `json:"embedding,omitempty" gorm:"column:embedding;type:vector(512)"`
	Activo           bool             `json:"activo" gorm:"column:activo;type:boolean;not null;default:true"`
	FechaCreacion    *time.Time       `json:"fecha_creacion,omitempty" gorm:"column:fecha_creacion;type:timestamptz;default:now()"`
	FechaVencimiento *time.Time       `json:"fecha_vencimiento,omitempty" gorm:"column:fecha_vencimiento;type:timestamptz"`
}

func (VinPersonaCredencial) TableName() string { return "vin_persona_credenciales" }

// VinAccessLog representa el registro histórico de cada acceso validado mediante una credencial.
type VinAccessLog struct {
	ID            int       `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	IDCia         int       `json:"idcia" gorm:"column:idcia;type:integer;not null"`
	Nropersona    int       `json:"nropersona" gorm:"column:nropersona;type:integer;not null"`
	Tipo          string    `json:"tipo" gorm:"column:tipo;type:varchar(20);not null"`
	Identificador string    `json:"identificador" gorm:"column:identificador;type:text;not null"`
	Fecha         time.Time `json:"fecha" gorm:"column:fecha;type:timestamptz;default:now()"`
}

func (VinAccessLog) TableName() string { return "vin_access_log" }
