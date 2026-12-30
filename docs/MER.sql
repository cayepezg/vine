drop table if exists vin_access_log;
drop table if exists vin_persona_credenciales;
drop table if exists vin_persona;
drop table if exists vin_tipo_persona;
drop table if exists vin_cia;

drop table if exists per_persona_telefono;
drop table if exists per_persona;
drop table if exists per_tipnip;
drop table if exists per_personatipo;
drop table if exists per_sexo;
drop table if exists per_estadocivil;

create extension if not exists vector;

create table if not exists per_personatipo(
	pertipocod		character varying(8) not null primary key,
	nombre			character varying(128) not null,
	descripcion		character varying(256),
	autonumerico	boolean not null default false,
	proximonumero	integer default 0
);

insert into per_personatipo (pertipocod, nombre, descripcion, autonumerico, proximonumero)
	values ('N', 'Natural', 'Persona Natural', false, 0),
		   ('J', 'Jurídica', 'Persona Jurídica', false, 0),
		   ('A', 'Autogenerado', 'Tipnip Autogenerado', false, 0);

create table if not exists per_tipnip(
	tipnip			character varying(8) not null primary key,
	pertipocod		character varying(8) not null,
	nombre			character varying(64) not null,
	descripcion		character varying(256),
	constraint fk_pertipnip_pertipo foreign key(pertipocod)
		references per_personatipo(pertipocod) 
		on update restrict on delete restrict
);

insert into per_tipnip(tipnip, pertipocod, nombre, descripcion)
	values('V', 'N', 'Venezolano', 'VENEZOLANO'),
		  ('E', 'N', 'Extrajero', 'EXTRANJERO'),
		  ('P', 'N', 'Pasaporte', 'PASAPORTE'),
		  ('J', 'J', 'Jurídico', 'JURÍDICO'),
		  ('A', 'A', 'S/C', 'Sin cédula');

create table if not exists per_sexo(
	sexocod			character varying(8) not null primary key,
	nombre			character varying(128) not null,
	descripcion		character varying(256)
);

insert into per_sexo(sexocod, nombre) values
	('M', 'Hombre'),
	('F', 'Mujer'),
	('O', 'Otro');
	
create table if not exists per_estadocivil(
	estadocivilcod	character varying(8) not null primary key,
	nombre			character varying(128) not null,
	descripcion		character varying(256)
);

insert into per_estadocivil(estadocivilcod, nombre) values
	('S', 'Soltero/a'),
	('C', 'Casado/a'),
	('D', 'Divorciado/a'),
	('V', 'Viudo/a'),
	('O', 'Otro');

create table if not exists per_persona(
	nropersona		serial primary key,
	tipnip			character varying(8) not null,
	codnip			character varying(64) not null,
	nombreprimero	character varying(256) not null,
	nombresegundo	character varying(256),
	apellidoprimero	character varying(256) not null,
	apellidosegundo	character varying(256),
	nombrecompleto	character varying(256) not null,
	nombrecorto		character varying(256) not null,
	sexocod			character varying(8) not null default 'O',
	estadocivilcod	character varying(8),
	fechanacimiento	character varying(10),
	email_1			character varying(256),
	constraint fk_persona_tipnip foreign key(tipnip)
		references per_tipnip(tipnip) 
		on update restrict on delete restrict,
	constraint fk_persona_sex foreign key(sexocod)
		references per_sexo(sexocod) 
		on update restrict on delete restrict,
	constraint fk_persona_edocivil foreign key(estadocivilcod)
		references per_estadocivil(estadocivilcod) 
		on update restrict on delete restrict
);

create table if not exists per_persona_telefono(
	nropersona		integer not null,
	telefono		character varying(64) not null,
	tipo			character varying(8) not null,
	paiscod			character varying(8) not null,
	areacod			character varying(8) not null,
	numero			character varying(48) not null,
	constraint pk_personatelefono primary key(nropersona, telefono),
	constraint fk_personatlf_per foreign key (nropersona)
		references per_persona(nropersona)
		on update restrict on delete restrict
);

create table if not exists vin_cia(
	id				serial not null primary key,
	nropersona		integer not null,
	nombrecorto		character varying(256) not null,
	nombrelargo		character varying(256) not null,
	urlimg_1		text,
	urlimg_2		text,
	urlimg_3		text,
	util_1			text,
	util_2			text,
	util_3			text,
	util_4			text,
	constraint fk_cia_per foreign key(nropersona)
	references per_persona(nropersona) 
		on update restrict 
		on delete restrict
);

create table if not exists vin_tipo_persona(
	tipopersona		character varying(64) not null primary key,
	nombre			character varying(256) not null,
	descripcion 	character varying(256)
);

insert into vin_tipo_persona (tipopersona, nombre, descripcion)
	values ('AL', 'Alumno', 'ALUMNO'),
		   ('PRF', 'Profesor', 'PROFESOR'),
		   ('COOR', 'Coordinador', 'COORDINADOR'),
		   ('AS', 'Asesor', 'ASESOR');

create table if not exists vin_persona(
	idcia			integer not null,
	nropersona		integer not null,
	tipopersona		character varying(64),
	fecha_inicio	character varying(10),
	url_inf			text, -- URL
	uuid			text,
	constraint pk_vinpersona primary key (idcia, nropersona),
	constraint fk_vinper_tipopersona foreign key (tipopersona)
		references vin_tipo_persona(tipopersona)
		on update restrict on delete restrict
);

create table if not exists vin_persona_credenciales(
	idcia				integer not null,
	nropersona			integer not null,
	tipo				character varying(20) not null,  	-- 'rfid', 'qr', 'huella', 'llavero'
    identificador 		text not null,          			-- UID de la tarjeta, hash del QR, template de huella
	embedding 			vector(512),
    activo				boolean not null default true,
	fecha_creacion		timestamp with time zone default now(),
	fecha_vencimiento	timestamp with time zone,
	constraint pk_vinpersona_cred primary key (idcia, nropersona, tipo),
	constraint fk_vinpecredr_persona foreign key (idcia, nropersona)
		references vin_persona(idcia, nropersona)
		on update restrict on delete restrict
);

create table vin_access_log(
	id				serial not null primary key,
	idcia			integer not null,
	nropersona		integer not null,
	tipo			character varying(20) not null,
	identificador 	text not null,
	fecha			timestamp with time zone default now(),
	constraint fk_vinlog_creds foreign key(idcia, nropersona, tipo)
		references vin_persona_credenciales (idcia, nropersona, tipo)
		on update restrict on delete restrict
);


/**
a la tabla vin_persona_credenciales hay que crearle un índice único por idcia, nropersona, tipo e identificador
y un índice alterno por por idcia, tipo e identificador
-- select * from per_estadocivil;
*/