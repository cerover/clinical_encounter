# clinical_encounter
<img src="docs/img/badges.svg">

Contexto de gestión de encuentros clínicos para el ecosistema Velty.

## ¿Por qué existe?

Este módulo gestiona la historia clínica y las visitas de pacientes, permitiendo crear y gestionar encuentros, suministros médicos y atención en salud.

## Antes de comenzar

Este módulo exporta su pantalla de navegador bajo `ui/` y datos de demostración bajo `seed/`:

- `ui.ID`: `"clinical_encounter"`
- `ui.Label`: `"Historial Clínico"`
- `ui.Browser(caller, ids, tenantID, userID)`: devuelve el `platformd.UIModule` para el navegador.
- `seed.Load(module, upstream)`: puebla visitas de demostración utilizando los propios métodos del módulo.
- adenda (D28): `AddendumModel` permite agregar notas a una ficha ya completada.
- sin conexión: `SyncTables`, `SyncDaily`, `SyncRules` definen lo que baja al equipo del profesional.

Ejecute `webtyp` en la raíz del repositorio para abrir la demostración — en el navegador, en memoria, sin inicio de sesión.

## Guía paso a paso

El método `ImportVisit` permite importar una visita cerrada de un sistema previo con sus fechas reales (`AttentionAt`, `StartedAt`, `FinishedAt`). No usa la fecha actual "now", evitando que el historial de visitas pasadas aparezcan cerradas el día de la importación.

Ejemplo:
```go
v, err := enc.ImportVisit(MedicalHistory{
    Id: "8000000000000000005", TenantId: t, PatientId: p, DoctorId: d, AttentionAt: at,
    Reason: "control", PatientNameSnapshot: "Ana", PatientRutSnapshot: "12345678-5",
    DoctorNameSnapshot: "Dra. Pérez"
})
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

`ImportEndoscopyReport` guarda el informe de una panendoscopía antigua bajo su ficha (`FormKind: FormPanendoscopy`), con el
texto tal como llega.

`ImportServiceForm` asigna el formulario que abre un servicio; si ya tiene uno, lo respeta.

```go
f, err := enc.ImportServiceForm(ServiceForm{TenantId: t, ServiceId: "svc-panendoscopia", FormKind: FormPanendoscopy})
```

## Mapa de documentación

- [Arquitectura (ARCHITECTURE.md)](docs/ARCHITECTURE.md)
- [Pruebas (TESTS.md)](docs/TESTS.md)
- [UI (UI.md)](docs/UI.md)