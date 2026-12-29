package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/storage"
	"webtyp.com/time"
)

// ImportVisit guarda una visita de un sistema anterior ya cerrada, con su propio id y fechas: la crea, o
// la actualiza cuando ese id ya existe, de modo que importar dos veces deja la misma fila. Requiere lo que requiere
// CreateVisit (id, tenant, paciente, doctor, motivo, captura del nombre del paciente, captura del nombre del doctor) y un
// momento real (AttentionAt > 0). Nunca usa "ahora" para una fecha, nunca expande recetas de insumos, no publica ningún evento y
// no abre ninguna transacción (el importador ya se ejecuta dentro de una).
//
// Ejemplo: v, err := enc.ImportVisit(MedicalHistory{Id: "8000000000000000005", TenantId: t, PatientId: p,
//
//	DoctorId: d, AttentionAt: at, Reason: "control", PatientNameSnapshot: "Ana", PatientRutSnapshot: "12345678-5",
//	DoctorNameSnapshot: "Dra. Pérez"})
func (m *Module) ImportVisit(v MedicalHistory) (*MedicalHistory, error) {
	if v.TenantId == "" {
		return nil, &model.FieldError{Field: "tenant_id", Err: ErrTenantRequired}
	}
	if v.Id == "" || v.PatientId == "" || v.DoctorId == "" || v.Reason == "" ||
		v.PatientNameSnapshot == "" || v.DoctorNameSnapshot == "" {
		return nil, ErrMissingArgs
	}
	if v.AttentionAt <= 0 {
		return nil, ErrImportDate
	}

	v.Status = StatusCompleted
	if v.StartedAt == 0 {
		v.StartedAt = time.Nano(int64(v.AttentionAt) * 1e9)
	}
	if v.FinishedAt == 0 {
		v.FinishedAt = v.StartedAt
	}
	v.UpdatedAt = time.NowNano()
	if v.AttentionDate == "" {
		v.AttentionDate = m.zone.Date(v.AttentionAt)
	}
	if v.FormKind == "" { // el importador dice cuál fue (una panendoscopía antigua); si no, fue una consulta
		v.FormKind = FormConsultation
	}

	existing, err := m.GetVisit(v.TenantId, v.Id)
	if err == nil {
		if existing.PatientId != v.PatientId {
			return nil, ErrIdTaken
		}
		if err := m.db.Update(&v, orm.Eq(MedicalHistory_.Id, v.Id), orm.Eq(MedicalHistory_.TenantId, v.TenantId)); err != nil {
			return nil, err
		}
		return &v, nil
	}

	if err := m.db.Create(&v); err != nil {
		return nil, err
	}
	return &v, nil
}

// ImportAttachment guarda el **enlace** a un adjunto de un sistema anterior cuyo archivo ya está en el almacén de
// archivos de la app (la carpeta de FILES_LOCATION): no copia ni lee bytes. a.File es la ruta del archivo dentro de
// esa carpeta (la clave con que crud lo descarga); a.FileType, su tipo («image/jpeg», «application/pdf»); a.FileSize,
// su tamaño si se conoce (0 si no). Requiere id, tenant, ficha existente, archivo, tipo y el momento real en que se
// guardó (CreatedAt > 0). La primera vez le da su número en la ficha (el siguiente, D33) y la ficha suma uno a sus
// adjuntos; importar otra vez el mismo id actualiza el enlace y conserva su número, de modo que repetir deja lo mismo.
// Importar los adjuntos de una ficha en el orden en que se tomaron deja los números en ese orden. Como ImportVisit:
// no publica eventos ni abre transacción.
//
// Ejemplo: a, err := enc.ImportAttachment(Attachment{Id: "1705189100000000000.1", TenantId: t,
//
//	MedicalHistoryId: "1705189083340000000.1", File: "patientcare/panendoscopia/1705189083340000000.1/1705189100000000000.1.jpg",
//	FileType: "image/jpeg", CreatedAt: at})
func (m *Module) ImportAttachment(a Attachment) (*Attachment, error) {
	if a.TenantId == "" {
		return nil, &model.FieldError{Field: "tenant_id", Err: ErrTenantRequired}
	}
	if a.Id == "" || a.MedicalHistoryId == "" || a.File == "" || a.FileType == "" {
		return nil, ErrMissingArgs
	}
	if a.CreatedAt <= 0 {
		return nil, ErrImportDate
	}
	visit, err := m.GetVisit(a.TenantId, a.MedicalHistoryId)
	if err != nil {
		return nil, err
	}

	var existing Attachment
	err = m.store.ReadOne(&existing, a.Id)
	switch {
	case err == nil:
		if existing.MedicalHistoryId != a.MedicalHistoryId {
			return nil, ErrAttachmentIdTaken
		}
		a.Number = existing.Number
		if err := m.db.Update(&a, orm.Eq(Attachment_.Id, a.Id), orm.Eq(Attachment_.TenantId, a.TenantId)); err != nil {
			return nil, err
		}
		return &a, nil
	case model.KindOf(err) != model.ErrorNotFound:
		return nil, err
	}

	visit.AttachmentSeq++
	visit.AttachmentCount++
	if err := m.db.Update(visit, orm.Eq(MedicalHistory_.Id, visit.Id), orm.Eq(MedicalHistory_.TenantId, visit.TenantId)); err != nil {
		return nil, err
	}
	a.Number = visit.AttachmentSeq
	if err := m.db.Create(&a); err != nil {
		return nil, err
	}
	return &a, nil
}

// ImportServiceForm deja asignado el formulario que abre un servicio al cargar los datos de un sistema anterior: sin esta
// fila, su reserva abre la consulta. La crea con el nombre del servicio; si el servicio ya tiene formulario lo respeta
// (la administradora pudo cambiarlo en «Formulario por servicio»), de modo que repetir la importación no duplica ni pisa.
// Requiere tenant, servicio y un formulario que exista (Form* de const.go). Como ImportVisit: no publica eventos ni abre
// transacción.
//
// Ejemplo: f, err := enc.ImportServiceForm(ServiceForm{TenantId: t, ServiceId: "svc-panendoscopia", FormKind: FormPanendoscopy})
func (m *Module) ImportServiceForm(f ServiceForm) (*ServiceForm, error) {
	if f.TenantId == "" {
		return nil, &model.FieldError{Field: ServiceForm_.TenantId, Err: ErrTenantRequired}
	}
	if f.ServiceId == "" {
		return nil, ErrMissingArgs
	}
	if !knownForm(f.FormKind) {
		return nil, &model.FieldError{Field: ServiceForm_.FormKind, Err: ErrUnknownForm}
	}
	existing, err := m.serviceForm(f.ServiceId)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}
	if err := m.fillServiceName(&f); err != nil {
		return nil, err
	}
	f.Id = m.store.NewID()
	if err := m.db.Create(&f); err != nil {
		return nil, err
	}
	return &f, nil
}

// ImportEndoscopyReport guarda el informe de una panendoscopía de un sistema anterior bajo su ficha ya importada con
// FormKind FormPanendoscopy. Guarda el texto tal como llega: una casilla vacía queda vacía, nunca con el examen normal que
// se escribe solo al atender (StartFrom), porque sería inventar un hallazgo. Hay un informe por ficha: importar otra vez
// lo actualiza y conserva su id. Requiere tenant y ficha. Como ImportVisit: no publica eventos ni abre transacción.
//
// Ejemplo: r, err := enc.ImportEndoscopyReport(EndoscopyReport{TenantId: t, MedicalHistoryId: "1705189083340000000",
//
//	Indication: "Dispepsia", Esophagus: "Mucosa normal.", UreaseTest: true, Conclusion: "Gastritis leve"})
func (m *Module) ImportEndoscopyReport(r EndoscopyReport) (*EndoscopyReport, error) {
	if r.TenantId == "" {
		return nil, &model.FieldError{Field: EndoscopyReport_.TenantId, Err: ErrTenantRequired}
	}
	if r.MedicalHistoryId == "" {
		return nil, ErrMissingArgs
	}
	visit, err := m.GetVisit(r.TenantId, r.MedicalHistoryId)
	if err != nil {
		return nil, err
	}
	if visit.FormKind != FormPanendoscopy {
		return nil, ErrNotPanendoscopy
	}
	existing, err := m.ReportOf(r.MedicalHistoryId)
	if err != nil {
		return nil, err
	}
	r.UpdatedAt = time.NowNano()
	if existing != nil {
		r.Id = existing.Id
		if err := m.db.Update(&r, orm.Eq(EndoscopyReport_.Id, r.Id), orm.Eq(EndoscopyReport_.TenantId, r.TenantId)); err != nil {
			return nil, err
		}
		return &r, nil
	}
	r.Id = m.store.NewID()
	if err := m.db.Create(&r); err != nil {
		return nil, err
	}
	return &r, nil
}

// ReportOf es el informe de panendoscopía de una ficha, o nil si no tiene. Es para el código del servidor (el
// importador comprueba con él lo que guardó); la pantalla lo lee por su operación, con permisos.
//
// Ejemplo: r, err := enc.ReportOf("1705189083340000000") // r == nil si la ficha es una consulta
func (m *Module) ReportOf(visitID string) (*EndoscopyReport, error) {
	var row *EndoscopyReport
	err := m.store.ReadAll(
		func() model.Model { return &EndoscopyReport{} },
		crud.Query{Conditions: []storage.Condition{storage.Eq(EndoscopyReport_.MedicalHistoryId, visitID)}},
		func(rec model.Model) { row = rec.(*EndoscopyReport) },
	)
	if err != nil {
		return nil, err
	}
	return row, nil
}
