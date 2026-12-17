package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/storage"
	"webtyp.com/time"
)

func (m *Module) ListSupplyUseold(tenantId, encounterId string) ([]*EncounterSupply, error) {
	if !m.supplyOn {
		return nil, ErrSupplyUseOff
	}
	if tenantId == "" {
		return nil, &model.FieldError{Field: "tenant_id", Err: ErrTenantRequired}
	}
	var rec EncounterSupply
	qb := m.db.Query(&rec).
		Where(EncounterSupply_.TenantId).Eq(tenantId).
		Where(EncounterSupply_.EncounterId).Eq(encounterId)
	var list EncounterSupplyList
	err := qb.ReadList(&list)
	return list, err
}

func (m *Module) UpsertSupplyUseold(args UpsertSupplyUseArgs) (*EncounterSupply, error) {
	if !m.supplyOn {
		return nil, ErrSupplyUseOff
	}
	if args.TenantId == "" {
		return nil, &model.FieldError{Field: "tenant_id", Err: ErrTenantRequired}
	}
	if args.Quantity <= 0 {
		return nil, &model.FieldError{Field: "quantity", Err: ErrQuantity}
	}

	visit, err := m.GetVisit(args.TenantId, args.EncounterId)
	if err != nil {
		return nil, err
	}
	if visit.Status == StatusCompleted || visit.Status == StatusCancelled {
		return nil, ErrVisitClosed
	}

	if args.Id == "" {
		line := &EncounterSupply{
			Id:          m.ids.NewID(),
			TenantId:    args.TenantId,
			EncounterId: args.EncounterId,
			ItemId:      args.ItemId,
			Quantity:    args.Quantity,
			Billable:    args.Billable,
			FromRecipe:  false,
			Status:      SupplyPlanned,
			UpdatedAt:   time.NowNano(),
		}
		if err := m.db.Create(line); err != nil {
			return nil, err
		}
		return line, nil
	}

	var existing EncounterSupply
	qb := m.db.Query(&existing).
		Where(EncounterSupply_.Id).Eq(args.Id).
		Where(EncounterSupply_.TenantId).Eq(args.TenantId)
	err = qb.ReadOne()
	if err != nil {
		if orm.IsNotFound(err) {
			return nil, ErrSupplyNotFound
		}
		return nil, err
	}

	if existing.Status == SupplyDeducted {
		return nil, ErrLineDeducted
	}

	existing.ItemId = args.ItemId
	existing.Quantity = args.Quantity
	existing.Billable = args.Billable
	existing.UpdatedAt = time.NowNano()

	if err := m.db.Update(&existing, orm.Eq(EncounterSupply_.Id, existing.Id), orm.Eq(EncounterSupply_.TenantId, existing.TenantId)); err != nil {
		return nil, err
	}
	return &existing, nil
}

func (m *Module) DeleteSupplyUseold(tenantId, id string) error {
	if !m.supplyOn {
		return ErrSupplyUseOff
	}
	if tenantId == "" {
		return &model.FieldError{Field: "tenant_id", Err: ErrTenantRequired}
	}

	var existing EncounterSupply
	qb := m.db.Query(&existing).
		Where(EncounterSupply_.Id).Eq(id).
		Where(EncounterSupply_.TenantId).Eq(tenantId)
	err := qb.ReadOne()
	if err != nil {
		if orm.IsNotFound(err) {
			return ErrSupplyNotFound
		}
		return err
	}

	visit, err := m.GetVisit(tenantId, existing.EncounterId)
	if err != nil {
		return err
	}
	if visit.Status == StatusCompleted || visit.Status == StatusCancelled {
		return ErrVisitClosed
	}

	return m.db.Delete(&EncounterSupply{}, orm.Eq(EncounterSupply_.Id, id), orm.Eq(EncounterSupply_.TenantId, tenantId))
}

func (m *Module) ListPendingSupplyold(tenantId string) ([]*EncounterSupply, error) {
	if !m.supplyOn {
		return nil, ErrSupplyUseOff
	}
	if tenantId == "" {
		return nil, &model.FieldError{Field: "tenant_id", Err: ErrTenantRequired}
	}
	var rec EncounterSupply
	qb := m.db.Query(&rec).
		Where(EncounterSupply_.TenantId).Eq(tenantId).
		Where(EncounterSupply_.Status).Eq(SupplyPendingDeduction)
	var list EncounterSupplyList
	err := qb.ReadList(&list)
	return list, err
}

func (m *Module) RetrySupplyUseold(tenantId, id, by string) (*EncounterSupply, error) {
	if !m.supplyOn {
		return nil, ErrSupplyUseOff
	}
	if tenantId == "" {
		return nil, &model.FieldError{Field: "tenant_id", Err: ErrTenantRequired}
	}

	var existing EncounterSupply
	qb := m.db.Query(&existing).
		Where(EncounterSupply_.Id).Eq(id).
		Where(EncounterSupply_.TenantId).Eq(tenantId)
	err := qb.ReadOne()
	if err != nil {
		if orm.IsNotFound(err) {
			return nil, ErrSupplyNotFound
		}
		return nil, err
	}

	if existing.Status != SupplyPendingDeduction {
		return nil, ErrLineNotPending
	}

	visit, err := m.GetVisit(tenantId, existing.EncounterId)
	if err != nil {
		return nil, err
	}

	m.deductLine(visit, &existing, by)
	if err := m.store.UpdateFields(&existing, existing.Id, supplyDeductFields); err != nil {
		return nil, err
	}

	return &existing, nil
}

func (m *Module) ListSupplyUse(tenantId, encounterId string) ([]*EncounterSupply, error) {
	if !m.supplyOn {
		return nil, ErrSupplyUseOff
	}
	if tenantId == "" {
		return nil, model.Invalid("tenant_id is required")
	}
	var results []*EncounterSupply
	err := m.store.ReadAll(func() model.Model { return &EncounterSupply{} }, crud.Query{Conditions: []storage.Condition{storage.Eq("encounter_id", encounterId)}}, func(rec model.Model) {
		results = append(results, rec.(*EncounterSupply))
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

func (m *Module) UpsertSupplyUse(args UpsertSupplyUseArgs) (*EncounterSupply, error) {
	if !m.supplyOn {
		return nil, ErrSupplyUseOff
	}
	if args.TenantId == "" {
		return nil, model.Invalid("tenant_id is required")
	}
	var out *EncounterSupply
	err := m.store.Atomic(func(tx crud.Tx) error {
		if args.Id == "" {
			args.Id = m.ids.NewID()
			line := &EncounterSupply{
				Id:          args.Id,
				TenantId:    args.TenantId,
				EncounterId: args.EncounterId,
				ItemId:      args.ItemId,
				Quantity:    args.Quantity,
				Billable:    args.Billable,
				FromRecipe:  false,
			}
			_, err := line.Create(crud.CurrentUser{}, tx, m)
			if err != nil {
				return err
			}
			if err := tx.Create(line); err != nil {
				return err
			}
			out = line
			return nil
		}

		var existing EncounterSupply
		err := tx.ReadOne(&existing, args.Id)
		if err != nil {
			return err
		}

		next := existing
		next.ItemId = args.ItemId
		next.Quantity = args.Quantity
		next.Billable = args.Billable

		_, err = next.Update(crud.CurrentUser{}, tx, &existing, []string{"item_id", "quantity", "billable"}, m)
		if err != nil {
			return err
		}
		if err := tx.UpdateFields(&next, next.Id, []string{"item_id", "quantity", "billable"}); err != nil {
			return err
		}
		out = &next
		return nil
	})
	return out, err
}

func (m *Module) DeleteSupplyUse(tenantId, id string) error {
	if !m.supplyOn {
		return ErrSupplyUseOff
	}
	if tenantId == "" {
		return model.Invalid("tenant_id is required")
	}
	return m.store.Atomic(func(tx crud.Tx) error {
		var existing EncounterSupply
		err := tx.ReadOne(&existing, id)
		if err != nil {
			return err
		}
		_, err = existing.Delete(crud.CurrentUser{}, tx, m)
		if err != nil {
			return err
		}
		if err := tx.Delete(&existing, existing.Id); err != nil {
			return err
		}
		return nil
	})
}

func (m *Module) ListPendingSupply(tenantId string) ([]*EncounterSupply, error) {
	if !m.supplyOn {
		return nil, ErrSupplyUseOff
	}
	if tenantId == "" {
		return nil, model.Invalid("tenant_id is required")
	}
	var results []*EncounterSupply
	err := m.store.ReadAll(func() model.Model { return &EncounterSupply{} }, crud.Query{Conditions: []storage.Condition{storage.Eq("status", SupplyPendingDeduction)}}, func(rec model.Model) {
		results = append(results, rec.(*EncounterSupply))
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

func (m *Module) RetrySupplyUse(tenantId, id, by string) (*EncounterSupply, error) {
	if !m.supplyOn {
		return nil, ErrSupplyUseOff
	}
	if tenantId == "" {
		return nil, model.Invalid("tenant_id is required")
	}
	var out *EncounterSupply
	err := m.store.Atomic(func(tx crud.Tx) error {
		var existing EncounterSupply
		err := tx.ReadOne(&existing, id)
		if err != nil {
			return err
		}

		next := existing
		next.Status = SupplyPendingDeduction
		_, err = next.Update(crud.CurrentUser{UserID: by}, tx, &existing, []string{"status"}, m)
		if err != nil {
			return err
		}
		if err := tx.UpdateFields(&next, next.Id, []string{"status"}); err != nil {
			return err
		}
		out = &next
		return nil
	})
	return out, err
}
