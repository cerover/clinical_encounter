---
PLAN: "test: historia H-SYNC-01, versión mínima del corte de red y reinicio del servidor (OFFLINE F4·7, D31)"
---

> Lee AGENTS.md en la raíz del repo antes de cualquier cambio.
> Termina por tu cuenta: ejecuta todas las etapas en orden, corre el delivery check al final y no pauses para pedir
> permiso ni reportar avances intermedios. Haz commit tras cada etapa y nunca uses `git reset`, `git restore`,
> `git checkout -- <file>` ni `git stash` sobre tu propio trabajo.

## Contexto
`OFFLINE_FIRST_MASTER_PLAN.md` (D7, D31) pide **dos** historias de punta a punta para la misma garantía (nada se
pierde por falta de red ni por una caída o actualización del servidor): **H-SYNC-01**, la versión mínima (un solo
campo de texto, sin adjuntos ni receta), y **H-ENCOUNTER-10**, la variante real y completa (ya con plan escrito en
`clinical_encounter/docs/PLAN_STORY_H_ENCOUNTER_10.md`). El dueño decidió (P15 → B, D31) que H-SYNC-01 no crea un
módulo nuevo: se cumple con el mismo `clinical_encounter`, el único módulo con `browser.Module.LocalScreens: true`
hoy (D26), usando solo `MedicalHistory_.Reason`. Las dos historias son independientes entre sí: este plan no
depende de que H-ENCOUNTER-10 esté ejecutada primero, y viceversa; ambas pueden despacharse en paralelo.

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
| `clinicalencounter.MedicalHistory_.Reason` | campo `string`, `DB: &model.FieldDB{EncryptedOnDevice: true}` | `clinical_encounter/definition.go:27` |

Si una firma real difiere de esta tabla, detente y repórtalo; nunca la adaptes adivinando.

## Ecosystem search
- Primitivas de corte de red y reinicio de servidor: **reusar** `webtyp/apptest` (`LoseNetwork`, `RegainNetwork`,
  `RestartServer`, `NewSessionOnAnotherDevice`), ya publicadas en F0/F1a (D8).
- Armado de la agenda del día y la sesión de la doctora: **reusar** `setUpDoctorWithTodaySchedule` y `g.SignIn` de
  `clinical_encounter/stories/given.go`, ya usados por `H-ENCOUNTER-08` y por el plan de `H-ENCOUNTER-10`.
- Mensajes de burbuja («Guardado en este equipo», «Todo sincronizado»): **reusar** las constantes ya traducidas de
  `webtyp/layout/platformd/sync.go` (D10); ninguna palabra nueva al diccionario. Si el plan de H-ENCOUNTER-10 ya
  declaró `textSavedHere`/`textAllSynced` en el paquete `stories` al ejecutarse primero, reusar esas variables en
  vez de declararlas de nuevo (quien ejecute este plan después revisa el paquete antes de duplicar).

## Design gate (`api-design`)
No agrega superficie pública: una historia nueva en un paquete que ya existe, con piezas que ya existen; D31 ya
cerró la única decisión de diseño (qué módulo usa). Mismo razonamiento de «cero deuda» que D31: ningún archivo ni
módulo nuevo.

## Etapas

### Etapa 1 — `clinical_encounter/stories/h_sync_01_offline_minimal.go`
Nuevo archivo, mismo patrón que `h_encounter_08_attachments.go` y el plan de `H-ENCOUNTER-10` (build tag
`//go:build !wasm`, paquete `stories`).

```go
var MinimalOfflineCutAndServerRestartConverge = apptest.Story[Given]{
	ID:   "H-SYNC-01",
	Says: "Lo mínimo: un corte de red y un reinicio del servidor mientras se escribe un solo campo no pierden " +
		"nada; «Guardado en este equipo», al volver la red converge solo y el dato llega al servidor, visto desde otra sesión (D7, D31)",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)
		today := setUpDoctorWithTodaySchedule(admin, g)
		g.AddPatient(admin, "19888777-3", "Jorge Muñoz")
		g.BookSlot(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas", today, "11:00",
			"19888777-3", "Jorge Muñoz", true)

		doc := app.NewSession()
		g.SignIn(doc, "12345678-5", "Dra. Ana Rojas")
		doc.OpenScreen(encounterui.ID)
		doc.Find(clsSsOption).WithText("Jorge Muñoz").Click()

		// Se corta el cable de la doctora: el servidor y las demás sesiones siguen de pie.
		doc.LoseNetwork()
		doc.FillField(clinicalencounter.MedicalHistory_.Reason, "Control rutinario")
		doc.ExpectPageText(textSavedHere) // platformd: «Saved on this device»

		// El servidor se reinicia (una actualización) mientras la doctora sigue sin red: ella no lo nota.
		app.RestartServer()
		doc.ExpectPageText(textSavedHere)

		// Vuelve la red: converge solo, sin que la doctora haga nada.
		doc.RegainNetwork()
		doc.ExpectPageText(textAllSynced) // platformd: «All synced»

		// Desde otro equipo, que nunca tuvo la copia cifrada local, se lee tal cual: el servidor siempre puede
		// entregar la ficha (Ley 20.584 art. 13; S1 de SECRETS — esto NO es cifrado de punta a punta).
		other := app.NewSessionOnAnotherDevice()
		g.SignIn(other, "12345678-5", "Dra. Ana Rojas")
		other.OpenScreen(encounterui.ID)
		other.Find(clsSsOption).WithText("Jorge Muñoz").Click()
		other.ExpectPageText("Control rutinario")
	},
}
```

`textSavedHere`/`textAllSynced` (`lang.Translate(...).String()` sobre las claves ya existentes en `platformd`): si
el plan de `H-ENCOUNTER-10` se ejecutó antes y ya las declaró en el paquete, reusarlas; si no, declararlas aquí
igual que en ese plan — nunca las dos veces.

Si `NewSessionOnAnotherDevice` salta el test (`t.Skip`) por falta de dirección de red en la máquina que corre
`gotest`, es un resultado esperado de ese entorno, no un error del plan.

### Etapa 2 — registrar la historia
En `clinical_encounter/stories/given.go`, agregar `MinimalOfflineCutAndServerRestartConverge` a la lista `All`.

### Etapa 3 — documentación
En `clinical_encounter/docs/UI.md:133`, el rango de historias queda «H-ENCOUNTER-01 a 10, H-SYNC-01» (si
`H-ENCOUNTER-10` ya se ejecutó y dejó el rango en «01 a 10», solo agregar «, H-SYNC-01»; si no, deja ambas
anotaciones consistentes con lo que de verdad existe en `stories/` al terminar esta etapa).

## Delivery check
- `gotest` en verde en `veltylabs/modules/clinical_encounter` (compila; esta historia no corre aquí, solo se
  compila como parte del paquete `stories`).
- `go test -tags stories -run TestStories/H-SYNC-01 ./tests/` en verde en `veltylabs/mjosefa-cms` (con `replace`
  locales hacia `clinical_encounter` si aún no está publicado).
- `git diff --stat main` en `clinical_encounter` lista exactamente: `stories/h_sync_01_offline_minimal.go`,
  `stories/given.go`, `docs/UI.md` (y, solo si las declaró aquí, las constantes de texto).

| Etapa | Repo | Qué | Estado |
|---|---|---|---|
| 1 | `clinical_encounter` | `stories/h_sync_01_offline_minimal.go` (historia H-SYNC-01) | ⬜ |
| 2 | `clinical_encounter` | `stories/given.go`: agregar a `All` | ⬜ |
| 3 | `clinical_encounter` | `docs/UI.md`: rango de historias | ⬜ |
