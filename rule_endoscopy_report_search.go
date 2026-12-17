package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/storage"
)

// Search es la regla de leer el informe: solo el de la ficha del filtro; un profesional, solo el de fichas de
// pacientes de su agenda de hoy (la misma regla que los adjuntos).
func (p *EndoscopyReport) Search(a crud.CurrentUser, filter *EndoscopyReport, m *Module) ([]storage.Condition, error) {
	if err := m.canReadVisit(a, filter.MedicalHistoryId); err != nil {
		return nil, err
	}
	return []storage.Condition{storage.Eq(EndoscopyReport_.MedicalHistoryId, filter.MedicalHistoryId)}, nil
}
