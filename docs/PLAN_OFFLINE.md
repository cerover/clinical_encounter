---
PLAN: "feat: la ficha funciona sin conexión — adenda, versiones por 15 años y reglas de lo que baja al equipo (D22–D24, D27, D28)"
EXECUTOR: local
REVIEWER: none
---

> Leer AGENTS.md en la raíz de cada repo antes de cambiar algo.
> **Ejecución local:** cuando pase la verificación final, marcar F4·6b 🟢 local en la fila F4 de
> `veltylabs/mjosefa-cms/docs/OFFLINE_FIRST_MASTER_PLAN.md` y detenerse. Nunca push, tag ni publicar (skill
> `master-plan` «Local execution»). Respetar el trabajo local de otras olas.

# La ficha sin conexión (offline-first F4·6b)

Master: `veltylabs/mjosefa-cms/docs/OFFLINE_FIRST_MASTER_PLAN.md` (D22, D23, D24, D26, D27, D28). Va después de F4·2
(`webtyp/crud/docs/PLAN_VERSIONS.md`: `model.Definition.KeepVersions`, `model.Years`), F4·4a (`OfflineDeps`,
`LocalScreens`, `Daily`) y F4·5 (los módulos que prestan datos); F4·6a (`webtyp/layout/docs/PLAN_TEXT_ROWS.md`) hace que
la adenda se agregue desde la ficha, pero este plan no lo necesita para pasar. Repos, en este orden:
`clinical_encounter` (`veltylabs/modules/`), `mjosefa-cms`. Siguiente: F4·7 (historias).

**`go.mod`:** `clinical_encounter` importa `webtyp.com/dbsync`: recibe `replace webtyp.com/dbsync =>
../../../webtyp/dbsync` y una línea `replace` por cada repo `webtyp` que `webtyp/dbsync/go.mod` reemplaza (misma ruta
con `../../../webtyp/<repo>`), igual que hizo F4·5 en `appointment_booking`. `mjosefa-cms` ya tiene los suyos; suma
`replace github.com/veltylabs/clinical_encounter => ../modules/clinical_encounter` si no está. Después `go mod tidy`.

## Por qué

- **D28** Una ficha completada no cambia: lo que falta se agrega como **adenda** (texto, autor, hora), debajo de la
  ficha y en orden. Solo se crea, nunca se corrige ni se borra, y solo con la ficha completada.
- **D23/D24** La ficha, el informe y las adendas guardan cada cambio como versión por 15 años (ley 20.584 y DS 41).
- **D22/D27** El equipo del profesional guarda las fichas de los pacientes de su agenda de hoy (todas sus atenciones,
  para ver el historial), sus informes, adjuntos y adendas; se copian de nuevo cada día y siguen a un paciente
  agregado a la agenda el mismo día. `service_form` baja completo (decide qué formulario abre cada servicio).
- **D26** Este es el único módulo con pantallas en el equipo (`LocalScreens: true`).
- Un cambio a una ficha ya cerrada que llega después (escrito sin conexión) se rechaza con «La atención ya estaba
  cerrada: agrégalo como adenda»; la bandeja (F3) lo muestra con el texto a la vista.

## Puerta de diseño

1. **Antecedentes:** `AttachmentModel` (hija de la ficha, `ShownInParentForm`); `canReadVisit` (leer lo que cuelga de
   una ficha); `client_directory/sync.go` (lista vacía → `storage.Eq(id, "")`); FHIR `Composition` enmendada con
   `relatesTo: appends`.
2. **Prueba del novato:** `AddendumModel`, `ErrVisitStillOpen`, `ErrVisitClosedAddAddendum`, `SyncTables`,
   `SyncDaily`, `SyncRules(patients, visits)`, `(*Module).VisitsOf(patientIDs)`.
3. **Libro de complejidad:** 1 tabla, 3 errores, 2 reglas, 2 interfaces, 1 método, 1 helper (`isVisitDoctor`), 1
   archivo `sync.go`.
4. **Dónde vive:** la adenda y las reglas de sincronía, en el módulo (D1); unir módulos, en la app.
5. **Qué borra:** la comparación de doctor duplicada dentro de la regla `Update` de la ficha (pasa a `isVisitDoctor`).

## Etapa 1 — la tabla `addendum` y las versiones

`definition.go`, después de `AttachmentModel`:

```go
// AddendumModel es una adenda de una ficha completada (D28): lo que el profesional agrega después de cerrar la
// atención. Solo se crea (nunca se corrige ni se borra), solo con la ficha completada y solo por su profesional; se ve
// bajo la ficha en el orden en que se escribió.
//
// Ejemplo: &Addendum{MedicalHistoryId: "ficha-1", Text: "Resultado de la biopsia: negativo"}
var AddendumModel = model.Definition{
	Name:         "addendum",
	Allow:        model.Create | model.Read,
	Rules:        model.Rules{Create: model.AddMyBusinessRule, Read: model.AddMyBusinessRule},
	KeepVersions: model.Years(15), // historia clínica: 15 años (ley 20.584, DS 41)
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "medical_history_id", Type: model.Text(), Ref: &MedicalHistoryModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true, ShownInParentForm: true},
		{Name: "text", Type: input.Textarea(), Label: "addendum", NotNull: true, Item: model.ItemLabel},
		{Name: "author_id", Type: model.Text(), ServerOnly: true},   // el profesional de la ficha (la regla lo pone)
		{Name: "author_name", Type: model.Text(), ServerOnly: true, Item: model.ItemDescription},
		{Name: "created_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true, Item: model.ItemBadge},
	},
}
```

En `MedicalHistoryModel` y `EndoscopyReportModel`, después de la línea `Rules:`, agregar la misma línea
`KeepVersions: model.Years(15), // historia clínica: 15 años (ley 20.584, DS 41)`.

`Definition.Entities`: agregar `AddendumModel` después de `AttachmentModel`.

Regenerar con `definitionc` en la raíz del repo (AGENTS.md): escribe `definition_gen.go` (con `KeepVersions()` de las
tres tablas y `Addendum`, `AddendumList`, `Addendum_`) y los esqueletos `rule_addendum_create.go` y
`rule_addendum_search.go`, que la etapa 3 llena.

`migrate/migrate.go`: en `Sync(…)`, agregar `&clinicalencounter.Addendum{}` después de `&clinicalencounter.Attachment{}`.
`migrate/migrate_test.go`, en la prueba que mira el orden: `addendum := at("addendum")` y exigir
`addendum > history` en la misma condición del `t.Fatalf` (texto: `want medical_history before endoscopy_report and
addendum, and service_form; got %v`).

## Etapa 2 — errores y textos

`errors.go`: agregar

```go
	// ErrVisitClosedAddAddendum: lo que llega para una ficha ya completada va como adenda (D28); la bandeja muestra el
	// texto que no entró.
	ErrVisitClosedAddAddendum model.Conflict = "the visit was already closed: add it as an addendum"
	// ErrVisitStillOpen: una adenda es para una ficha completada; mientras está abierta se escribe en la ficha.
	ErrVisitStillOpen model.Invalid = "the visit is still open: write it in the visit itself"
	// ErrNotVisitDoctor: solo el profesional de la ficha le agrega una adenda.
	ErrNotVisitDoctor model.Invalid = "only the professional of the visit can add an addendum"
```

`ErrVisitClosed` no cambia (adjuntos e insumos lo siguen usando).

`lang.json`: `langc sync` en la raíz y llenar las claves nuevas en los 8 idiomas; en español:

| Clave | es |
|---|---|
| `the visit was already closed: add it as an addendum` | La atención ya estaba cerrada: agrégalo como adenda |
| `the visit is still open: write it in the visit itself` | La atención sigue abierta: escríbelo en la ficha |
| `only the professional of the visit can add an addendum` | Solo el profesional de la atención puede agregar una adenda |
| `addendum` | Adenda |

## Etapa 3 — reglas

Nuevo `doctor.go`:

```go
package clinical_encounter

// isVisitDoctor dice si la cuenta userID es el profesional de la ficha: su id de cuenta o, con DoctorReader, su ficha
// del personal.
func (m *Module) isVisitDoctor(userID string, visit *MedicalHistory) (bool, error) {
	if visit.DoctorId == userID {
		return true, nil
	}
	if m.doctors == nil || userID == "" {
		return false, nil
	}
	staffID, _, _, found, err := m.doctors.StaffByUser(m.tenantID, userID)
	if err != nil {
		return false, err
	}
	return found && visit.DoctorId == staffID, nil
}
```

`rule_medical_history_update.go`: las líneas desde `sameDoctor := old.DoctorId == a.UserID` hasta el `if
old.Status == StatusCompleted …` inclusive pasan a

```go
	sameDoctor, err := m.isVisitDoctor(a.UserID, old)
	if err != nil {
		return crud.RuleAnswer{}, err
	}
	if !sameDoctor {
		return crud.RuleAnswer{}, &model.FieldError{Field: "doctor_id", Err: ErrNotProfessional}
	}
	if old.Status == StatusCompleted || old.Status == StatusCancelled {
		return crud.RuleAnswer{}, ErrVisitClosedAddAddendum
	}
```

`rule_endoscopy_report_update.go`, cuerpo:

```go
	if err := m.canChangeVisit(a, old.MedicalHistoryId); err != nil {
		if err == ErrVisitClosed {
			return crud.RuleAnswer{}, ErrVisitClosedAddAddendum // el texto del informe va como adenda (D28)
		}
		return crud.RuleAnswer{}, err
	}
	next.UpdatedAt = time.NowNano()
	return crud.ApplyAndPublish(), nil
```

y su comentario suma: «Cerrada la ficha, lo que llega pide una adenda (D28).»

`rule_addendum_create.go` (dejar la firma del esqueleto; imports `crud`, `time`):

```go
// Create es la regla de agregar una adenda (D28): la ficha existe y está completada, y quien escribe es su
// profesional; el autor y la hora los pone el servidor.
func (p *Addendum) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if p.MedicalHistoryId == "" {
		return crud.RuleAnswer{}, ErrNeedsVisit
	}
	var visit MedicalHistory
	if err := tx.ReadOne(&visit, p.MedicalHistoryId); err != nil {
		return crud.RuleAnswer{}, err
	}
	switch visit.Status {
	case StatusCompleted:
	case StatusCancelled:
		return crud.RuleAnswer{}, ErrVisitClosed
	default:
		return crud.RuleAnswer{}, ErrVisitStillOpen
	}
	ok, err := m.isVisitDoctor(a.UserID, &visit)
	if err != nil {
		return crud.RuleAnswer{}, err
	}
	if !ok {
		return crud.RuleAnswer{}, ErrNotVisitDoctor
	}
	p.AuthorId, p.AuthorName = visit.DoctorId, visit.DoctorNameSnapshot
	p.CreatedAt = time.NowNano()
	return crud.ApplyAndPublish(), nil
}
```

`rule_addendum_search.go` (imports `crud`, `storage`):

```go
// Search es la regla de leer las adendas: solo las de la ficha del filtro; un profesional, solo las de fichas de
// pacientes de su agenda de hoy (la misma regla que los adjuntos).
func (p *Addendum) Search(a crud.CurrentUser, filter *Addendum, m *Module) ([]storage.Condition, error) {
	if err := m.canReadVisit(a, filter.MedicalHistoryId); err != nil {
		return nil, err
	}
	return []storage.Condition{storage.Eq(Addendum_.MedicalHistoryId, filter.MedicalHistoryId)}, nil
}
```

`endoscopy_report.go`, `ShowsChild` y su comentario:

```go
// ShowsChild dice qué hijas muestra esta ficha (model.ChildChooser): el informe de panendoscopía solo la ficha de
// ese formulario; las adendas solo la ficha completada (D28); los adjuntos, todas.
//
//	h.ShowsChild(model.Child{Definition: &AddendumModel}) // true si h.Status == StatusCompleted
func (h *MedicalHistory) ShowsChild(c model.Child) bool {
	switch c.Definition {
	case &EndoscopyReportModel:
		return h.FormKind == FormPanendoscopy
	case &AddendumModel:
		return h.Status == StatusCompleted
	}
	return true
}
```

## Etapa 4 — lo que baja al equipo

`interfaces.go`, agregar:

```go
// PatientsOfUser entrega los pacientes de la agenda de hoy de una cuenta (la app pasa appointment_booking): las
// reglas de sincronía bajan sus fichas.
// Ejemplo: ids, err := p.PatientsOf("u1")
type PatientsOfUser interface {
	PatientsOf(userID string) ([]string, error)
}

// VisitsOfPatients entrega las fichas de esos pacientes (este mismo módulo, que la app busca al preguntar porque las
// reglas se declaran antes de armarlo).
// Ejemplo: ids, err := v.VisitsOf([]string{"p1"})
type VisitsOfPatients interface {
	VisitsOf(patientIDs []string) ([]string, error)
}
```

`visit.go`, después de `ListVisitsByPatient`:

```go
// VisitsOf devuelve los ids de todas las fichas de esos pacientes (VisitsOfPatients): las que el equipo del
// profesional guarda con sus informes, adjuntos y adendas (D22). Ninguno si no hay pacientes.
func (m *Module) VisitsOf(patientIDs []string) ([]string, error) {
	if len(patientIDs) == 0 {
		return nil, nil
	}
	var ids []string
	err := m.store.ReadAll(func() model.Model { return &MedicalHistory{} },
		crud.Query{Conditions: []storage.Condition{storage.In(MedicalHistory_.PatientId, anyOf(patientIDs))}},
		func(rec model.Model) { ids = append(ids, rec.(*MedicalHistory).Id) })
	return ids, err
}
```

Nuevo `sync.go`:

```go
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
```

## Etapa 5 — la demo

`seed/demo.go`, en `Demo()` después de crear `visit3` y antes de `attach(…)`:

```go
	if err := addendum(mod, "visit3", "Llamó la madre: el niño sigue sin fiebre."); err != nil {
		return view.Demo{}, err
	}
```

y al final del archivo:

```go
// addendum completa la ficha visitID y le agrega una adenda, por las mismas operaciones que usa la pantalla (D28).
func addendum(mod *clinicalencounter.Module, visitID, text string) error {
	caller := crud.LoopbackActingAs(nil, demoUser, mod)
	var callErr error
	caller.Call(router.Operation{Module: clinicalencounter.ModelName, Entity: clinicalencounter.MedicalHistoryModel.Name, Action: model.Update},
		&crud.UpdateArgs{IDs: []string{visitID}, Fields: []string{"status"}, Record: &clinicalencounter.MedicalHistory{Status: clinicalencounter.StatusCompleted}},
		nil, func(err error) { callErr = err })
	if callErr != nil {
		return callErr
	}
	caller.Call(router.Operation{Module: clinicalencounter.ModelName, Entity: clinicalencounter.AddendumModel.Name, Action: model.Create},
		&crud.CreateArgs{Records: []model.Model{&clinicalencounter.Addendum{MedicalHistoryId: visitID, Text: text}}}, nil,
		func(err error) { callErr = err })
	return callErr
}
```

## Etapa 6 — pruebas (`tests/`, `package tests`, sin etiqueta)

Nuevo `tests/addendum_test.go` (usa `moduleWithFiles`, `closeVisit`, `call`, `op` de los archivos vecinos):

```go
package tests

import (
	"strings"
	"testing"

	clinicalencounter "github.com/veltylabs/clinical_encounter"
	"webtyp.com/crud"
	"webtyp.com/model"
)

func addAddendum(m *clinicalencounter.Module, visitID, text string) error {
	row := &clinicalencounter.Addendum{MedicalHistoryId: visitID, Text: text}
	return call(m, op("addendum", model.Create), &crud.CreateArgs{Records: []model.Model{row}}, nil)
}

// Una adenda es para una ficha completada: abierta, lo que falta se escribe en la ficha (D28).
func TestAddendum_OnlyOnACompletedVisit(t *testing.T) {
	m := moduleWithFiles(t)
	if err := addAddendum(m, "v1", "tarde"); err == nil || !strings.Contains(err.Error(), clinicalencounter.ErrVisitStillOpen.Error()) {
		t.Fatalf("an open visit must refuse an addendum with ErrVisitStillOpen, got %v", err)
	}
	closeVisit(t, m)
	if err := addAddendum(m, "v1", "Resultado de la biopsia: negativo"); err != nil {
		t.Fatalf("a completed visit takes an addendum: %v", err)
	}
	var rows clinicalencounter.AddendumList
	if err := call(m, op("addendum", model.Read), &crud.ReadArgs{Filter: &clinicalencounter.Addendum{MedicalHistoryId: "v1"}}, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Text != "Resultado de la biopsia: negativo" || rows[0].AuthorId == "" || rows[0].CreatedAt == 0 {
		t.Fatalf("the addendum keeps its text, author and time, got %+v", rows)
	}
}

// Solo el profesional de la ficha le agrega una adenda.
func TestAddendum_OnlyTheVisitsProfessional(t *testing.T) {
	m := moduleWithFiles(t)
	closeVisit(t, m)
	var callErr error
	row := &clinicalencounter.Addendum{MedicalHistoryId: "v1", Text: "ajeno"}
	crud.LoopbackActingAs(nil, "d2", m).Call(op("addendum", model.Create), &crud.CreateArgs{Records: []model.Model{row}}, nil,
		func(err error) { callErr = err })
	if callErr == nil || !strings.Contains(callErr.Error(), clinicalencounter.ErrNotVisitDoctor.Error()) {
		t.Fatalf("another professional must be refused with ErrNotVisitDoctor, got %v", callErr)
	}
}

// Un cambio que llega para una ficha ya cerrada (escrito sin conexión) pide una adenda (D28).
func TestVisit_ChangeAfterClosingAsksForAnAddendum(t *testing.T) {
	m := moduleWithFiles(t)
	closeVisit(t, m)
	err := call(m, op("medical_history", model.Update),
		&crud.UpdateArgs{IDs: []string{"v1"}, Fields: []string{"diagnostic"}, Record: &clinicalencounter.MedicalHistory{Diagnostic: "tarde"}}, nil)
	if err == nil || !strings.Contains(err.Error(), clinicalencounter.ErrVisitClosedAddAddendum.Error()) {
		t.Fatalf("a closed visit must answer ErrVisitClosedAddAddendum, got %v", err)
	}
}

// Las adendas se ven bajo la ficha solo cuando está completada (D28).
func TestAddendum_ShownOnlyUnderACompletedVisit(t *testing.T) {
	child := model.Child{Definition: &clinicalencounter.AddendumModel}
	if (&clinicalencounter.MedicalHistory{Status: clinicalencounter.StatusInProgress}).ShowsChild(child) {
		t.Fatal("an open visit must not show addenda")
	}
	if !(&clinicalencounter.MedicalHistory{Status: clinicalencounter.StatusCompleted}).ShowsChild(child) {
		t.Fatal("a completed visit must show its addenda")
	}
}

// La ficha, el informe y las adendas guardan sus versiones 15 años (D24, ley 20.584).
func TestClinicalRecord_KeepsVersionsFifteenYears(t *testing.T) {
	for _, v := range []model.Versioned{&clinicalencounter.MedicalHistory{}, &clinicalencounter.EndoscopyReport{}, &clinicalencounter.Addendum{}} {
		if v.KeepVersions() != model.Years(15) {
			t.Fatalf("%T keeps versions %d days, want 15 years", v, v.KeepVersions())
		}
	}
}
```

Nuevo `tests/sync_test.go`:

```go
package tests

import (
	"testing"

	clinicalencounter "github.com/veltylabs/clinical_encounter"
	"webtyp.com/crud"
	"webtyp.com/dbsync"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
)

type patientsOf []string

func (p patientsOf) PatientsOf(string) ([]string, error) { return p, nil }

// syncedIDs lee con las condiciones de la regla rule para la cuenta u1 y devuelve los ids que bajarían al equipo.
func syncedIDs(t *testing.T, db *orm.DB, rule dbsync.Rule) []string {
	t.Helper()
	conds, err := rule.Scope("u1")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	err = orm.GlobalStore(db, nil).ReadAll(rule.Model, crud.Query{Conditions: conds}, func(m model.Model) {
		switch r := m.(type) {
		case *clinicalencounter.MedicalHistory:
			got = append(got, r.Id)
		case *clinicalencounter.Addendum:
			got = append(got, r.Id)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// El equipo recibe las fichas de los pacientes de la agenda de hoy y las adendas de esas fichas; sin agenda, nada (D22).
func TestSync_OnlyTodaysPatientsVisits(t *testing.T) {
	db := orm.New(mem.New())
	m, err := clinicalencounter.New(db, clinicalencounter.Deps{TenantID: "t1", Zone: clinicZone})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []model.Model{
		&clinicalencounter.MedicalHistory{Id: "v1", TenantId: "t1", PatientId: "p1", DoctorId: "d1", Status: clinicalencounter.StatusCompleted, Reason: "Control", PatientNameSnapshot: "Juan", DoctorNameSnapshot: "Dr. Rojas", UpdatedAt: 1},
		&clinicalencounter.MedicalHistory{Id: "v2", TenantId: "t1", PatientId: "p2", DoctorId: "d1", Status: clinicalencounter.StatusCompleted, Reason: "Control", PatientNameSnapshot: "Ana", DoctorNameSnapshot: "Dr. Rojas", UpdatedAt: 1},
		&clinicalencounter.Addendum{Id: "a1", TenantId: "t1", MedicalHistoryId: "v1", Text: "uno"},
		&clinicalencounter.Addendum{Id: "a2", TenantId: "t1", MedicalHistoryId: "v2", Text: "dos"},
	} {
		if err := db.Create(r); err != nil {
			t.Fatal(err)
		}
	}
	rules := clinicalencounter.SyncRules(patientsOf{"p1"}, m)
	if got := syncedIDs(t, db, rules[0]); len(got) != 1 || got[0] != "v1" {
		t.Fatalf("with p1 in today's agenda the device gets visits %v, want only v1", got)
	}
	if got := syncedIDs(t, db, rules[3]); len(got) != 1 || got[0] != "a1" {
		t.Fatalf("the device gets addenda %v, want only a1 (of v1)", got)
	}
	none := clinicalencounter.SyncRules(patientsOf{}, m)
	if got := syncedIDs(t, db, none[0]); len(got) != 0 {
		t.Fatalf("with no agenda the device gets visits %v, want none", got)
	}
	if got := syncedIDs(t, db, none[3]); len(got) != 0 {
		t.Fatalf("with no agenda the device gets addenda %v, want none", got)
	}
}
```

`tests/endoscopy_report_test.go:135-136`: `ErrVisitClosed` pasa a `ErrVisitClosedAddAddendum` (en la condición y en el
mensaje), porque el informe de una ficha cerrada ahora pide adenda.

`docs/TESTS.md`: una fila por prueba nueva. `README.md`: una línea «adenda (D28)» y una «sin conexión:
`SyncTables`, `SyncDaily`, `SyncRules`».

## Etapa 7 — `mjosefa-cms`

`config/backend/backend.go`: la línea de `clinicalencounter` gana `Offline: encounterRules`:

```go
		{Name: clinicalencounter.Definition.Name, Build: buildEncounters, Offline: encounterRules},
```

y junto a `bookingRules`:

```go
func encounterRules(d backend.Deps) ([]dbsync.Rule, error) {
	return clinicalencounter.SyncRules(todayPatients{d: d}, encounterVisits{d: d}), nil
}

// encounterVisits le responde a las reglas de la ficha qué fichas tienen esos pacientes: busca clinical_encounter al
// preguntar (se arma después de declarar las reglas).
type encounterVisits struct{ d backend.Deps }

func (v encounterVisits) VisitsOf(patientIDs []string) ([]string, error) {
	m, err := backend.FindBuiltModule(v.d, clinicalencounter.Definition.Name)
	if err != nil {
		return nil, err
	}
	enc, ok := m.(*clinicalencounter.Module)
	if !ok {
		return nil, fmt.Err(errEncountersType)
	}
	return enc.VisitsOf(patientIDs)
}
```

`config/backend/errors.go`: `errEncountersType = "config: clinical_encounter did not build a *clinicalencounter.Module"`.

`config/browser.go`, la línea de `clinicalencounter`:

```go
		{Name: clinicalencounter.Definition.Name, Screens: encountersui.Screens, Offline: offlineEncounters,
			Tables: clinicalencounter.SyncTables, Daily: clinicalencounter.SyncDaily, LocalScreens: true},
```

`config/offline.go`: import `clinicalencounter "github.com/veltylabs/clinical_encounter"`; en el bloque de
errores `errOfflineBookingType = "screens: the booking module on the device is not appointment_booking"`; y:

```go
// offlineEncounters arma la ficha en el equipo (D26: sus pantallas corren aquí) con los módulos que le prestan datos.
// Sin Publisher ni Notices: los eventos y el aviso de agenda existen solo en el servidor.
func offlineEncounters(d browser.OfflineDeps) (crud.Module, error) {
	staff, err := offlineStaffOf(d)
	if err != nil {
		return nil, err
	}
	catalog, err := offlineCatalogOf(d)
	if err != nil {
		return nil, err
	}
	patients, err := offlinePatientsOf(d)
	if err != nil {
		return nil, err
	}
	booking, err := offlineBookingOf(d)
	if err != nil {
		return nil, err
	}
	m, err := clinicalencounter.New(d.DB, clinicalencounter.Deps{
		IDs: d.IDs, TenantID: d.TenantID, Zone: d.Zone,
		Doctors: staff, Agenda: booking, Patients: patients, Services: catalog,
	})
	if err != nil {
		return nil, err
	}
	return m, nil
}

func offlineBookingOf(d browser.OfflineDeps) (*appointmentbooking.Module, error) {
	m, err := d.Module(appointmentbooking.Definition.Name)
	if err != nil {
		return nil, err
	}
	b, ok := m.(*appointmentbooking.Module)
	if !ok {
		return nil, fmt.Err(errOfflineBookingType)
	}
	return b, nil
}
```

Si `clinicalencounter.New` exige en el equipo algo que solo existe en el servidor, detenerse y reportarlo (no inventar
un sustituto). `docs/`: en el documento de arquitectura de la app, la línea de F4·5 suma «la ficha corre en el equipo
con sus pantallas (D26)».

## Verificación final

```bash
gotest      # en clinical_encounter ✅ (TestAddendum_*, TestVisit_ChangeAfterClosingAsksForAnAddendum, TestClinicalRecord_KeepsVersionsFifteenYears, TestSync_OnlyTodaysPatientsVisits)
gotest      # en mjosefa-cms ✅ (compila servidor y navegador)
grep -rn "^//go:build" sync.go doctor.go tests/addendum_test.go tests/sync_test.go   # → vacío (en clinical_encounter)
grep -n "sameDoctor := old.DoctorId" rule_medical_history_update.go                  # → vacío
```
