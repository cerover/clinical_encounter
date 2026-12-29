package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/storage"
)

// formOf es el formulario que abre una reserva del servicio serviceID: el de su fila en service_form, o la consulta
// cuando el servicio no tiene fila (o no hay servicio).
//
//	kind, err := m.formOf("svc-panendoscopia") // FormPanendoscopy
func (m *Module) formOf(serviceID string) (string, error) {
	if serviceID == "" {
		return FormConsultation, nil
	}
	row, err := m.serviceForm(serviceID)
	if err != nil {
		return "", err
	}
	if row == nil {
		return FormConsultation, nil
	}
	return row.FormKind, nil
}

// serviceForm es la fila de service_form del servicio, o nil si no tiene (el servicio es único en la tabla).
func (m *Module) serviceForm(serviceID string) (*ServiceForm, error) {
	var row *ServiceForm
	err := m.store.ReadAll(
		func() model.Model { return &ServiceForm{} },
		crud.Query{Conditions: []storage.Condition{storage.Eq(ServiceForm_.ServiceId, serviceID)}},
		func(rec model.Model) { row = rec.(*ServiceForm) },
	)
	if err != nil {
		return nil, err
	}
	return row, nil
}

// fillServiceName pone en p el nombre del servicio que la lista muestra (nada si no hay Deps.Services).
func (m *Module) fillServiceName(p *ServiceForm) error {
	if m.services != nil {
		name, _, _, _, err := m.services.ServiceCard(m.tenantID, p.ServiceId)
		if err != nil {
			return err
		}
		p.ServiceName = name
	}
	return nil
}

// knownForm dice si kind es uno de los formularios de la ficha (Form* de const.go).
func knownForm(kind string) bool {
	return kind == FormConsultation || kind == FormPanendoscopy
}
