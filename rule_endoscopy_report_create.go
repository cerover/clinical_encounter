package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/time"
)

// Create es la regla de crear el informe de panendoscopía de una ficha (la pantalla lo crea con el primer cambio del
// doctor): la ficha sigue abierta y es de un paciente de la agenda de hoy del profesional, como un adjunto; el informe
// parte con el servicio reservado como indicación y con el examen normal de cada órgano.
func (p *EndoscopyReport) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if err := m.canChangeVisit(a, p.MedicalHistoryId); err != nil {
		return crud.RuleAnswer{}, err
	}
	visit, err := m.GetVisit(m.tenantID, p.MedicalHistoryId)
	if err != nil {
		return crud.RuleAnswer{}, err
	}
	if visit.FormKind != FormPanendoscopy { // en otra ficha el informe se guardaría sin que nadie pudiera verlo
		return crud.RuleAnswer{}, ErrNotPanendoscopy
	}
	p.StartFrom(visit)
	p.UpdatedAt = time.NowNano()
	return crud.ApplyAndPublish(), nil
}
