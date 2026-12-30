# Arquitectura de Clinical Encounter

## Alcance del dominio

`clinical_encounter` es el propietario del registro de la visita médica para el ecosistema Velty: el historial de las
atenciones de un paciente (`MedicalHistory`) y los argumentos para abrir uno nuevo (`CreateVisitArgs`). Es
la fuente de verdad de la que otros módulos leerían si necesitaran el historial de visitas de un paciente — ningún
otro módulo lo lee o escribe hoy.

## Entidades Principales

- **`MedicalHistory`** (tabla `medical_history`): una fila por visita de paciente. Identidad (`Id`,
  `PatientId`, `DoctorId`, opcional suave `ReservationId`), estado FSM (`Status`, ver abajo),
  programación (`AttentionAt` — marca de tiempo Unix, fecha y hora unificadas), contenido clínico (`Reason`,
  `Diagnostic`, `Prescription`, `Cie10Code`), tiempo (`StartedAt`, `FinishedAt`), capturas inmutables
  en el tiempo tomadas en la creación de la visita (`PatientNameSnapshot`, `PatientRutSnapshot`,
  `DoctorNameSnapshot`, `DoctorSpecialtySnapshot`) para que el registro se lea correctamente aunque el perfil del
  paciente/doctor cambie después, y `UpdatedAt`. No contiene widgets de interfaz de usuario — se muestra,
  nunca se edita a través de un formulario de forma directa.
- **`CreateVisitArgs`**: los argumentos de transporte para abrir un nuevo `MedicalHistory` — los mismos campos
  clínicos menos `Status`/`StartedAt`/`FinishedAt`/`Cie10Code`/`UpdatedAt` (asignado por el servidor o aún
  no recopilado en el momento de la creación). `CreateVisitArgs.Id` es generado por el llamador. Repetir la creación con el mismo ID devuelve la visita guardada. Cada campo tiene un widget UI (`input.Text()`/
  `input.Number()`/`input.Textarea()` para `Diagnostic`/`Prescription`) para que un formulario renderizado
  por `webtyp/form` nunca esté vacío silenciosamente.

- **`ServiceForm`** (tabla `service_form`): qué formulario abre la reserva de un servicio (`ServiceId` → `FormKind`,
  `const.go`: `FormConsultation`, `FormPanendoscopy`). Un servicio sin fila abre la consulta (`service_form.go`,
  `formOf`). La regla de crear ficha y `CreateVisit` fijan `FormKind` y `AttentionDate` (el día en la zona de la
  instalación) desde el servidor (`fillServerFields`); la agenda (`MyAgendaResult`) trae el `FormKind` de cada reserva.
- **`EndoscopyReport`** (tabla `endoscopy_report`): el informe de panendoscopía, uno por ficha
  (`medical_history_id` con `ShownInParentForm` y `OneRowPerParent`). La ficha decide si lo muestra
  (`(*MedicalHistory).ShowsChild`: solo con `FormKind` panendoscopía) y entonces sus campos reemplazan motivo,
  diagnóstico y prescripción. La regla de crear lo empieza con la indicación (el motivo de la ficha) y el examen normal
  de cada órgano (`StartFrom`, `model.StartsFromParent`: la misma plantilla en el cliente y en la regla); crear y cambiar piden una ficha abierta de la agenda (`canChangeVisit`),
  leer pide una ficha (`ErrNeedsVisit`). `Document(parent, photos)` es el documento imprimible
  (`view.PrintableRecord`, `endoscopy_report.go`): datos del paciente desde las capturas de la ficha, el informe y
  las fotos en grilla (`FirstPagePhotos`, `PhotoColumns`); el membrete lo pone la app (`document.Letterhead`). Reemplaza
  al módulo `clinical_report` (D26). La ficha imprime su **receta** (`prescription.go`: `MedicalHistory.Document`,
  desde la prescripción de la ficha, D29); un documento con datos que la ficha no tiene es una entidad hija propia.

## El Visit FSM (`const.go` — no modificado por esta migración)

`const.go` declara el ciclo de vida alineado con FHIR como simples constantes de cadena — este módulo no
toca ese archivo, solo se construye sobre este:

```go
StatusCreated    = "created"     // agendado, aún no en clínica
StatusArrived    = "arrived"     // paciente registrado en recepción
StatusTriaged    = "triaged"     // enfermera tomó signos vitales, esperando al doctor
StatusInProgress = "in_progress" // doctor comenzó la consulta
StatusCompleted  = "completed"
StatusCancelled  = "cancelled"
```

`MedicalHistory.Status` contiene uno de estos. Al momento de escribir esto `const.go` declara sólo el
conjunto `Status*` — no hay un grupo de constantes `Event*` y no hay tabla de transición (`visitTransitions`) en
el repo; un doc previo referenció a una pero no existe en el código. `CreateVisit` es el único método
que asigna un estado hoy (`StatusCreated`, en la creación) — no existen métodos de transición
(arrive/triage/start/complete/cancel) aún. Por consiguiente, `router.OpModule` en este módulo expone
solo las operaciones respaldadas por métodos reales (create/list/get) — no inventa operaciones de transición para
estados FSM que no tienen lógica de negocios correspondiente aún. Añadir ésos es un cambio a futuro, separado.

## La atención y la reserva

La ficha le dice al módulo de reservas dónde está el paciente, por la interfaz `StaffAgenda` (`Deps.Agenda`). La
pantalla crea un registro `attention` y su regla llama:

- `START` → `StartCare`: la reserva pasa a «En atención», haya llegado o no el paciente.
- `LEAVE` → `LeaveCare`: «Atendida» si hay una ficha de esa reserva; si no, vuelve al estado que tenía.

Es un registro, y no una llamada directa, para que funcione sin conexión: se guarda en el equipo y se reenvía.

## Patrones

- **Arnés de módulo reusable**: el módulo está acoplado solo a contratos publicados, no a infraestructura
  concreta — ver `AGENTS.md` (esta raíz del repo) para la lista blanca/lista negra completa:
    - `orm.DB` para el almacenamiento (agnóstico al backend — envuelve cualquier `storage.Conn` que la app inyecte).
    - `ddl.Sync` (sobre `db.RawConn()`, protegido por una aserción de tipo `ddl.Compiler`) para la
      migración del esquema propia del módulo con `Sync` (crea lo que falta y agrega columnas nuevas).
    - `router.OpModule` (`ModelName()` + `MountOps(reg router.OpRegistry)`) para el transporte — el
      módulo nunca importa `webtyp/mcp` y nunca implementa `router.Router`/`router.APIModule`.
    - `model.IDGenerator` para la identidad (`Deps.IDs`, requerido).
    - `events.Publisher` para actualizaciones orientadas a eventos (`Deps.Publisher`, opcional — `nil` deshabilita
      la publicación silenciosamente). La propia interfaz `EventPublisher` de este módulo (previamente en
      `publish.go`) está retirada en favor de este contrato.
    - `view.Presenter` (`NewView(caller router.Caller) view.Presenter`) para UI, construido solo con
      `view`+`model`+`router` — la aplicación elige el renderizador. Reemplaza al paquete anterior `web/`,
      que construía una UI concreta `webtyp/dom` + `webtyp/layout/twocolumns` directamente dentro del
      módulo y es eliminado — ver `docs/PLAN.md` Etapa 0/4 para el historial completo de reconciliación.
    - Las pruebas corren contra `storage/mem` (`orm.New(mem.New())`), nunca un driver concreto, y nunca un
      fake hand-rolled `orm.Executor`/`orm.Compiler` (el retirado paquete `web/mockdb` hizo esto
      redundantemente — `storage/mem` es el equivalente upstream mantenido).
- **Campos Snapshot, no live joins**: los campos `*Snapshot` en `MedicalHistory` congelan la identidad
  del paciente/doctor en el momento de la creación de la visita. Este módulo nunca consulta a una tabla
  `patient`/`doctor` — esos pertenecen a otros módulos que este no importa.
- **Sin campo multi-tenant hoy**: a diferencia de `service_catalog`, `MedicalHistory`/`CreateVisitArgs`
  no llevan campo `TenantId` en el esquema actual. Esta migración porta las columnas existentes mecánicamente
  (misma tabla, mismas columnas, mismo comportamiento) y no agrega uno — ver `docs/PLAN.md` Etapa 1. Si
  este módulo necesita aislamiento de tenant después, eso es un cambio de esquema explícito y separado, no un
  efecto secundario de la migración de arnés.

## Ops (mediante `MountOps`)

| Op | Acción | Recurso | Descripción |
|---|---|---|---|
| `create_visit` | `c` | `medical_history` | Crear una nueva visita desde `CreateVisitArgs` — asigna `Status = StatusCreated`. Responde 409 con `ErrIdTaken` por colisión de ID. |
| `get_medical_history` | `r` | `medical_history` | Obtener un registro de visita por ID |
| `list_medical_history` | `r` | `medical_history` | Listar el historial de visitas de un paciente (paginado y buscado en el servidor) |

No existen operaciones de transición de estado (`arrive`/`triage`/`start`/`complete`/`cancel`) aún — ver "El Visit
FSM" arriba. Añadirlas es un cambio a futuro con su propio plan, una vez que existan los métodos `*Module`
correspondientes.

## Importar historia

El método `ImportVisit` permite importar una visita cerrada de un sistema previo con sus fechas reales (`AttentionAt`, `StartedAt`, `FinishedAt`). No usa la fecha actual "now", evitando que el historial de visitas pasadas aparezcan cerradas el día de la importación.

Ejemplo:
```go
v, err := enc.ImportVisit(MedicalHistory{Id: "8000000000000000005", TenantId: t, PatientId: p,
	DoctorId: d, AttentionAt: at, Reason: "control", PatientNameSnapshot: "Ana", PatientRutSnapshot: "12345678-5",
	DoctorNameSnapshot: "Dra. Pérez"})
```


`ImportAttachment` guarda el **enlace** a un adjunto antiguo (foto o PDF) cuyo archivo ya está en la carpeta de
archivos de la app (`FILES_LOCATION`): no copia el archivo ni lo guarda en la base, solo su ruta dentro de esa carpeta.
Le da su número en la ficha y la ficha suma uno a sus adjuntos; repetir no duplica, y un adjunto nunca cambia de ficha
(`ErrAttachmentIdTaken`).

```go
a, err := enc.ImportAttachment(Attachment{
    Id: "1705189100000000000.1", TenantId: t, MedicalHistoryId: "1705189083340000000.1",
    File: "patientcare/panendoscopia/1705189083340000000.1/1705189100000000000.1.jpg",
    FileType: "image/jpeg", CreatedAt: at,
})
```

`ImportEndoscopyReport` guarda el informe de una panendoscopía antigua bajo su ficha, importada antes con `FormKind:
FormPanendoscopy`. Guarda el texto tal como llega: lo vacío queda vacío, nunca con el examen normal que se escribe solo al
atender. Hay un informe por ficha; repetir lo actualiza. `ReportOf(visitID)` lo devuelve para comprobarlo.

```go
r, err := enc.ImportEndoscopyReport(EndoscopyReport{TenantId: t, MedicalHistoryId: "1705189083340000000",
	Indication: "Dispepsia", Esophagus: "Mucosa normal.", UreaseTest: true, Conclusion: "Gastritis leve"})
```

`ImportServiceForm` deja asignado el formulario que abre un servicio (`service_form`) al cargar los datos: sin esa fila la
reserva abre la consulta. Si el servicio ya tiene formulario lo respeta, así que repetir la carga no pisa lo que la
administradora eligió en «Formulario por servicio».

```go
f, err := enc.ImportServiceForm(ServiceForm{TenantId: t, ServiceId: "svc-panendoscopia", FormKind: FormPanendoscopy})
```

## Agregar el formulario de otra especialidad

El formulario lo elige el **servicio reservado**, no el doctor: el mismo gastroenterólogo atiende una panendoscopía (informe)
y una consulta (ficha básica). Un formulario nuevo son estas piezas, sin otro módulo ni otra pantalla:

1. Una tabla hija de la ficha en `definition.go`, como `EndoscopyReportModel` (`ShownInParentForm`, `OneRowPerParent`).
2. Su plantilla (`StartFrom`) y su documento (`DocumentName`, `Document`), como en `endoscopy_report.go`.
3. Una constante `Form*` en `const.go`, aceptada en `knownForm`, y su caso en `(*MedicalHistory).ShowsChild`.
4. Su texto en `ui.FormLabel` y su opción en `serviceFormsScreen`.
5. Su tabla en `migrate/` y en las reglas de `sync.go`, para que funcione sin conexión.

## De dónde sale el informe de panendoscopía

- **Secciones y términos:** WEO [MST 3.0](https://worldendo.org/resources/minimal-standard-terminology); la forma de los datos
  sigue a FHIR `DiagnosticReport`. El texto normal de cada órgano es el de Pa100T.
- **12 fotos en la primera hoja:** los 10 puntos fijos de la norma ESGE
  ([2001](https://www.thieme-connect.de/products/all/doi/10.1055/s-2001-42537)) más 2 hallazgos.
- **Rearmar el PDF en cada cambio es barato:** con 12 fotos JPEG de 800×600 toma 7–10 ms nativo y pesa unos 3,4 MB (medido el
  2026-12-04 en `webtyp/pdf`; no se midió en el navegador). La espera de 0,5 s evita recargar el visor a cada tecla.

## Ejemplo de Raíz de Composición

```go
enc, _ := clinicalencounter.New(db, clinicalencounter.Deps{
    Zone:      zone,           // time.Zone de la instalación; obligatoria (ErrZoneRequired)
    Publisher: eventPublisher, // events.Publisher, nil deshabilita publicación
})
enc.MountOps(opRegistry) // router.OpRegistry
view := enc.NewView(caller) // router.Caller -> view.Presenter, renderizado por lo que la aplicación elija
```

## Fuera de Alcance

- `const.go` (constantes FSM) — descritas arriba, nunca editado por esta migración de arnés del módulo.
- `dicom.go` — actualmente un stub vacío (`package clinical_encounter`, sin código); dejado intacto.
- `clinical_encounterOld` — un directorio hermano heredado sin importadores en ninguna parte del ecosistema.
  No es parte de este repo y no debe ser leído, referenciado o migrado por ningún cambio aquí.

Las fechas que ve una persona salen de la zona de la instalación (`Deps.Zone` / `BrowserDeps.Zone`); un día guardado como clave usa las funciones UTC.
