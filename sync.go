package staffmanager

import (
	"webtyp.com/dbsync"
	"webtyp.com/model"
	"webtyp.com/storage"
)

// SyncTables son las tablas de este módulo que un equipo guarda sin conexión (las mismas de SyncRules).
// Ejemplo: browser.Module{Offline: …, Tables: staffmanager.SyncTables}
var SyncTables = []func() model.Model{func() model.Model { return &StaffMember{} }}

// SyncRules dice qué baja al equipo de cada persona (D22): solo su propia ficha del personal, con lo que la atención
// necesita para saber quién es (id, cuenta, nombre y especialidad); el RUT y lo demás no bajan.
// Ejemplo: Offline: func(backend.Deps) ([]dbsync.Rule, error) { return staffmanager.SyncRules(), nil }
func SyncRules() []dbsync.Rule {
	return []dbsync.Rule{{
		Model:    SyncTables[0],
		Resource: model.Resource(StaffMemberModel.Name),
		Scope: func(userID string) ([]storage.Condition, error) {
			return []storage.Condition{storage.Eq(StaffMember_.UserId, userID)}, nil
		},
		Fields: func(string) ([]string, error) {
			return []string{StaffMember_.Id, StaffMember_.TenantId, StaffMember_.UserId, StaffMember_.Name, StaffMember_.Specialty}, nil
		},
	}}
}
