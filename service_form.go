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
	var kind string
	var found bool
	err := m.store.ReadAll(
		func() model.Model { return &ServiceForm{} },
		crud.Query{Conditions: []storage.Condition{storage.Eq(ServiceForm_.ServiceId, serviceID)}},
		func(rec model.Model) {
			kind = rec.(*ServiceForm).FormKind
			found = true
		},
	)
	if err != nil {
		return "", err
	}
	if !found {
		return FormConsultation, nil
	}
	return kind, nil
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
