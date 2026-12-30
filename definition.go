package clinical_encounter

import (
	"webtyp.com/input"
	"webtyp.com/model"
)

var MedicalHistoryModel = model.Definition{
	Name:          "medical_history",
	Allow:         model.Create | model.Read | model.Update,
	Rules:         model.Rules{Create: model.AddMyBusinessRule, Read: model.AddMyBusinessRule, Update: model.AddMyBusinessRule},
	KeepVersions:  model.Years(15), // historia clínica: 15 años (ley 20.584, DS 41)
	ExternalCalls: []model.ExternalCallDefinition{{Name: "DeductSupplies", Mode: model.RetryInBackground, MaxAttempts: 3}},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "patient_id", Type: model.Text(), NotNull: true}, // la pantalla la llena con el paciente elegido
		{Name: "doctor_id", Type: model.Text(), NotNull: true},  // el profesional que atiende: quien abre la ficha
		{Name: "reservation_id", Type: model.Text()},
		{Name: "service_id", Type: model.Text()},
		// form_kind es el formulario de esta ficha (Form* de const.go): lo fija el servidor al crearla, desde
		// service_form y el servicio reservado; nunca lo elige el doctor.
		{Name: "form_kind", Type: model.Text(), ServerOnly: true},
		{Name: "status", Type: model.Text(), NotNull: true}, // avance de la atención (const.go): lo mueve el sistema, nunca el doctor
		{Name: "attention_at", Type: model.UnixTime(), OmitEmpty: true, ServerOnly: true, Item: model.ItemBadge},
		{Name: "attention_date", Type: model.Text(), ServerOnly: true}, // el día de la atención en la zona de la clínica (AAAA-MM-DD), para el informe
		{Name: "reason", Type: input.Textarea(), DB: &model.FieldDB{EncryptedOnDevice: true}, NotNull: true, Item: model.ItemLabel},
		{Name: "diagnostic", Type: input.Textarea(), DB: &model.FieldDB{EncryptedOnDevice: true}},
		// prescription sigue a la vista cuando el informe reemplaza los campos de la ficha (panendoscopía): la receta
		// se escribe en un solo lugar en toda atención (D29, D35).
		{Name: "prescription", Type: input.Textarea(), DB: &model.FieldDB{EncryptedOnDevice: true}, KeptBesideChild: true},
		{Name: "cie10_code", Type: model.Text(), DB: &model.FieldDB{EncryptedOnDevice: true}}, // oculto: se pedirá solo cuando exista la licencia médica electrónica (FICHA, nota CIE-10)
		{Name: "started_at", Type: model.NanoTime()},
		{Name: "finished_at", Type: model.NanoTime()},
		{Name: "patient_name_snapshot", Type: model.Text(), Label: "patient name", NotNull: true},
		{Name: "patient_rut_snapshot", Type: model.Text()},
		{Name: "patient_age_snapshot", Type: model.Int(), Label: "patient age"}, // años cumplidos el día de la atención (va en el informe); 0 si no se sabe
		{Name: "doctor_name_snapshot", Type: model.Text(), Label: "doctor name", NotNull: true, Item: model.ItemDescription},
		{Name: "doctor_specialty_snapshot", Type: model.Text(), Label: "doctor specialty"},
		{Name: "attachment_count", Type: model.Int(), ServerOnly: true, Item: model.ItemFiles}, // cuántos adjuntos tiene: la lista muestra el clip con el número (D14)
		{Name: "attachment_seq", Type: model.Int(), ServerOnly: true},                          // el último número de adjunto dado; nunca se reutiliza (D33)
		{Name: "updated_at", Type: model.NanoTime(), NotNull: true, ServerOnly: true},
	},
}

var CreateVisitArgsModel = model.Definition{
	Name: "create_visit_args",
	Wire: true,
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, NotNull: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "patient_id", Type: input.Text(), NotNull: true},
		{Name: "doctor_id", Type: input.Text(), NotNull: true},
		{Name: "attention_at", Type: input.Number(), NotNull: true},
		{Name: "reason", Type: input.Text(), NotNull: true},
		{Name: "patient_name_snapshot", Type: input.Text(), Label: "patient name", NotNull: true},
		{Name: "patient_rut_snapshot", Type: input.Text()}, // vacío si el paciente no tiene documento
		{Name: "doctor_name_snapshot", Type: input.Text(), Label: "doctor name", NotNull: true},
		{Name: "reservation_id", Type: input.Text()},
		{Name: "service_id", Type: input.Text()},
		{Name: "diagnostic", Type: input.Textarea()},
		{Name: "prescription", Type: input.Textarea()},
		{Name: "doctor_specialty_snapshot", Type: input.Text(), Label: "doctor specialty"},
	},
}

var MyAgendaArgsModel = model.Definition{
	Name: "my_agenda_args",
	Wire: true,
	Fields: model.Fields{
		{Name: "user_id", Type: model.Text()},
		{Name: "date", Type: model.Text()},
	},
}

var AgendaEntryModel = model.Definition{
	Name: "agenda_entry",
	Fields: model.Fields{
		{Name: "patient_id", Type: model.Text()},
		{Name: "patient_name", Type: model.Text()},
		{Name: "patient_document", Type: model.Text()},
		{Name: "time_label", Type: model.Text()},
		{Name: "reservation_id", Type: model.Text()},
		{Name: "service_id", Type: model.Text()},
		{Name: "service_name", Type: model.Text()},
		{Name: "patient_age", Type: model.Int()},         // años cumplidos; 0 si no hay fecha de nacimiento
		{Name: "reservation_status", Type: model.Text()}, // uno de los Reservation* de const.go
		{Name: "form_kind", Type: model.Text()},          // el formulario que abre la reserva (Form* de const.go)
	},
}

var MyAgendaResultModel = model.Definition{
	Name:  "my_agenda_result",
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "date", Type: model.Text(), OmitEmpty: true}, // filter
		// Resultado: OmitEmpty para que el filtro (solo date) viaje en la query de un GET sin campos vacíos ni un array.
		{Name: "staff_id", Type: model.Text(), OmitEmpty: true},
		{Name: "doctor_name", Type: model.Text(), OmitEmpty: true},
		{Name: "doctor_specialty", Type: model.Text(), OmitEmpty: true},
		{Name: "entries", Type: model.StructSlice(&AgendaEntryModel), OmitEmpty: true},
	},
}

const (
	ErrNotFound    model.NotFound = "this visit does not exist"
	ErrMissingArgs model.Invalid  = "missing required arguments"
	ErrImportDate  model.Invalid  = "an imported visit needs the date it happened"
	ErrIdTaken     model.Conflict = "visit id already used by another patient"
	// ErrAttachmentIdTaken: un adjunto importado no cambia de ficha; importar de nuevo el mismo id con otra ficha es
	// un error del importador, nunca una corrección.
	ErrAttachmentIdTaken model.Conflict = "attachment id already used by another visit"
)

var EncounterSupplyModel = model.Definition{
	Name:          "encounter_supply",
	Allow:         model.Create | model.Read | model.Update | model.Delete,
	Rules:         model.Rules{Create: model.AddMyBusinessRule, Read: model.HaveNoBusinessRule, Update: model.AddMyBusinessRule, Delete: model.AddMyBusinessRule},
	ExternalCalls: []model.ExternalCallDefinition{{Name: "Deduct", Mode: model.RetryInBackground, MaxAttempts: 3}},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "encounter_id", Type: model.Text(), Ref: &MedicalHistoryModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true},
		{Name: "item_id", Type: model.Text(), NotNull: true},
		{Name: "quantity", Type: input.Decimal(), Label: "Quantity", NotNull: true},
		{Name: "billable", Type: input.Checkbox(), Label: "Billable"},
		{Name: "from_recipe", Type: model.Bool()},
		{Name: "status", Type: model.Text(), NotNull: true},
		{Name: "room_id", Type: model.Text(), ServerOnly: true},
		{Name: "cost", Type: model.Int(), ServerOnly: true},
		{Name: "failure", Type: model.Text(), ServerOnly: true},
		{Name: "deducted_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
		{Name: "updated_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

var UpsertSupplyUseArgsModel = model.Definition{
	Name: "upsert_supply_use_args",
	Wire: true,
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "encounter_id", Type: model.Text()},
		{Name: "id", Type: model.Text()},
		{Name: "item_id", Type: model.Text()},
		{Name: "quantity", Type: model.Float()},
		{Name: "billable", Type: model.Bool()},
	},
}

var RecentPatientsModel = model.Definition{
	Name:  "recent_patients",
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "limit", Type: model.Int(), OmitEmpty: true}, // filter field
	},
}

// AttachmentModel es un adjunto de la ficha: una foto tomada o un archivo subido (foto o PDF, hasta 10 MB), una fila
// por archivo (ARCHITECTURE D46). crud guarda los bytes en el almacén de archivos de la app y deja aquí su clave, su tipo leído de
// los bytes y su tamaño.
//
// Ejemplo: &Attachment{MedicalHistoryId: "ficha-1"} y el archivo como cuerpo de la operación create.
var AttachmentModel = model.Definition{
	Name:  "attachment",
	Allow: model.Create | model.Read | model.Delete,
	Rules: model.Rules{Create: model.AddMyBusinessRule, Read: model.AddMyBusinessRule, Delete: model.AddMyBusinessRule},
	// El doctor quita con ✕ un adjunto de su atención; la regla Delete dice cuándo (ficha abierta y paciente de su
	// agenda de hoy): otro día ya no.
	StaffAlsoDeletes: true,
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "medical_history_id", Type: model.Text(), Ref: &MedicalHistoryModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true, ShownInParentForm: true},
		{Name: "file", Type: input.ScanFile(25 << 20).KeepsFullQuality(), Label: "Attachments", Item: model.ItemLabel},
		{Name: "file_type", Type: model.Text(), ServerOnly: true},
		{Name: "file_size", Type: model.Int(), ServerOnly: true},
		{Name: "number", Type: model.Int(), ServerOnly: true, Item: model.ItemBadge}, // 1, 2, 3… dentro de su ficha: el «nombre» que ve la persona (D33)
		{Name: "created_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

// AddendumModel es una adenda de una ficha completada (D28): lo que el profesional agrega después de cerrar la
// atención. Solo se crea (nunca se corrige ni se borra), solo con la ficha completada y solo por su profesional; se ve
// bajo la ficha en el orden en que se escribió.
//
// Ejemplo: &Addendum{MedicalHistoryId: "ficha-1", Text: "Resultado de la biopsia: negativo"}
var AddendumModel = model.Definition{
	Name:         "addendum",
	Allow:        model.Create | model.Read,
	Rules:        model.Rules{Create: model.AddMyBusinessRule, Read: model.AddMyBusinessRule},
	KeepVersions: model.Years(15), // historia clínica: 15 años (ley 20.584, DS 41)
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "medical_history_id", Type: model.Text(), Ref: &MedicalHistoryModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true, ShownInParentForm: true},
		{Name: "text", Type: input.Textarea(), DB: &model.FieldDB{EncryptedOnDevice: true}, Label: "addendum", NotNull: true, Item: model.ItemLabel},
		{Name: "author_id", Type: model.Text(), ServerOnly: true}, // el profesional de la ficha (la regla lo pone)
		{Name: "author_name", Type: model.Text(), ServerOnly: true, Item: model.ItemDescription},
		{Name: "created_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true, Item: model.ItemBadge},
	},
}

// EndoscopyReportModel es el informe de una panendoscopía (endoscopía digestiva alta), una fila por ficha: el
// formulario de la ficha muestra sus campos en lugar de motivo, diagnóstico y prescripción. Sigue las secciones de la
// terminología mínima estándar de la WEO (MST 3.0): indicación, premedicación, hallazgos por órgano, procedimientos
// (test de ureasa, biopsia) y conclusión. Se crea con la ficha, con el examen normal ya escrito (NewEndoscopyReport).
//
// Ejemplo: &EndoscopyReport{MedicalHistoryId: "ficha-1", Indication: "Dispepsia"}
var EndoscopyReportModel = model.Definition{
	Name:         "endoscopy_report",
	Allow:        model.Create | model.Read | model.Update,
	Rules:        model.Rules{Create: model.AddMyBusinessRule, Read: model.AddMyBusinessRule, Update: model.AddMyBusinessRule},
	KeepVersions: model.Years(15), // historia clínica: 15 años (ley 20.584, DS 41)
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "medical_history_id", Type: model.Text(), Ref: &MedicalHistoryModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true, ShownInParentForm: true, OneRowPerParent: true},
		{Name: "referred_by", Type: input.Text(), DB: &model.FieldDB{EncryptedOnDevice: true}, Label: "referred by"},
		{Name: "indication", Type: input.Text(), DB: &model.FieldDB{EncryptedOnDevice: true}, Item: model.ItemLabel}, // vacía al crear: la regla pone el nombre del servicio
		{Name: "premedication", Type: input.Text(), DB: &model.FieldDB{EncryptedOnDevice: true}},
		{Name: "urease_test", Type: input.Checkbox(), Label: "urease test"},
		{Name: "biopsy", Type: input.Checkbox()},
		{Name: "esophagus", Type: input.Textarea(), DB: &model.FieldDB{EncryptedOnDevice: true}},
		{Name: "stomach", Type: input.Textarea(), DB: &model.FieldDB{EncryptedOnDevice: true}},
		{Name: "pylorus", Type: input.Textarea(), DB: &model.FieldDB{EncryptedOnDevice: true}},
		{Name: "duodenum", Type: input.Textarea(), DB: &model.FieldDB{EncryptedOnDevice: true}},
		{Name: "conclusion", Type: input.Textarea(), DB: &model.FieldDB{EncryptedOnDevice: true}},
		{Name: "updated_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

// ServiceChoiceModel son los servicios activos del catálogo para elegir en «Formulario por servicio»: solo lectura, los
// entrega Deps.Services (ServiceReader.ServiceOptions).
var ServiceChoiceModel = model.Definition{
	Name:  "service_choice",
	Wire:  true,
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), OmitEmpty: true, DB: &model.FieldDB{PK: true}},
		{Name: "name", Type: model.Text(), OmitEmpty: true, Item: model.ItemLabel},
	},
}

// ServiceFormModel dice qué formulario abre la reserva de cada servicio (service_catalog): un procedimiento se
// reserva y prepara con antelación, así que el formulario lo decide el servicio y no el doctor. Un servicio sin fila
// abre la consulta básica.
//
// Ejemplo: &ServiceForm{ServiceId: "svc-panendoscopia", FormKind: FormPanendoscopy}
var ServiceFormModel = model.Definition{
	Name:  "service_form",
	Allow: model.Create | model.Read | model.Update | model.Delete,
	Rules: model.Rules{Create: model.AddMyBusinessRule, Read: model.HaveNoBusinessRule, Update: model.AddMyBusinessRule, Delete: model.HaveNoBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "service_id", Type: input.Select(), Label: "Service", DB: &model.FieldDB{Unique: true}, NotNull: true, Options: &ServiceChoiceModel},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "form_kind", Type: input.Select(), Label: "Form", NotNull: true, Item: model.ItemBadge},
		{Name: "service_name", Type: model.Text(), OmitEmpty: true, ServerOnly: true, Item: model.ItemLabel},
	},
}

// AttentionModel es el aviso de la pantalla «Ficha» de que el profesional empezó o dejó la atención de una reserva
// (step: Step* de const.go). Es un registro para que funcione sin conexión: se guarda en el equipo y se reenvía.
//
// Ejemplo: &Attention{Id: id, ReservationId: "res1", Step: StepStart}
var AttentionModel = model.Definition{
	Name:  "attention",
	Allow: model.Create,
	Rules: model.Rules{Create: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "reservation_id", Type: model.Text(), NotNull: true},
		{Name: "step", Type: model.Text(), NotNull: true},
	},
}

var Definition = model.ModuleDefinition{
	Name: "clinical_encounter",
	Entities: []model.Definition{
		MedicalHistoryModel,
		EncounterSupplyModel,
		MyAgendaResultModel,
		RecentPatientsModel,
		AttachmentModel,
		AddendumModel,
		EndoscopyReportModel,
		ServiceFormModel,
		ServiceChoiceModel,
		AttentionModel,
	},
}
