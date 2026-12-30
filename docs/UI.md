# clinical_encounter — cómo debería funcionar la agenda del doctor

Este módulo es la ficha clínica (`medical_history`): lo que el doctor escribe
durante y después de atender a un paciente. Este README documenta cómo
funciona "qué paciente estoy atendiendo" — ya implementado — para que quede
una sola fuente de verdad y no se repita el error de diseño que motivó este
documento (ver "Error de diseño descartado" abajo).

## La idea

El doctor NUNCA busca un paciente. Abre su agenda del día y ve únicamente los
pacientes que tienen una **reserva** con él para hoy — el mismo
principio que ya aplica `webtyp/app-demo/modules/medicalhistory` (demo de
referencia, con datos falsos) pero con datos reales:

```
appointment_booking.list_reservations_by_staff(staff_id, from=hoy, to=hoy)
    → cada reserva trae dónde está el paciente
    → para cada reserva: patient_directory.get_patient(reservation.client_id)
    → picker: "09:00  Juan Pérez  12.345.678-9"
```

Seleccionar una fila del picker:
1. Filtra la lista de fichas al historial de ESE paciente
   (`clinical_encounter.list_medical_history` con `patient_id`).
2. Pre-llena `patient_id`, `patient_name_snapshot` y `patient_rut_snapshot`
   en el formulario de "nueva ficha" — el doctor no vuelve a escribir un dato
   que el sistema ya sabe.

`doctor_id` / `doctor_name_snapshot` / `doctor_specialty_snapshot` se
resuelven una sola vez al construir la vista, buscando en
`staff_manager.list_staff` la fila cuyo `user_id` coincide con el usuario
autenticado (`auth.OpMe` → `profile.Id`) — el doctor tampoco escribe su
propio nombre.

## Por qué el picker no puede ser síncrono contra el servidor

`view.Presenter.Filter(term string) []view.Item` es **síncrono** —
`crudview` lo llama directamente para redibujar la lista
(`v.list.SetItems(v.Presenter.Filter(term))`). Una llamada de red real
(`router.Caller.Call`) es asíncrona por contrato, y no existe combinación de
canal + espera que la vuelva síncrona sin bloquear el event loop del
navegador — WASM en el navegador es de un solo hilo cooperativo; bloquear
dentro de un callback ya en curso lo cuelga en silencio (sin panic, sin log).
La única excepción documentada en este repo es `config/client.go`'s
`auth.OpMe`, y es legal únicamente porque corre en `main()`, ANTES de que el
event loop arranque — no aplica aquí, porque el picker vive dentro de un
callback de render que sí corre después.

La solución (igual patrón que `appointment_booking/bookingview.go`'s
`freeSlotsCache`): **pre-cargar todo el historial de cada paciente de la
agenda al construir la vista**, una sola vez, antes de que el picker exista.
El día de un doctor es acotado (unas decenas de pacientes como mucho), así
que N llamadas de red al abrir el módulo es aceptable; `Filter(term)` después
solo hace un scan lineal sobre datos ya en memoria — ninguna llamada de red
dentro de `Filter`.

## ~~Gap~~ RESUELTO 2026-09-23: crudview siembra el borrador nuevo

`newAction()` limpiaba el formulario y llamaba a `OnNew func()` — sin
argumentos y sin acceso al formulario — así que la app no tenía dónde inyectar
nada. Era un hueco del framework, no de esta app, y se cerró ahí y no con un
parche local. `crudview.Config.NewRecord` (layout v0.2.52) cerró el hueco: es una fábrica que
devuelve el registro con el que arranca el "+". Acá se cablea con el paciente
que el picker dejó elegido más el doctor de la sesión, así que la ficha nueva
nace con `patient_id`, nombre, RUT, `doctor_id`, nombre y especialidad ya
puestos. Esos campos son `model.Text()` (sin widget): el formulario no los
muestra, porque el profesional nunca los llena; el paciente se ve arriba, en el
selector, y la fila de la ficha dice el doctor.

## Bug ya corregido: `attention_at`

`MedicalHistoryModel.attention_at` es `model.Int()` (no `input.*`), así que
`webtyp/form` nunca lo dibuja — toda ficha nueva llegaba al servidor con
`AttentionAt == 0`. `CreateVisit` lo rechazaba (`ErrMissingArgs`), lo que
significaba que el botón "+" de este módulo **nunca guardaba nada** en
producción. Corregido en `veltylabs/clinical_encounter` v0.1.9: `AttentionAt`
por defecto es `time.Now()` — una atención se crea porque está pasando ahora,
no es un dato que el doctor deba escribir.

## La pantalla hoy (2026-12-09)

Dos zonas, sin pestañas. **Izquierda**, la ficha elegida; **derecha**, el selector
del paciente de la agenda y la lista de sus fichas (la más reciente elegida al
cambiar de paciente).

- **Formulario mínimo:** motivo, diagnóstico, prescripción y «Adjuntos». «Estado»
  es el avance de la atención (`const.go`) y lo mueve el sistema; `cie10_code` es
  `model.Text()` y volverá solo con la licencia médica electrónica, elegido de un
  catálogo con buscador (de dónde sale el catálogo se decide con ese módulo).
  Un borrador nuevo incompleto no avisa «No se pudo guardar»: se guarda solo al
  quedar completo y cada campo muestra su error (`crudview.autoSaveAction`).
- **«Adjuntos»** (hija `attachment` con `ShownInParentForm`): un solo control. Primero
  las casillas «Cámara» (ámbar y «Cerrar cámara» mientras está encendida; solo si
  el equipo tiene cámara) y «Archivo» (clip; también se sueltan archivos encima, la
  zona se marca en ámbar); después las miniaturas, **de la más nueva a la más
  antigua**. Cada archivo en camino es una miniatura que «respira» hasta que el
  servidor responde. La cámara del campo toma calidad completa porque el campo lo
  declara (`input.ScanFile(25 << 20).KeepsFullQuality()`).
- **Visor dentro de la ficha**, fijo sobre las miniaturas, como máximo media
  pantalla: tocar una miniatura la abre ahí (PDF con sus páginas, foto con zoom) y
  la marca en ámbar; «Cámara» muestra ahí la imagen en vivo con el disparo redondo
  abajo y el glifo del joystick arriba a la izquierda (cualquier botón toma la foto).
  La cámara **sigue en vivo** tras cada foto (una panendoscopía lleva varias). La
  barra del visor: − + imprimir ⛶ ✕; al abrirse se desplaza solo a la vista.
- **Quitar con ✕** solo mientras la atención está abierta y el paciente es de la
  agenda de hoy (`model.Definition.StaffAlsoDeletes` en `attachment` + regla Delete
  del módulo). Quien no puede borrar no ve la ✕; quien no puede crear no ve la zona
  (`view.BrowserDeps.Can` → `crudview.Config.Can`).
- **El servicio reservado decide el formulario** (`service_form`): una reserva de
  Panendoscopía abre el **informe** en lugar de motivo, diagnóstico y prescripción.
  Elegir la reserva abre el informe con la plantilla del examen normal (indicación =
  el motivo) sin guardar nada; el primer cambio crea la ficha y su informe, y desde
  ahí cada cambio se guarda solo (D30). Toda ficha guardada ofrece el mosaico
  «Receta» (desde la prescripción, D29) y la de panendoscopía además «Informe»,
  junto a «Cámara» y «Archivo»: dibujan el PDF en el visor con las fotos de la
  ficha y lo vuelven a dibujar con cada cambio
  (`crudview`: `OneRowPerParent`, `view.PrintableRecord`, `BrowserDeps.Documents`).
- **Selector del paciente:** nombre y edad, debajo «hora · RUT», y a la derecha una palabra que dice dónde está:
  «No ha llegado», «En espera», «En atención», «Atendida», «No asistió» o «En conflicto». Solo una en conflicto no se
  elige (se resuelve en recepción).
- **Atención:** elegir un paciente deja su reserva «En atención», haya marcado recepción la llegada o no. Al elegir a
  otro, la anterior queda «Atendida» si se escribió una ficha; si solo se miró, vuelve a como estaba. Del último
  paciente del día se encarga el cierre del día de `appointment_booking`. La pantalla guarda el aviso como un registro
  `attention` (paso `START` o `LEAVE`), que funciona sin conexión.
- **Periféricos:** el menú de la persona ofrece «Periféricos · Probar» en toda app
  con cámara: cámara, joystick, contadores grandes y la última captura, sin guardar
  nada (`components/peripheralcheck`, `layout/app/peripherals.go`).

## La demo

`seed.Demo.Cases` trae un caso por profesional, elegido con `?case=N` o desde el
menú de la persona: «Medicina general» (Dra. Soto), «Box de gastroscopía»
(Dr. Rojas; cámara y joystick simulados: la tecla J es el botón; Juan Pérez viene
con una reserva de Panendoscopía) y «Recepción»
(no es médico). Cada caso trae un registro por situación: paciente sin fichas, con
fichas sin adjuntos, con adjuntos, paciente que no figura como llegado. `tests/demo_test.go` abre
cada caso (`demotest.EveryCase`). Historias: H-ENCOUNTER-01 a 10 (`stories/`).

## Error de diseño descartado

Una iteración anterior de este trabajo propuso un buscador de paciente por
RUT (reutilizando `patient_directory.find_patient_by_rut`). Es el patrón
equivocado: obliga al doctor a escribir algo que el sistema ya sabe por la
reserva confirmada. El diseño correcto es agenda-primero, cero búsqueda —
documentado arriba.
