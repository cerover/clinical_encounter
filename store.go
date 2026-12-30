package clinical_encounter

import "webtyp.com/crud"

// StoreMedicalHistory es el almacenamiento de medical_history.
// Ejemplo: store := m.StoreMedicalHistory()
func (m *Module) StoreMedicalHistory() crud.Store { return m.store }

// StoreEncounterSupply es el almacenamiento de encounter_supply.
// Ejemplo: store := m.StoreEncounterSupply()
func (m *Module) StoreEncounterSupply() crud.Store { return m.store }

// StoreAttachment es el almacenamiento de attachment (los datos de cada adjunto; los bytes van al almacén de archivos
// de la app).
// Ejemplo: store := m.StoreAttachment()
func (m *Module) StoreAttachment() crud.Store { return m.store }

// StoreAddendum es el almacenamiento de addendum (adendas de fichas completadas).
// Ejemplo: store := m.StoreAddendum()
func (m *Module) StoreAddendum() crud.Store { return m.store }

// StoreEndoscopyReport es el almacenamiento de endoscopy_report.
// Ejemplo: store := m.StoreEndoscopyReport()
func (m *Module) StoreEndoscopyReport() crud.Store { return m.store }

// StoreServiceForm es el almacenamiento de service_form.
// Ejemplo: store := m.StoreServiceForm()
func (m *Module) StoreServiceForm() crud.Store { return m.store }

// StoreAttention es el almacenamiento de attention.
// Ejemplo: store := m.StoreAttention()
func (m *Module) StoreAttention() crud.Store { return m.store }
