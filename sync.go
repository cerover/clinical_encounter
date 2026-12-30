package clinical_encounter

import (
	"webtyp.com/dbsync"
	"webtyp.com/model"
	"webtyp.com/storage"
)

// SyncTables son las tablas que el equipo guarda completas: qué formulario abre cada servicio.
// Ejemplo: browser.Module{Tables: clinicalencounter.SyncTables, Daily: clinicalencounter.SyncDaily}
var SyncTables = []func() model.Model{func() model.Model { return &ServiceForm{} }}

// SyncDaily son las tablas de la agenda de hoy: se copian de nuevo cada día (D21) y siguen a un paciente agregado el
// mismo día (D27). La ficha va antes que sus hijas.
var SyncDaily = []func() model.Model{
	func() model.Model { return &MedicalHistory{} },
	func() model.Model { return &EndoscopyReport{} },
	func() model.Model { return &Attachment{} },
	func() model.Model { return &Addendum{} },
	func() model.Model { return &Attention{} }, // el aviso de la atención se guarda aquí hasta reenviarse
}

// SyncRules dice qué baja al equipo de cada persona (D22): todas las fichas de los pacientes de su agenda de hoy
// (patients), con sus informes, adjuntos y adendas (visits), y service_form completo.
// Ejemplo: clinicalencounter.SyncRules(agendaDeHoy, fichas)
func SyncRules(patients PatientsOfUser, visits VisitsOfPatients) []dbsync.Rule {
	ofVisits := func(column string) func(string) ([]storage.Condition, error) {
		return func(userID string) ([]storage.Condition, error) {
			ids, err := patients.PatientsOf(userID)
			if err != nil {
				return nil, err
			}
			visitIDs, err := visits.VisitsOf(ids)
			if err != nil {
				return nil, err
			}
			return inOrNone(column, visitIDs), nil
		}
	}
	return []dbsync.Rule{
		{Model: SyncDaily[0], Resource: model.Resource(MedicalHistoryModel.Name), Scope: func(userID string) ([]storage.Condition, error) {
			ids, err := patients.PatientsOf(userID)
			if err != nil {
				return nil, err
			}
			return inOrNone(MedicalHistory_.PatientId, ids), nil
		}},
		{Model: SyncDaily[1], Resource: model.Resource(EndoscopyReportModel.Name), Scope: ofVisits(EndoscopyReport_.MedicalHistoryId)},
		{Model: SyncDaily[2], Resource: model.Resource(AttachmentModel.Name), Scope: ofVisits(Attachment_.MedicalHistoryId)},
		{Model: SyncDaily[3], Resource: model.Resource(AddendumModel.Name), Scope: ofVisits(Addendum_.MedicalHistoryId)},
		{Model: SyncDaily[4], Resource: model.Resource(AttentionModel.Name), Scope: func(string) ([]storage.Condition, error) {
			return inOrNone(Attention_.Id, nil), nil // no baja nada: solo se sube
		}},
		{Model: SyncTables[0], Resource: model.Resource(ServiceFormModel.Name)},
	}
}

// inOrNone es «column está en ids»; sin ids, ninguna fila (ninguna tiene la columna vacía).
func inOrNone(column string, ids []string) []storage.Condition {
	if len(ids) == 0 {
		return []storage.Condition{storage.Eq(column, "")}
	}
	return []storage.Condition{storage.In(column, anyOf(ids))}
}

// anyOf pasa ids a la lista que recibe storage.In.
func anyOf(ids []string) []any {
	vals := make([]any, len(ids))
	for i, id := range ids {
		vals[i] = id
	}
	return vals
}
