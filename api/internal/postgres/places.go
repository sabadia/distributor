package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/sabadia/distributor/api/internal/catalog"
)

var assetTables = map[catalog.AssetKind]string{catalog.Vehicle: "vehicles", catalog.Godown: "godowns"}

// Areas implements catalog.Places.
func (s *CatalogStore) Areas(ctx context.Context, tenantID uuid.UUID) ([]catalog.Area, error) {
	return list[catalog.Area](ctx, s.pool, tenantID, `
		SELECT id, coalesce(parent_id, '00000000-0000-0000-0000-000000000000'), name, active
		FROM areas WHERE tenant_id = $1 ORDER BY lower(name), id`)
}

// SaveArea implements catalog.Places. The parent is set once.
func (s *CatalogStore) SaveArea(ctx context.Context, tenantID uuid.UUID, a catalog.Area) (uuid.UUID, error) {
	if a.ID == uuid.Nil {
		return s.save(ctx, tenantID, `INSERT INTO areas (tenant_id, parent_id, name, active) VALUES ($1, $2, $3, $4) RETURNING id`,
			tenantID, optional(a.ParentID), a.Name, a.Active)
	}
	return s.save(ctx, tenantID, `UPDATE areas SET name = $3, active = $4 WHERE tenant_id = $1 AND id = $2 RETURNING id`,
		tenantID, a.ID, a.Name, a.Active)
}

// Routes implements catalog.Places.
func (s *CatalogStore) Routes(ctx context.Context, tenantID uuid.UUID) ([]catalog.Route, error) {
	return list[catalog.Route](ctx, s.pool, tenantID,
		`SELECT id, area_id, name, weekdays, active FROM routes WHERE tenant_id = $1 ORDER BY lower(name), id`)
}

// SaveRoute implements catalog.Places.
func (s *CatalogStore) SaveRoute(ctx context.Context, tenantID uuid.UUID, r catalog.Route) (uuid.UUID, error) {
	if r.ID == uuid.Nil {
		return s.save(ctx, tenantID, `INSERT INTO routes (tenant_id, area_id, name, weekdays, active)
			VALUES ($1, $2, $3, $4, $5) RETURNING id`, tenantID, r.AreaID, r.Name, r.Weekdays, r.Active)
	}
	return s.save(ctx, tenantID, `UPDATE routes SET area_id = $3, name = $4, weekdays = $5, active = $6
		WHERE tenant_id = $1 AND id = $2 RETURNING id`, tenantID, r.ID, r.AreaID, r.Name, r.Weekdays, r.Active)
}

// Shops implements catalog.Places.
func (s *CatalogStore) Shops(ctx context.Context, tenantID uuid.UUID) ([]catalog.Shop, error) {
	return list[catalog.Shop](ctx, s.pool, tenantID, `
		SELECT id, route_id, name, name_bn, owner_name, phone, address, active
		FROM shops WHERE tenant_id = $1 ORDER BY lower(name), id`)
}

// SaveShop implements catalog.Places.
func (s *CatalogStore) SaveShop(ctx context.Context, tenantID uuid.UUID, v catalog.Shop) (uuid.UUID, error) {
	args := []any{tenantID, v.RouteID, v.Name, v.NameBn, v.OwnerName, v.Phone, v.Address, v.Active}
	if v.ID == uuid.Nil {
		return s.save(ctx, tenantID, `INSERT INTO shops (tenant_id, route_id, name, name_bn, owner_name, phone, address, active)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`, args...)
	}
	return s.save(ctx, tenantID, `UPDATE shops SET route_id = $2, name = $3, name_bn = $4, owner_name = $5,
		phone = $6, address = $7, active = $8 WHERE tenant_id = $1 AND id = $9 RETURNING id`, append(args, v.ID)...)
}

// Staff implements catalog.Places.
func (s *CatalogStore) Staff(ctx context.Context, tenantID uuid.UUID) ([]catalog.Staff, error) {
	return list[catalog.Staff](ctx, s.pool, tenantID,
		`SELECT id, name, phone, designation, active FROM staff WHERE tenant_id = $1 ORDER BY lower(name), id`)
}

// SaveStaff implements catalog.Places.
func (s *CatalogStore) SaveStaff(ctx context.Context, tenantID uuid.UUID, v catalog.Staff) (uuid.UUID, error) {
	if v.ID == uuid.Nil {
		return s.save(ctx, tenantID, `INSERT INTO staff (tenant_id, name, phone, designation, active)
			VALUES ($1, $2, $3, $4, $5) RETURNING id`, tenantID, v.Name, v.Phone, v.Designation, v.Active)
	}
	return s.save(ctx, tenantID, `UPDATE staff SET name = $3, phone = $4, designation = $5, active = $6
		WHERE tenant_id = $1 AND id = $2 RETURNING id`, tenantID, v.ID, v.Name, v.Phone, v.Designation, v.Active)
}

// Assets implements catalog.Places.
func (s *CatalogStore) Assets(ctx context.Context, tenantID uuid.UUID, kind catalog.AssetKind) ([]catalog.Asset, error) {
	return list[catalog.Asset](ctx, s.pool, tenantID,
		`SELECT id, name, active FROM `+assetTables[kind]+` WHERE tenant_id = $1 ORDER BY lower(name), id`)
}

// SaveAsset implements catalog.Places.
func (s *CatalogStore) SaveAsset(ctx context.Context, tenantID uuid.UUID, kind catalog.AssetKind, a catalog.Asset) (uuid.UUID, error) {
	table := assetTables[kind]
	if a.ID == uuid.Nil {
		return s.save(ctx, tenantID, `INSERT INTO `+table+` (tenant_id, name, active) VALUES ($1, $2, $3) RETURNING id`,
			tenantID, a.Name, a.Active)
	}
	return s.save(ctx, tenantID, `UPDATE `+table+` SET name = $3, active = $4 WHERE tenant_id = $1 AND id = $2 RETURNING id`,
		tenantID, a.ID, a.Name, a.Active)
}
