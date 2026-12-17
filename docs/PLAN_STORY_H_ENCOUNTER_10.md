---
PLAN: "test: historia H-ENCOUNTER-10, corte de red y reinicio del servidor en una atención real (OFFLINE F4·7)"
---

> Lee AGENTS.md en la raíz del repo antes de cualquier cambio.
> Termina por tu cuenta: ejecuta todas las etapas en orden, corre el delivery check al final y no pauses para pedir
> permiso ni reportar avances intermedios. Haz commit tras cada etapa y nunca uses `git reset`, `git restore`,
> `git checkout -- <file>` ni `git stash` sobre tu propio trabajo.

## Contexto
`OFFLINE_FIRST_MASTER_PLAN.md` (D7) pide dos historias de punta a punta que prueban que nada de lo que escribe un
profesional se pierde ni por falta de red ni por una caída o actualización del servidor (la garantía del master).
**H-SYNC-01** (framework, `webtyp/dbsync/stories/`) todavía espera una decisión del dueño (P15 del master) sobre qué
módulo mínimo usa; **esta historia, H-ENCOUNTER-10, no depende de esa decisión**: corre el mismo corte sobre una
atención real de `clinical_encounter`, que ya tiene todo lo que necesita (D20 cifrado local ya marcado, D4 archivos
sin conexión, D9/D10 burbujas, D14 permiso de envío) — fases F0–F5b del master, todas `🟢 local`.

## Tools
```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```
Entorno: `GOPRIVATE=webtyp.com/*,github.com/veltylabs/*`, `GOFLAGS=-mod=mod`. Esta historia se escribe en
`veltylabs/modules/clinical_encounter` pero solo corre dentro de `veltylabs/mjosefa-cms` (único repo con un `app`
real que `apptest.Run` compila); no hace falta tocar `mjosefa-cms`: `tests/stories_test.go` ya pasa
`encounterstories.All.UsingGiven(...)` completo, así que agregar la historia a `All` en `clinical_encounter` basta.

## APIs used (verificadas en código local)
| Símbolo | Firma exacta | Archivo |
|---|---|---|
| `(*apptest.Session).LoseNetwork` | `func (s *Session) LoseNetwork() *Session` | `webtyp/apptest/network.go:10` |
| `(*apptest.Session).RegainNetwork` | `func (s *Session) RegainNetwork() *Session` | `webtyp/apptest/network.go:19` |
| `(*apptest.RunningApp).RestartServer` | `func (a *RunningApp) RestartServer()` | `webtyp/apptest/network.go:46` |
| `(*apptest.RunningApp).NewSessionOnAnotherDevice` | `func (a *RunningApp) NewSessionOnAnotherDevice() *Session` | `webtyp/apptest/session.go:35` |
| `(*apptest.Session).ChooseFiles` | `func (s *Session) ChooseFiles(field string, files ...File) *Session` | `webtyp/apptest/session.go:244` |
| `clinicalencounter.MedicalHistory_.Reason/Diagnostic/Prescription` | campos `string`, marcados `DB: &model.FieldDB{EncryptedOnDevice: true}` | `clinical_encounter/definition.go:27,28,31` |
| `clinicalencounter.Attachment_.File` | ya usado en `H-ENCOUNTER-08` | `clinical_encounter/stories/h_encounter_08_attachments.go:36` |

Si una firma real difiere de esta tabla, detente y repórtalo; nunca la adaptes adivinando.

## Ecosystem search
- Primitivas de corte de red y reinicio de servidor: **reusar** `webtyp/apptest` (`LoseNetwork`, `RegainNetwork`,
  `RestartServer`, `NewSessionOnAnotherDevice`), ya publicadas en F0/F1a (D8).
- Patrón de historia sobre `clinical_encounter` con adjuntos y sesión de doctora: **reusar** el armado de
  `h_encounter_08_attachments.go` (reserva, `setUpDoctorWithTodaySchedule`, selección de paciente en
  `selectsearch`).
- Mensajes de burbuja («Guardado en este equipo», «Sincronizando…», «Todo sincronizado»): **reusar** las constantes
  ya traducidas de `webtyp/layout/platformd/sync.go` (D10); ninguna palabra nueva al diccionario.

## Design gate (`api-design`)
No agrega superficie pública: una historia nueva en un paquete que ya existe, con piezas que ya existen.
1. **Where it belongs:** la historia vive en `clinical_encounter/stories/` (module-layout: «una pantalla se prueba
   en su módulo»), nunca en `mjosefa-cms` ni en `webtyp/dbsync` (eso es H-SYNC-01, repo distinto, P15 aparte).
2. **Cero deuda:** no se introduce ningún módulo ni campo nuevo; la ficha, el adjunto y los campos cifrados ya
   existen desde S-F3/D30.

## Etapas

### Etapa 1 — `clinical_encounter/stories/h_encounter_10_offline_cut.go`
Nuevo archivo, mismo patrón que `h_encounter_08_attachments.go` (build tag `//go:build !wasm`, mismo paquete
`stories`).

```go
var OfflineCutAndServerRestartStillConverge = apptest.Story[Given]{
	ID:   "H-ENCOUNTER-10",
	Says: "Un corte de red y un reinicio del servidor durante una atención no pierden nada: lo escrito queda " +
		"«Guardado en este equipo», al volver la red converge solo y el servidor entrega la ficha legible desde otro equipo (D7, D20)",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)
		today := setUpDoctorWithTodaySchedule(admin, g)
		g.AddPatient(admin, "22333444-6", "Pedro Pérez")
		g.BookSlot(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas", today, "10:00",
			"22333444-6", "Pedro Pérez", true)

		doc := app.NewSession()
		g.SignIn(doc, "12345678-5", "Dra. Ana Rojas")
		doc.OpenScreen(encounterui.ID)
		doc.Find(clsSsOption).WithText("Pedro Pérez").Click()

		// Ficha nueva, en línea: el motivo la crea y guarda (igual que H-ENCOUNTER-08).
		doc.FillField(clinicalencounter.MedicalHistory_.Reason, "Dolor abdominal")

		// Se corta el cable de la doctora: el servidor y las demás sesiones siguen de pie.
		doc.LoseNetwork()
		doc.FillField(clinicalencounter.MedicalHistory_.Diagnostic, "Gastritis")
		doc.ChooseFiles(clinicalencounter.Attachment_.File, apptest.File{Name: "receta.pdf", Content: sampleReport})
		doc.ExpectPageText(textSavedHere) // platformd: «Saved on this device»

		// El servidor se reinicia (una actualización) mientras la doctora sigue sin red: ella no lo nota.
		app.RestartServer()
		doc.FillField(clinicalencounter.MedicalHistory_.Prescription, "Omeprazol 20mg, 1 cápsula cada 12 horas por 14 días")
		doc.ExpectPageText(textSavedHere)

		// Vuelve la red: converge solo, sin que la doctora haga nada.
		doc.RegainNetwork()
		doc.ExpectPageText(textAllSynced) // platformd: «All synced»

		// Desde otro equipo, que nunca tuvo la copia cifrada local, se lee tal cual: el servidor siempre puede
		// entregar la ficha (Ley 20.584 art. 13; S1 de SECRETS — esto NO es cifrado de punta a punta).
		other := app.NewSessionOnAnotherDevice()
		g.SignIn(other, "12345678-5", "Dra. Ana Rojas")
		other.OpenScreen(encounterui.ID)
		other.Find(clsSsOption).WithText("Pedro Pérez").Click()
		other.ExpectPageText("Gastritis")
		other.ExpectPageText("Omeprazol 20mg, 1 cápsula cada 12 horas por 14 días")
	},
}
```

Declarar junto a las demás constantes de texto del paquete (mismo archivo o `given.go`, a elección de quien
ejecuta, pero sin duplicar si ya existen):
```go
var (
	textSavedHere = lang.Translate("Saved on this device").String() // ya en diccionario (platformd D10): no agregar clave
	textAllSynced = lang.Translate("All synced").String()
)
```
`lang` se importa como `"webtyp.com/lang"` (ya usado en `given.go`).

Si `NewSessionOnAnotherDevice` salta el test (`t.Skip`) por falta de dirección de red en la máquina que corre
`gotest`, es un resultado esperado de ese entorno, no un error del plan: no lo adaptes a `NewSession()` (perdería
el punto de la prueba — otro equipo, sin copia local).

### Etapa 2 — registrar la historia
En `clinical_encounter/stories/given.go`, agregar `OfflineCutAndServerRestartStillConverge` a la lista `All`.

### Etapa 3 — documentación
En `clinical_encounter/docs/UI.md:133`, cambiar «Historias: H-ENCOUNTER-01 a 09 (`stories/`)» por «H-ENCOUNTER-01 a
10».

## Delivery check
- `gotest` en verde en `veltylabs/modules/clinical_encounter` (compila; esta historia no corre aquí, solo se
  compila como parte del paquete `stories`).
- `go test -tags stories -run TestStories/H-ENCOUNTER-10 ./tests/` en verde en `veltylabs/mjosefa-cms` (con
  `replace` locales hacia `clinical_encounter` si aún no está publicado).
- `git diff --stat main` en `clinical_encounter` lista exactamente: `stories/h_encounter_10_offline_cut.go`,
  `stories/given.go`, `docs/UI.md`.

| Etapa | Repo | Qué | Estado |
|---|---|---|---|
| 1 | `clinical_encounter` | `stories/h_encounter_10_offline_cut.go` (historia H-ENCOUNTER-10) | ⬜ |
| 2 | `clinical_encounter` | `stories/given.go`: agregar a `All` | ⬜ |
| 3 | `clinical_encounter` | `docs/UI.md`: rango de historias 01 a 10 | ⬜ |
