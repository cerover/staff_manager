package tests

import (
	"testing"

	staffmanager "github.com/veltylabs/staff_manager"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
)

// El equipo de un profesional recibe solo su propia ficha del personal, sin el RUT (D22).
func TestSync_StaffSendsOnlyTheSignedInProfessional(t *testing.T) {
	db := orm.New(mem.New())
	for _, s := range []*staffmanager.StaffMember{
		{Id: "s1", TenantId: testTenant, UserId: "u1", Rut: "11111111-1", Name: "Dra. Rojas", Specialty: "gen"},
		{Id: "s2", TenantId: testTenant, UserId: "u2", Rut: "22222222-2", Name: "Dr. Lagos", Specialty: "gen"},
	} {
		if err := db.Create(s); err != nil {
			t.Fatal(err)
		}
	}
	rule := staffmanager.SyncRules()[0]
	conds, err := rule.Scope("u1")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	err = orm.GlobalStore(db, nil).ReadAll(staffmanager.SyncTables[0], crud.Query{Conditions: conds},
		func(m model.Model) { got = append(got, m.(*staffmanager.StaffMember).Id) })
	if err != nil || len(got) != 1 || got[0] != "s1" {
		t.Fatalf("u1 receives %v (%v), want only s1", got, err)
	}
	fields, _ := rule.Fields("u1")
	for _, f := range fields {
		if f == staffmanager.StaffMember_.Rut {
			t.Fatal("the RUT must not reach the device")
		}
	}
}
