package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/time"
)

// Update es la regla de corregir el informe: solo mientras la ficha sigue abierta y por quien puede cambiarla. Cerrada la ficha, lo que llega pide una adenda (D28).
func (next *EndoscopyReport) Update(a crud.CurrentUser, tx crud.Tx, old *EndoscopyReport, fields []string, m *Module) (crud.RuleAnswer, error) {
	if err := m.canChangeVisit(a, old.MedicalHistoryId); err != nil {
		if err == ErrVisitClosed {
			return crud.RuleAnswer{}, ErrVisitClosedAddAddendum // el texto del informe va como adenda (D28)
		}
		return crud.RuleAnswer{}, err
	}
	next.UpdatedAt = time.NowNano()
	return crud.ApplyAndPublish(), nil
}
