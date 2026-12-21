package clinical_encounter

import (
	"webtyp.com/model"
	"webtyp.com/orm"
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
