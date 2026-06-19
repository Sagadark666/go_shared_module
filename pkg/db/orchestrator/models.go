package orchestrator

import "time"

type Natural struct {
	Id_info_natural  int        `json:"id_info_natural"`
	Primer_nombre    string     `json:"primer_nombre"`
	Segundo_nombre   *string    `json:"segundo_nombre,omitempty"`
	Particula        *string    `json:"particula,omitempty"`
	Primer_apellido  string     `json:"primer_apellido"`
	Segundo_apellido *string    `json:"segundo_apellido,omitempty"`
	Fecha_nacimiento *time.Time `json:"fecha_nacimiento,omitempty"`
	Sexo             *int       `json:"sexo,omitempty"`
}

type Registraduria struct {
	Id_registraduria int        `json:"id_registraduria"`
	Resultado        *bool      `json:"resultado,omitempty"`
	Nombre_legal     *string    `json:"nombre_legal,omitempty"`
	Fecha_consulta   *time.Time `json:"fecha_consulta,omitempty"`
	Estado           *int       `json:"estado,omitempty"`
	Fecha_expedicion *time.Time `json:"fecha_expedicion,omitempty"`
}

type Ocupante struct {
	Id_ocupante    int        `json:"id_ocupante"`
	Resultado      *bool      `json:"resultado,omitempty"`
	Tipo           *int       `json:"tipo,omitempty"`
	Expediente     *string    `json:"expediente,omitempty"`
	Fecha_consulta *time.Time `json:"fecha_consulta,omitempty"`
}

type Dian struct {
	Id_dian        int        `json:"id_dian"`
	Resultado      *bool      `json:"resultado,omitempty"`
	Rango          *int       `json:"rango,omitempty"`
	Fecha_consulta *time.Time `json:"fecha_consulta,omitempty"`
}

type Historico struct {
	Id_historico   int        `json:"id_historico"`
	Resultado      *bool      `json:"resultado,omitempty"`
	Area           *float64   `json:"area,omitempty"`
	Uaf            *int       `json:"uaf,omitempty"`
	Fecha_consulta *time.Time `json:"fecha_consulta,omitempty"`
}

type Resultado struct {
	Id_resultado     int       `json:"id_resultado"`
	Consulta_id      int       `json:"consulta_id"`
	Factor           int       `json:"factor"`
	Estado           bool      `json:"estado"`
	Fecha_consulta   time.Time `json:"fecha_consulta"`
	Fecha_expiracion time.Time `json:"fecha_expiracion"`
}

type Telefono struct {
	Id_telefono int `json:"id_telefono"`
	Indicativo  int `json:"indicativo"`
	Numero      int `json:"numero"`
}

type NullTelefono struct {
	Id_telefono *int
	Indicativo  *int
	Numero      *int
}

func (tel *NullTelefono) Telefono() Telefono {
	return Telefono{
		Id_telefono: *tel.Id_telefono,
		Indicativo:  *tel.Indicativo,
		Numero:      *tel.Numero,
	}
}

func (tel *NullTelefono) Valid() bool {
	return tel.Id_telefono != nil
}

type Ubicacion struct {
	Id_ubicacion int        `json:"id_ubicacion"`
	Email        *string    `json:"email,omitempty"`
	Ubicacion    string     `json:"ubicacion"`
	Telefono     []Telefono `json:"telefono,omitempty"`
}

type Requestor struct {
	Id_solicitante int             `json:"id_solicitante"`
	Id_legal       int             `json:"id_legal"`
	Tipo_id        int             `json:"tipo_id"`
	Nombre_legal   string          `json:"nombre_legal"`
	Estado         int             `json:"estado"`
	Priorizado     bool            `json:"priorizado"`
	Autorizacion   bool            `json:"autorizacion"`
	Natural        Natural         `json:"natural"`
	Resultados     []Resultado     `json:"resultados,omitempty"`
	Registraduria  []Registraduria `json:"registraduria,omitempty"`
	Ocupante       []Ocupante      `json:"ocupante,omitempty"`
	Dian           []Dian          `json:"dian,omitempty"`
	Historico      []Historico     `json:"historico,omitempty"`
	Ubicacion      Ubicacion       `json:"ubicacion"`
}

type RequestRequestor struct {
	Solicitud_id     int       `json:"solicitud_id"`
	Solicitante_id   int       `json:"solicitante_id"`
	Tipo_solicitante int       `json:"tipo_solicitante"`
	Requestor        Requestor `json:"requestor"`
}

type Accesory struct {
	Id_dato_especifico int    `json:"id_dato_especifico"`
	Llave              int    `json:"llave"`
	Catalogo           int    `json:"catalogo"`
	Catalogo_id        int    `json:"catalogo_id"`
	Valor              string `json:"valor"`
}

type Record struct {
	// SOLICITUD.expediente
	Id_expediente    int     `json:"id_expediente"`
	Expediente_orfeo *string `json:"expediente_orfeo,omitempty"`
	Expediente_sit   *int    `json:"expediente_sit,omitempty"`
}

type Tracker struct {
	// ORFEO.radicados
	Id_radicado    int
	Expediente_id  int
	Tipo           int
	Radicado       *int
	Fecha_creacion *time.Time
}

type Request struct {
	Id_solicitud      int                `json:"id_solicitud"`
	Etapa             int                `json:"etapa"`
	Fuente            int                `json:"fuente"`
	Proceso           int                `json:"proceso"`
	Conjunta          *bool              `json:"conjunta,omitempty"`
	Documentar        bool               `json:"documentar"`
	Priorizado        bool               `json:"priorizado"`
	Created_at        *time.Time         `json:"created_at,omitempty"`
	Updated_at        *time.Time         `json:"updated_at,omitempty"`
	Record            Record             `json:"record"`
	RequestRequestors []RequestRequestor `json:"request_requestors,omitempty"`
	Accesory          []Accesory         `json:"accesory,omitempty"`
}
