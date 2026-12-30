| Prueba | Regla |
|---|---|
| [TestMount_MatchesDefinition](../tests/rules_test.go) | regla |
| [TestComplete_OnlyOwnProfessional](../tests/rules_test.go) | regla |
| [TestComplete_DeductsViaExternalCall](../tests/rules_test.go) | regla |
| [TestComplete_FailureStaysPending](../tests/rules_test.go) | regla |
| [TestMigrate_CreatesMedicalHistoryTable](../migrate/migrate_test.go) | regla |
| [TestMyAgenda](../tests/agenda_test.go) | regla |
| [TestView_ListPopulatesItems](../tests/conformance_test.go) | regla |
| [TestImportAttachmentLinksInOrder](../tests/import_test.go) | regla |
| [TestImportAttachmentNeverMovesToAnotherVisit](../tests/import_test.go) | regla |
| [TestImportAttachmentRejects](../tests/import_test.go) | regla |
| [TestImportAttachmentTwiceKeepsNumber](../tests/import_test.go) | regla |
| [TestImportServiceFormOpensTheReport](../tests/import_test.go) | sin formulario asignado la reserva de panendoscopía abre la consulta; importado, abre el informe |
| [TestImportServiceFormKeepsTheChosenOne](../tests/import_test.go) | repetir la importación no duplica ni pisa el formulario que eligió la administradora |
| [TestImportServiceFormRejects](../tests/import_test.go) | sin tenant, sin servicio o con un formulario que no existe, no importa |
| [TestImportEndoscopyReportKeepsTheText](../tests/import_test.go) | el informe antiguo queda tal como llegó, sin el examen normal en lo vacío; repetir actualiza y no duplica |
| [TestImportEndoscopyReportRejects](../tests/import_test.go) | sin tenant, sin ficha, con una ficha que no existe o que es consulta, no importa |
| [TestImportVisitKeepsDates](../tests/import_test.go) | regla |
| [TestImportVisitMissingReason](../tests/import_test.go) | regla |
| [TestImportVisitNoDate](../tests/import_test.go) | regla |
| [TestImportVisitNoEvent](../tests/import_test.go) | regla |
| [TestImportVisitNoSupplies](../tests/import_test.go) | regla |
| [TestImportVisitOtherPatient](../tests/import_test.go) | regla |
| [TestImportVisitTwice](../tests/import_test.go) | regla |
| [TestVisit_PatientWithoutRUT](../tests/import_test.go) | regla |
| [TestMedicalHistoryModel_HasRenderableWidgets](../tests/model_test.go) | regla |
| [TestNew_ConfigValidation](../tests/module_test.go) | regla |
| [TestListRecentPatients_DedupesByPatientMostRecentFirst](../tests/patients_test.go) | regla |
| [TestListRecentPatients_EmptyWhenNoVisits](../tests/patients_test.go) | regla |
| [TestListRecentPatients_RespectsLimit](../tests/patients_test.go) | regla |
| [TestSeedLoad](../tests/seed_test.go) | regla |
| [TestSeedLoadTwice](../tests/seed_test.go) | regla |
| [TestSeed_DemoHasOneCasePerStateReadableFromTheScreen](../tests/seed_test.go) | La demo trae un caso por estado (ficha con adjuntos, ficha sin adjuntos, sin fichas) y cada uno se lee por la misma operación y validación que la pantalla |
| [TestDemo_EveryCaseOpens](../tests/demo_test.go) | Cada caso de la demo (medicina general, box de gastroscopía con cámara y joystick simulados, recepción) abre y muestra sus pantallas en el navegador |
| [TestSentinelErrorTexts](../tests/sentinels_test.go) | regla |
| [TestStage3_SupplyRules](../tests/supply_test.go) | regla |
| [TestStage4_SupplyOperations](../tests/supply_test.go) | regla |
| [TestCreateVisit_DefaultsAttentionAtToNow](../tests/visit_test.go) | regla |
| [TestCreateVisit_HappyPath](../tests/visit_test.go) | regla |
| [TestCreateVisit_MissingArgs](../tests/visit_test.go) | regla |
| [TestCreateVisit_MissingRequiredArgs](../tests/visit_test.go) | regla |
| [TestCreateVisit_RetryCollision](../tests/visit_test.go) | regla |
| [TestCreateVisit_RetryIdempotency](../tests/visit_test.go) | regla |
| [TestGetVisit_NotFound](../tests/visit_test.go) | regla |
| [TestGetVisit_TenantIsolation](../tests/visit_test.go) | regla |
| [TestListVisitsByPatient](../tests/visit_test.go) | regla |
| [TestAgendaChange_NotifiesTheDoctor](../tests/agenda_test.go) | Cambio de agenda notifica al profesional |
| [TestAttendable](../tests/agenda_test.go) | El profesional atiende aunque falte la llegada; solo una reserva en conflicto o anulada no abre la ficha |
| [TestAttention_LeaveIsAttendedOnlyWithAVisit](../tests/attention_test.go) | Salir de un paciente cuenta como atendido solo si quedó ficha de su reserva |
| [TestAttention_UnknownStepIsRejected](../tests/attention_test.go) | Un paso desconocido se rechaza y no toca la agenda |
| [TestAttachment_AddedToAnOpenVisit](../tests/attachment_test.go) | Un PDF subido a una ficha abierta queda como adjunto de esa ficha, con tipo y tamaño leídos de los bytes |
| [TestAttachment_ClosedVisitRefusesIt](../tests/attachment_test.go) | Una ficha cerrada rechaza el adjunto con ErrVisitClosed |
| [TestAttachment_RefusedTypeIsNotStored](../tests/attachment_test.go) | Un archivo de tipo no permitido no se guarda |
| [TestAttachment_ListNeedsAVisit](../tests/attachment_test.go) | Listar adjuntos sin ficha responde ErrNeedsVisit |
| [TestAttachment_RemovedWhileTheVisitIsOpen](../tests/attachment_test.go) | Mientras la ficha está abierta, la ✕ quita el adjunto |
| [TestAttachment_ClosedVisitKeepsIt](../tests/attachment_test.go) | Cerrada la atención, el adjunto queda y la ✕ responde ErrVisitClosed |
| [TestAttachment_NumberedInItsVisitAndCounted](../tests/attachment_test.go) | cada adjunto lleva su número en la ficha (1, 2, 3…), el de uno quitado no se reutiliza, y la ficha cuenta sus adjuntos para la lista (D14, D33) |
| [TestMigrate_CreatesReportAfterMedicalHistory](../migrate/migrate_test.go) | el informe se crea después de la ficha a la que apunta; service_form existe |
| [TestFormKind_TheBookedServiceChoosesTheForm](../tests/endoscopy_report_test.go) | el servicio reservado (service_form) decide el formulario; solo la panendoscopía muestra el informe |
| [TestFormKind_UnknownFormIsRefused](../tests/endoscopy_report_test.go) | service_form solo acepta formularios que existen |
| [TestEndoscopyReport_StartsWithTheNormalExam](../tests/endoscopy_report_test.go) | el informe nuevo parte con la indicación y el examen normal |
| [TestEndoscopyReport_ClosedVisitRefusesChanges](../tests/endoscopy_report_test.go) | con la ficha cerrada el informe no cambia (D15) |
| [TestEndoscopyReport_ReadNeedsAVisit](../tests/endoscopy_report_test.go) | el informe se lee siempre de una ficha |
| [TestPhotoColumns_ByCount](../tests/endoscopy_report_test.go) | 1–2 fotos → 2 columnas, 3–6 → 3, 7 o más → 4 |
| [TestDocument_TwelvePhotosStayOnTheFirstPage](../tests/endoscopy_report_test.go) | 12 fotos caben en la hoja 1 |
| [TestDocument_ThirteenthPhotoGoesToTheAnnex](../tests/endoscopy_report_test.go) | desde la foto 13, hoja «Anexo de imágenes» al mismo tamaño |
| [TestDocument_ReadsTheVisitAndTheData](../tests/endoscopy_report_test.go) | paciente, edad, fecha y firma desde la ficha; ureasa según el dato; sin diseño de la clínica |
| [TestPrescription_ReadsThePrescriptionOfTheVisit](../tests/endoscopy_report_test.go) | la receta sale de la prescripción de la ficha, con paciente, fecha y firma; sin fotos ni diseño de la clínica (D29) |
| [TestAddendum_OnlyOnACompletedVisit](../tests/addendum_test.go) | una adenda es solo para fichas completadas y conserva texto, autor y hora (D28) |
| [TestAddendum_OnlyTheVisitsProfessional](../tests/addendum_test.go) | solo el profesional de la ficha agrega una adenda |
| [TestVisit_ChangeAfterClosingAsksForAnAddendum](../tests/addendum_test.go) | un cambio que llega para una ficha ya cerrada pide una adenda (D28) |
| [TestAddendum_ShownOnlyUnderACompletedVisit](../tests/addendum_test.go) | las adendas se ven bajo la ficha solo cuando está completada (D28) |
| [TestClinicalRecord_KeepsVersionsFifteenYears](../tests/addendum_test.go) | la ficha, el informe y las adendas guardan sus versiones 15 años (D24) |
| [TestSync_OnlyTodaysPatientsVisits](../tests/sync_test.go) | el equipo recibe las fichas de los pacientes de la agenda de hoy y sus adendas; sin agenda, nada (D22) |
| [TestServiceChoiceListsCatalogServices](../tests/endoscopy_report_test.go) | leer `service_choice` devuelve los servicios activos del catálogo |
| [TestServiceFormKeepsServiceName](../tests/endoscopy_report_test.go) | crear `service_form` guarda el nombre del servicio desde `ServiceCard` |
| [TestServiceFormOneRowPerService](../tests/endoscopy_report_test.go) | crear una segunda fila de `service_form` para el mismo servicio devuelve error |
| [TestVisitKeepsWhatADoctorWrites](../tests/clinical_text_test.go) | se guardan «120/80», «(+)», «95%», «ok» y un tabulador pegado |
| [TestEndoscopyReport_ConsultationRefusesIt](../tests/endoscopy_report_test.go) | un informe bajo una ficha de consulta se rechaza: quedaría invisible |
