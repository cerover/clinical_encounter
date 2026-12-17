package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/storage"
)

// Search es la regla de leer las adendas: solo las de la ficha del filtro; un profesional, solo las de fichas de
// pacientes de su agenda de hoy (la misma regla que los adjuntos).
func (p *Addendum) Search(a crud.CurrentUser, filter *Addendum, m *Module) ([]storage.Condition, error) {
	if err := m.canReadVisit(a, filter.MedicalHistoryId); err != nil {
		return nil, err
	}
	return []storage.Condition{storage.Eq(Addendum_.MedicalHistoryId, filter.MedicalHistoryId)}, nil
}
