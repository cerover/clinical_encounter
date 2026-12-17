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
