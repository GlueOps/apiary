package ipam

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/glueops/apiary/internal/apimiddleware"
	"github.com/glueops/apiary/internal/models/tenant"
	"github.com/glueops/apiary/internal/repo"
	"github.com/glueops/apiary/internal/testsupport"
)

var testSchema = testsupport.SchemaName("apiary_ipam_handlers")

func TestMain(m *testing.M) {
	code := m.Run()
	testsupport.DropSchemas(testSchema)
	os.Exit(code)
}

type fixture struct {
	api humatest.TestAPI
	db  *gorm.DB
}

func setup(t *testing.T) fixture {
	t.Helper()
	db := testsupport.OpenSchema(t, testSchema,
		&tenant.Hive{}, &tenant.Swarm{}, &tenant.Bee{}, &tenant.Hypervisor{}, &tenant.AuditEvent{},
		&tenant.IPNetwork{}, &tenant.IPNetworkCluster{}, &tenant.IPBlock{}, &tenant.IPAddress{},
		&tenant.DHCPService{}, &tenant.DHCPServer{}, &tenant.DHCPSubnet{}, &tenant.DHCPPool{}, &tenant.DHCPLease{})
	if err := db.Exec(`TRUNCATE ip_networks, audit_events, hypervisors, hives CASCADE`).Error; err != nil {
		t.Fatal(err)
	}
	uid := uuid.New()
	p := &apimiddleware.Principal{Method: apimiddleware.AuthMethodBearer, OrganizationID: uuid.New(), UserID: &uid}
	_, api := humatest.New(t, huma.DefaultConfig("ipam", "1.0.0"))
	ok := func(context.Context) (*apimiddleware.Principal, error) { return p, nil }
	register(api, func(context.Context, uuid.UUID) (*gorm.DB, error) { return db, nil }, ok, ok)
	return fixture{api, db}
}

func (f fixture) cluster(t *testing.T, name string, nodes int) (tenant.Hive, []tenant.Hypervisor) {
	t.Helper()
	h := tenant.Hive{Name: name, Provider: "proxmox"}
	if err := f.db.Create(&h).Error; err != nil {
		t.Fatal(err)
	}
	var hvs []tenant.Hypervisor
	for i := range nodes {
		n := name + "-hv" + string(rune('1'+i))
		hv := tenant.Hypervisor{HiveID: &h.ID, Name: &n, Address: "192.0.2.31"}
		if err := f.db.Create(&hv).Error; err != nil {
			t.Fatal(err)
		}
		hvs = append(hvs, hv)
	}
	return h, hvs
}

func want(t *testing.T, r *httptest.ResponseRecorder, status int, contains string) IPAMNetworkView {
	t.Helper()
	if r.Code != status || !strings.Contains(r.Body.String(), contains) {
		t.Fatalf("got %d %s, want %d with %q", r.Code, r.Body.String(), status, contains)
	}
	var v IPAMNetworkView
	if r.Code < 300 && r.Body.Len() > 0 {
		if err := json.Unmarshal(r.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
	}
	return v
}

type obj = map[string]any

func (f fixture) network(t *testing.T, name string, extra obj) IPAMNetworkView {
	t.Helper()
	body := obj{"name": name}
	for k, v := range extra {
		body[k] = v
	}
	return want(t, f.api.Post("/ipam/networks", body), http.StatusCreated, name)
}

func (f fixture) get(t *testing.T, id string) IPAMNetworkView {
	t.Helper()
	r := f.api.Get("/ipam/networks")
	var body struct {
		Networks []IPAMNetworkView `json:"networks"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &body); err != nil || r.Code != 200 {
		t.Fatalf("%d %s", r.Code, r.Body.String())
	}
	for _, n := range body.Networks {
		if n.ID == id {
			return n
		}
	}
	t.Fatalf("no network %s", id)
	return IPAMNetworkView{}
}

var serve = obj{"dns_servers": []string{"1.1.1.1"}}

// A block is recorded first and served second; what is in it is counted
// either way.
func TestRecordThenServe(t *testing.T) {
	f := setup(t)
	n := f.network(t, "shared", obj{"mac_prefix": "02:AA:BB"})
	if n.MACPrefix != "02:aa:bb" || n.Isolated || n.DHCP != nil {
		t.Fatalf("%+v", n)
	}
	n = want(t, f.api.Post("/ipam/networks/"+n.ID+"/blocks", obj{"cidr": "203.0.113.0/24", "gateway": "203.0.113.1"}), 201, "")
	b := n.Blocks[0]
	if b.DHCP != nil || b.Usage.Usable != 254 || b.Usage.Free != 253 {
		t.Fatalf("%+v", b)
	}
	addresses := "/ipam/blocks/" + b.ID + "/addresses"

	want(t, f.api.Post(addresses, obj{"first": "203.0.113.35", "kind": "static", "assigned_to": "firewall"}), 201, "")
	want(t, f.api.Post(addresses, obj{"first": "203.0.113.36", "kind": "dhcp"}), 422, "not served by DHCP")
	want(t, f.api.Put("/dhcp/blocks/"+b.ID, serve), 409, "DHCP is off")

	want(t, f.api.Put("/dhcp/networks/"+n.ID, obj{"mac_filter": true}), 200, "vmbr_public")
	n = want(t, f.api.Put("/dhcp/blocks/"+b.ID, serve), 200, "")
	if d := n.Blocks[0].DHCP; d == nil || d.KeaID != 1 || d.LeaseSeconds != 3600 || d.RenewSeconds != 900 {
		t.Fatalf("%+v", d)
	}
	n = want(t, f.api.Post(addresses, obj{"first": "203.0.113.36", "last": "203.0.113.50", "kind": "dhcp"}), 201, "")
	got := n.Blocks[0].Addresses
	if len(got) != 16 || got[0].Kind != "static" || got[1].MAC != "02:aa:bb:11:30:36" || got[1].InUse {
		t.Fatalf("%+v", got)
	}
	if u := n.Blocks[0].Usage; u.Static != 1 || u.Reserved != 15 || u.Free != 254-1-1-15 || n.Usage != u {
		t.Fatalf("%+v %+v", u, n.Usage)
	}

	// Adding a range that touches a recorded address adds none of it.
	want(t, f.api.Post(addresses, obj{"first": "203.0.113.50", "last": "203.0.113.60", "kind": "held"}), 409, "already recorded")
	if n = f.get(t, n.ID); len(n.Blocks[0].Addresses) != 16 {
		t.Fatalf("a refused range left %d addresses", len(n.Blocks[0].Addresses))
	}

	a := "/ipam/addresses/" + got[1].ID
	n = want(t, f.api.Put(a, obj{"kind": "dhcp", "mac": got[1].MAC, "assigned_to": "web", "in_use": true}), 200, "web")
	if u := n.Blocks[0].Usage; u.ReservedInUse != 1 || u.Used != 3 {
		t.Fatalf("%+v", u)
	}
	want(t, f.api.Delete("/ipam/blocks/"+b.ID), 409, "marked in use")
	want(t, f.api.Delete(a), 409, "mark it free first")
	want(t, f.api.Put(a, obj{"kind": "dhcp", "mac": "bc:24:11:00:00:01", "in_use": true}), 422, "would ignore it")

	// A VM that moved to a static address keeps it, and loses the in-use mark
	// only DHCP addresses carry.
	n = want(t, f.api.Put(a, obj{"kind": "static", "mac": got[1].MAC, "in_use": true}), 200, "")
	if x := n.Blocks[0].Addresses[1]; x.Kind != "static" || x.InUse || x.MAC != got[1].MAC {
		t.Fatalf("%+v", x)
	}
	// Back to DHCP with no MAC given generates it again.
	n = want(t, f.api.Put(a, obj{"kind": "dhcp"}), 200, "")
	if x := n.Blocks[0].Addresses[1]; x.MAC != "02:aa:bb:11:30:36" {
		t.Fatalf("%+v", x)
	}

	want(t, f.api.Delete("/dhcp/blocks/"+b.ID), 409, "handed out by DHCP")
	want(t, f.api.Delete("/dhcp/networks/"+n.ID), 409, "still served")

	// A block served again is not handed its old id, nor the one after it a
	// removed block had.
	for _, x := range n.Blocks[0].Addresses {
		if x.Kind == "dhcp" {
			want(t, f.api.Delete("/ipam/addresses/"+x.ID), 200, "")
		}
	}
	n = want(t, f.api.Delete("/dhcp/blocks/"+b.ID), 200, "")
	if n.Blocks[0].DHCP != nil || len(n.Blocks[0].Addresses) != 1 {
		t.Fatalf("%+v", n.Blocks[0])
	}
	n = want(t, f.api.Put("/dhcp/blocks/"+b.ID, serve), 200, "")
	if n.Blocks[0].DHCP.KeaID != 2 {
		t.Fatalf("kea id reused: %+v", n.Blocks[0].DHCP)
	}
	want(t, f.api.Delete("/dhcp/blocks/"+b.ID), 200, "")
	n = want(t, f.api.Delete("/dhcp/networks/"+n.ID), 200, "")
	if n.DHCP != nil || len(n.Blocks) != 1 {
		t.Fatalf("turning DHCP off lost the record: %+v", n)
	}
	want(t, f.api.Put("/dhcp/networks/"+n.ID, obj{}), 200, "")
	if n = want(t, f.api.Put("/dhcp/blocks/"+b.ID, serve), 200, ""); n.Blocks[0].DHCP.KeaID != 3 {
		t.Fatalf("kea id reused after DHCP was off: %+v", n.Blocks[0].DHCP)
	}
}

func TestPoolsNeedAGuard(t *testing.T) {
	f := setup(t)
	pools := obj{"dns_servers": []string{"1.1.1.1"}, "pools": []obj{{"first": "198.51.100.10", "last": "198.51.100.254"}}}
	n := f.network(t, "core", nil)
	n = want(t, f.api.Post("/ipam/networks/"+n.ID+"/blocks", obj{"cidr": "198.51.100.0/24", "gateway": "198.51.100.1"}), 201, "")
	block := "/dhcp/blocks/" + n.Blocks[0].ID
	want(t, f.api.Put("/dhcp/networks/"+n.ID, obj{}), 200, "")
	want(t, f.api.Put(block, pools), 422, "a pool needs the MAC filter")

	want(t, f.api.Put("/ipam/networks/"+n.ID, obj{"name": "core", "isolated": true}), 200, "")
	n = want(t, f.api.Put(block, pools), 200, "")
	if u := n.Blocks[0].Usage; u.Pool != 245 || u.Free != 254-1-245 {
		t.Fatalf("%+v", u)
	}

	// Nor can the guard be taken away from under one.
	want(t, f.api.Put("/ipam/networks/"+n.ID, obj{"name": "core"}), 422, "a pool needs the MAC filter")
	if !f.get(t, n.ID).Isolated {
		t.Fatal("a refused change was kept")
	}
	// A pool leases what is configured on a machine itself.
	want(t, f.api.Post("/ipam/blocks/"+n.Blocks[0].ID+"/addresses", obj{"first": "198.51.100.20", "kind": "static"}), 422, "a pool would lease it")

	n = want(t, f.api.Put(block, obj{"dns_servers": []string{"8.8.8.8"}, "lease_seconds": 900}), 200, "")
	if got := n.Blocks[0].DHCP; len(got.Pools) != 0 || got.LeaseSeconds != 900 || got.DNSServers[0] != "8.8.8.8" || got.KeaID != 1 {
		t.Fatalf("%+v", got)
	}
	want(t, f.api.Put(block, obj{"dns_servers": []string{"8.8.8.8"}, "lease_seconds": 901}), 422, "lease time")
}

func TestBlocksBelongToOneNetwork(t *testing.T) {
	f := setup(t)
	a, b := f.network(t, "a", nil), f.network(t, "b", nil)
	add := func(n IPAMNetworkView, cidr, gw string) *httptest.ResponseRecorder {
		return f.api.Post("/ipam/networks/"+n.ID+"/blocks", obj{"cidr": cidr, "gateway": gw})
	}
	want(t, f.api.Post("/ipam/networks", obj{"name": "a"}), 409, "already exists")
	want(t, add(a, "203.0.113.0/24", "203.0.113.1"), 201, "")
	want(t, add(a, "192.0.2.0/24", "192.0.2.1"), 201, "")
	want(t, add(b, "203.0.113.128/25", "203.0.113.129"), 409, "overlap")
	want(t, add(b, "203.0.113.0/24", "203.0.113.1"), 409, "already recorded")
	want(t, add(b, "10.1.1.0/24", "10.1.1.1"), 422, "not a public block")
	want(t, f.api.Post("/ipam/networks/"+uuid.NewString()+"/blocks", obj{"cidr": "8.8.8.0/24", "gateway": "8.8.8.1"}), 404, "")

	n := want(t, f.api.Put("/ipam/blocks/"+f.get(t, a.ID).Blocks[0].ID, obj{"gateway": "192.0.2.254", "description": "from the provider"}), 200, "")
	if n.Blocks[0].Gateway != "192.0.2.254" || n.Blocks[0].Description != "from the provider" {
		t.Fatalf("%+v", n.Blocks[0])
	}
}

func TestServers(t *testing.T) {
	f := setup(t)
	dc1, hv1 := f.cluster(t, "dc1", 2)
	dc2, hv2 := f.cluster(t, "dc2", 1)
	n := f.network(t, "fabric", nil)
	path := "/ipam/networks/" + n.ID
	server := func(hv tenant.Hypervisor, role, ha string) obj {
		return obj{"hypervisor_id": hv.ID.String(), "role": role, "ha_address": ha}
	}
	set := func(s ...obj) *httptest.ResponseRecorder {
		if s == nil {
			s = []obj{}
		}
		return f.api.Put("/dhcp/networks/"+n.ID+"/servers", obj{"servers": s})
	}

	// Both clusters share the fabric, so both attach to the one network.
	want(t, f.api.Put(path+"/clusters", obj{"cluster_ids": []string{dc1.ID.String(), dc2.ID.String()}}), 200, "dc2")
	want(t, set(server(hv1[0], "primary", "")), 422, "DHCP is off")
	want(t, f.api.Put("/dhcp/networks/"+n.ID, obj{}), 200, "")
	v := want(t, set(server(hv1[0], "primary", "")), 200, "No DR DHCP server")
	if len(v.DHCPServers) != 1 || v.DHCPServers[0].HypervisorName != "dc1-hv1" {
		t.Fatalf("%+v", v.DHCPServers)
	}
	want(t, set(server(hv1[0], "primary", "10.0.0.1"), server(hv2[0], "standby", "10.0.0.2")), 422, "same cluster")
	want(t, set(server(hv1[0], "primary", "10.0.0.1"), server(hv1[0], "standby", "10.0.0.2")), 422, "different hypervisors")
	want(t, set(server(hv1[0], "primary", ""), server(hv1[1], "standby", "")), 422, "reach each other")
	v = want(t, set(server(hv1[0], "primary", "10.0.0.1"), server(hv1[1], "standby", "10.0.0.2")), 200, "")
	if len(v.DHCPServers) != 2 || len(v.Warnings) != 0 {
		t.Fatalf("%+v %v", v.DHCPServers, v.Warnings)
	}

	// Detaching the cluster the servers are in would cut the other one off.
	want(t, f.api.Put(path+"/clusters", obj{"cluster_ids": []string{dc2.ID.String()}}), 422, "attached to this network")
	want(t, f.api.Put(path+"/clusters", obj{"cluster_ids": []string{dc1.ID.String(), dc1.ID.String()}}), 409, "only one network")

	other := f.network(t, "other", nil)
	want(t, f.api.Put("/ipam/networks/"+other.ID+"/clusters", obj{"cluster_ids": []string{dc1.ID.String()}}), 409, "only one network")

	if name, err := repo.DHCPServes(context.Background(), f.db, hv1[1].ID); err != nil || name != "fabric" {
		t.Fatalf("%q %v", name, err)
	}
	if name, err := repo.DHCPServes(context.Background(), f.db, hv2[0].ID); err != nil || name != "" {
		t.Fatalf("%q %v", name, err)
	}
	want(t, f.api.Delete("/dhcp/networks/"+n.ID), 409, "unassign them first")
	want(t, f.api.Delete(path), 409, "unassign them first")
	want(t, set(), 200, "")
	want(t, f.api.Delete(path), 204, "")

	var events int64
	f.db.Model(&tenant.AuditEvent{}).Where("action = ?", tenant.AuditIPNetworkDelete).Count(&events)
	if events != 1 {
		t.Fatalf("%d delete events", events)
	}
}

// A hypervisor on its way out of the cluster cannot be given the job.
func TestADepartingHypervisorCannotServe(t *testing.T) {
	f := setup(t)
	dc1, hvs := f.cluster(t, "dc1", 1)
	n := f.network(t, "fabric", nil)
	want(t, f.api.Put("/ipam/networks/"+n.ID+"/clusters", obj{"cluster_ids": []string{dc1.ID.String()}}), 200, "")
	want(t, f.api.Put("/dhcp/networks/"+n.ID, obj{}), 200, "")
	if err := f.db.Model(&tenant.Hypervisor{}).Where("id = ?", hvs[0].ID).Update("departing_at", gorm.Expr("now()")).Error; err != nil {
		t.Fatal(err)
	}
	want(t, f.api.Put("/dhcp/networks/"+n.ID+"/servers", obj{"servers": []obj{
		{"hypervisor_id": hvs[0].ID.String(), "role": "primary"},
	}}), 422, "attached to this network")
}

func TestMalformedIDsAreRefused(t *testing.T) {
	f := setup(t)
	want(t, f.api.Delete("/ipam/networks/nonsense"), 422, "")
	want(t, f.api.Delete("/ipam/addresses/nonsense"), 422, "")
	want(t, f.api.Put("/dhcp/networks/"+uuid.NewString()+"/servers", obj{"servers": []obj{
		{"hypervisor_id": "nonsense", "role": "primary"},
	}}), 422, "")
	want(t, f.api.Post("/ipam/blocks/"+uuid.NewString()+"/addresses", obj{"first": "192.0.2.5", "kind": "lent"}), 422, "")
}
