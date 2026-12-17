package clinical_encounter

import (
	"webtyp.com/events"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/time"
)

// ModelName es la identidad de este módulo: mcp.HarvestOps califica cada op
// debajo como "clinical_encounter.<name>" en el cable, y NewView de view.go
// pasa esta misma constante como view.Ops.Module para que el cliente componga el
// nombre calificado idéntico.
// Ejemplo: ModelName == "clinical_encounter"

type Deps struct {
	Publisher    events.Publisher  // opcional: nil deshabilita eventos y la alerta
	IDs          model.IDGenerator // requerido cuando el uso de insumos está configurado (ids de las líneas)
	Recipes      RecipeReader      // uso de insumos: los tres se configuran juntos o en lo absoluto
	Rooms        RoomFinder
	Supplies     SupplyStock
	SuppliesArea string // el código notify.Area de la aplicación del área de Insumos; requerido con uso de insumos
	TenantID     string
	Zone         time.Zone // requerido: el día de cada atención y la agenda son de la zona de la clínica
	Doctors      DoctorReader
	Agenda       AgendaReader
	Patients     PatientReader
	Services     ServiceReader // opcional: nil = la agenda muestra la reserva sin el nombre del servicio
	Notices      Notifier      // opcional: nil = la agenda del profesional no se refresca sola
}

type Module struct {
	store        *orm.Store
	db           *orm.DB
	pub          events.Publisher
	supplyOn     bool
	ids          model.IDGenerator
	recipes      RecipeReader
	rooms        RoomFinder
	supplies     SupplyStock
	suppliesArea string
	tenantID     string
	zone         time.Zone
	doctors      DoctorReader
	agenda       AgendaReader
	patients     PatientReader
	services     ServiceReader
	notices      Notifier
}

func New(db *orm.DB, deps Deps) (*Module, error) {
	if deps.Zone == (time.Zone{}) {
		return nil, ErrZoneRequired
	}
	m := &Module{
		store:        orm.TenantStore(db, deps.TenantID, deps.IDs),
		db:           db,
		pub:          deps.Publisher,
		ids:          deps.IDs,
		recipes:      deps.Recipes,
		rooms:        deps.Rooms,
		supplies:     deps.Supplies,
		suppliesArea: deps.SuppliesArea,
		tenantID:     deps.TenantID,
		zone:         deps.Zone,
		doctors:      deps.Doctors,
		agenda:       deps.Agenda,
		patients:     deps.Patients,
		services:     deps.Services,
		notices:      deps.Notices,
	}

	hasRecipes := deps.Recipes != nil
	hasRooms := deps.Rooms != nil
	hasSupplies := deps.Supplies != nil

	if hasRecipes && hasRooms && hasSupplies {
		if deps.IDs == nil {
			return nil, fmt.Errf("clinical_encounter: supply use is configured but IDs generator is missing")
		}
		if deps.SuppliesArea == "" {
			return nil, fmt.Errf("clinical_encounter: supply use is configured but SuppliesArea is empty")
		}
		m.supplyOn = true
	} else if hasRecipes || hasRooms || hasSupplies {
		return nil, fmt.Errf("clinical_encounter: supply use requires Recipes, Rooms and Supplies together")
	}

	if deps.Notices != nil && deps.Agenda != nil && deps.Doctors != nil {
		deps.Agenda.WatchStaffAgenda(m.notifyAgendaChanged)
	}
	return m, nil
}

// notifyAgendaChanged avisa al usuario del profesional que su agenda cambió.
func (m *Module) notifyAgendaChanged(staffID string) {
	userID, found, err := m.doctors.UserByStaff(m.tenantID, staffID)
	if err != nil || !found {
		return
	}
	m.notices.Notify(userID, AgendaChanged)
}
