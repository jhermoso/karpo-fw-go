package products_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/jhermoso/karpo-fw-go/contexts/parties"
	papp "github.com/jhermoso/karpo-fw-go/contexts/parties/application"
	pdomain "github.com/jhermoso/karpo-fw-go/contexts/parties/domain"
	pinfra "github.com/jhermoso/karpo-fw-go/contexts/parties/infrastructure"
	"github.com/jhermoso/karpo-fw-go/contexts/products"
	dapp "github.com/jhermoso/karpo-fw-go/contexts/products/application"
	"github.com/jhermoso/karpo-fw-go/contexts/products/contracts"
	dinfra "github.com/jhermoso/karpo-fw-go/contexts/products/infrastructure"
	"github.com/jhermoso/karpo-fw-go/pkg/application/authorization"
	"github.com/jhermoso/karpo-fw-go/pkg/application/authz"
	"github.com/jhermoso/karpo-fw-go/pkg/distribution"
	"github.com/jhermoso/karpo-fw-go/pkg/distribution/jwtauth"
	fw "github.com/jhermoso/karpo-fw-go/pkg/domain"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/hotswap"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/memory"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo/sqlite"
	"github.com/jhermoso/karpo-fw-go/pkg/testing/archtest"
)

// host compone Parties y Products sobre un único backend intercambiable en caliente.
type host struct {
	t        *testing.T
	srv      *httptest.Server
	sw       *hotswap.Switch
	dir      *authorization.MemoryDirectory
	ids      map[string]fw.UUID
	tokens   map[string]string
	prod     *products.Module
	parties  *parties.Module
	adminCtx context.Context
	generals *sync.Map // empresa -> tarifa general, el ajuste que el anfitrión lee del perfil de Parties
}

// generalLists es un CompanySettings falso: la tarifa general de cada empresa.
type generalLists struct{ m *sync.Map }

func (g generalLists) DefaultPriceList(_ context.Context, company string) (string, error) {
	v, _ := g.m.Load(company)
	s, _ := v.(string)
	return s, nil
}

func compose(t *testing.T) *host {
	ctx := context.Background()
	sw := hotswap.New(memory.NewStore("memory"))
	pm := parties.Compose(sw)
	generals := &sync.Map{}
	dm := products.Compose(sw, products.WithSettings(generalLists{generals}))

	jwt, _ := jwtauth.New(jwtauth.Config{Secret: []byte("products-test")})
	dir := authorization.NewMemoryDirectory()
	h := &host{t: t, sw: sw, dir: dir, ids: map[string]fw.UUID{}, tokens: map[string]string{}, prod: dm, parties: pm, generals: generals}
	all := dapp.Permissions()
	users := map[string][]authz.Permission{"cataloguer": {dapp.PermProductRead, dapp.PermProductUpdate, dapp.PermPriceListRead},
		"pricer": {dapp.PermProductRead, dapp.PermPriceListRead, dapp.PermPriceListWrite}, "dealer": {dapp.PermPriceListRead, dapp.PermSpecialPriceRead,
			dapp.PermSpecialPriceUpdate}, "outsider": all}
	for u, perms := range users {
		h.ids[u] = fw.NewUUID()
		dir.Put(h.ids[u], authz.Subject{Active: true, Permissions: perms})
		tok, _ := jwt.Issue(jwtauth.Claims{Subject: h.ids[u].String(), Username: u, PartyID: fw.NewUUID().String(), ExpiresAt: fw.Now().Add(time.Hour).Unix()})
		h.tokens[u] = "Bearer " + tok
	}
	ac, _ := authz.NewContext(authz.Context{Subject: fw.NewUUID(), SubjectName: "setup", Kind: authz.Service, Permissions: []authz.Permission{authz.Wildcard}})
	ac.GlobalAdmin = true
	h.adminCtx = authz.WithContext(ctx, ac)

	mux := http.NewServeMux()
	dm.RegisterRoutes(mux)
	h.srv = httptest.NewServer(distribution.Chain(mux, distribution.Authorize(jwt, authorization.NewResolver(dir, authorization.Options{}))))
	t.Cleanup(h.srv.Close)
	t.Cleanup(func() { _ = sw.Close(ctx) })
	return h
}

func (h *host) grant(user string, orgs ...string) {
	s, _, _ := h.dir.Subject(context.Background(), h.ids[user])
	for _, o := range orgs {
		s.Grants = append(s.Grants, authz.Grant{OrganizationID: fw.MustParseUUID(o), Level: authz.Full})
	}
	h.dir.Put(h.ids[user], s)
}

func (h *host) do(method, path, user string, body, out any) int {
	h.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, h.srv.URL+path, &buf)
	req.Header.Set("Authorization", h.tokens[user])
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		h.t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil && res.StatusCode < 300 {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			h.t.Fatal(err)
		}
	}
	return res.StatusCode
}

func (h *host) must(got, want int, what string) {
	h.t.Helper()
	if got != want {
		h.t.Fatalf("%s: status %d, want %d", what, got, want)
	}
}

func (h *host) ok(err error) {
	h.t.Helper()
	if err != nil {
		h.t.Fatal(err)
	}
}

func merge(base map[string]any, over map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range over {
		out[k] = v
	}
	return out
}

func (h *host) scenario(tag string) {
	t := h.t
	ctx := h.adminCtx
	org := func(name string, roles ...string) papp.PartyDTO {
		o, err := h.parties.Service.RegisterOrganization.Handle(ctx, papp.RegisterOrganization{LegalName: name + " " + tag, Roles: roles})
		h.ok(err)
		return o
	}
	acme, globex := org("Acme", pdomain.RoleInternalOrganization.String()), org("Globex", pdomain.RoleInternalOrganization.String())
	proveedor := org("Tornillería Ibérica")
	h.grant("cataloguer", acme.ID)
	h.grant("pricer", acme.ID)
	h.grant("dealer", acme.ID)
	h.grant("outsider", globex.ID)

	var units []products.UnitDTO
	h.must(h.do("GET", "/api/products/units", "cataloguer", nil, &units), 200, "units")
	if len(units) != 14 || units[0].Code != "ea" {
		t.Fatalf("units: %+v", units)
	}

	// Categorías: un árbol con códigos únicos por empresa.
	var ferr, torn dapp.CategoryDTO
	h.must(h.do("POST", "/api/products/categories", "cataloguer", map[string]any{"company": acme.ID, "code": "ferr", "name": "Ferretería"}, &ferr), 201, "category")
	h.must(h.do("POST", "/api/products/categories", "cataloguer", map[string]any{"company": acme.ID, "code": "FERR", "name": "Otra"}, nil), 422, "category code once")
	h.must(h.do("POST", "/api/products/categories", "cataloguer", map[string]any{"company": acme.ID, "code": "TORN", "name": "Tornillería", "parent": ferr.ID},
		&torn), 201, "child category")
	h.must(h.do("POST", "/api/products/categories", "outsider", map[string]any{"company": acme.ID, "code": "X", "name": "X"}, nil), 404, "outsider")

	// Productos: SKU y códigos de barras únicos en la empresa, dígitos de control, bienes y servicios.
	screw := map[string]any{"company": acme.ID, "sku": "tor-m8", "name": "Tornillo M8", "kind": "good", "uom": "ea", "category": torn.ID, "taxCode": "G21",
		"expenseCategory": "goods", "basePrice": "0.125", "standardCost": "0.04", "forSale": true, "forPurchase": true, "stocked": true,
		"barcodes":  []map[string]any{{"type": "ean-13", "value": "8412345678905"}},
		"suppliers": []map[string]any{{"supplier": proveedor.ID, "code": "M8-ZN", "leadDays": 7, "preferred": true}}}
	var tornillo, tuerca, kit, montaje dapp.ProductDTO
	h.must(h.do("POST", "/api/products/products", "pricer", screw, nil), 403, "pricing is not cataloguing")
	h.must(h.do("POST", "/api/products/products", "outsider", screw, nil), 404, "outsider")
	h.must(h.do("POST", "/api/products/products", "cataloguer", merge(screw, map[string]any{"barcodes": []map[string]any{{"type": "ean-13", "value": "8412345678906"}}}),
		nil), 400, "barcode check digit")
	h.must(h.do("POST", "/api/products/products", "cataloguer", merge(screw, map[string]any{"uom": "docena"}), nil), 400, "unknown unit")
	h.must(h.do("POST", "/api/products/products", "cataloguer", screw, &tornillo), 201, "product")
	h.must(h.do("POST", "/api/products/products", "cataloguer", screw, nil), 422, "SKU once")
	if tornillo.SKU != "TOR-M8" || tornillo.BasePrice != "0.1250" || tornillo.Tracking != "none" || len(tornillo.Suppliers) != 1 {
		t.Fatalf("product: %+v", tornillo)
	}
	nut := map[string]any{"company": acme.ID, "sku": "TUE-M8", "name": "Tuerca M8", "kind": "good", "uom": "ea", "category": torn.ID, "taxCode": "G21",
		"basePrice": "0.05", "forSale": true, "stocked": true}
	h.must(h.do("POST", "/api/products/products", "cataloguer", merge(nut, map[string]any{"barcodes": []map[string]any{{"type": "ean-13", "value": "8412345678905"}}}),
		nil), 422, "a barcode identifies one product")
	h.must(h.do("POST", "/api/products/products", "cataloguer", nut, &tuerca), 201, "second product")
	h.must(h.do("POST", "/api/products/products", "cataloguer", map[string]any{"company": acme.ID, "sku": "MONT", "name": "Montaje", "kind": "service", "uom": "h",
		"stocked": true}, nil), 400, "a service is not stocked")
	h.must(h.do("POST", "/api/products/products", "cataloguer", map[string]any{"company": acme.ID, "sku": "MONT", "name": "Montaje", "kind": "service", "uom": "h",
		"taxCode": "G21", "basePrice": "35", "forSale": true}, &montaje), 201, "service")

	// Un kit de diez tornillos y diez tuercas; un componente no puede contener su kit.
	h.must(h.do("POST", "/api/products/products", "cataloguer", map[string]any{"company": acme.ID, "sku": "KIT-M8", "name": "Kit M8 x10", "kind": "good",
		"uom": "caja", "basePrice": "1.50", "forSale": true, "stocked": true, "components": []map[string]any{{"product": tornillo.ID, "quantity": "10"},
			{"product": tuerca.ID, "quantity": "10"}}}, &kit), 201, "kit")
	h.must(h.do("POST", "/api/products/products", "cataloguer", map[string]any{"company": acme.ID, "sku": "KIT-X", "name": "Kit", "kind": "good", "uom": "caja",
		"components": []map[string]any{{"product": montaje.ID, "quantity": "1"}}}, nil), 422, "a service is not a component")
	change := merge(screw, map[string]any{"components": []map[string]any{{"product": kit.ID, "quantity": "1"}}})
	delete(change, "company")
	delete(change, "sku")
	h.must(h.do("PUT", "/api/products/products/"+tornillo.ID, "cataloguer", change, nil), 422, "kit cycle")
	change["components"], change["tracking"], change["name"] = nil, "lot", "Tornillo M8 zincado"
	h.must(h.do("PUT", "/api/products/products/"+tornillo.ID, "cataloguer", change, &tornillo), 200, "change")
	if tornillo.Tracking != "lot" || tornillo.Name != "Tornillo M8 zincado" || tornillo.Version != 2 {
		t.Fatalf("changed: %+v", tornillo)
	}
	// Globex tiene su propio catálogo: allí el mismo SKU y el mismo código de barras están libres.
	_, err := h.prod.Service.RegisterProduct.Handle(ctx, dapp.RegisterProduct{Company: globex.ID, SKU: "TOR-M8", DetailsInput: dapp.DetailsInput{
		Name: "Tornillo", Kind: "good", UoM: "ea", Barcodes: []dapp.BarcodeInput{{Type: "ean-13", Value: "8412345678905"}}}})
	h.ok(err)

	search := func(query string) []dapp.ProductDTO {
		var page fw.Page[dapp.ProductDTO]
		h.must(h.do("GET", "/api/products/products?company="+acme.ID+"&"+query, "pricer", nil, &page), 200, "search "+query)
		return page.Items
	}
	if r := search(""); len(r) != 4 || r[0].SKU != "KIT-M8" {
		t.Fatalf("catalog: %+v", r)
	}
	if r := search("q=zincado"); len(r) != 1 || r[0].ID != tornillo.ID {
		t.Fatalf("by name: %+v", r)
	}
	if r := search("q=tue-m8"); len(r) != 1 || r[0].ID != tuerca.ID {
		t.Fatalf("by SKU: %+v", r)
	}
	if r := search("barcode=8412345678905"); len(r) != 1 || r[0].ID != tornillo.ID {
		t.Fatalf("by barcode: %+v", r)
	}
	if r := search("kind=service"); len(r) != 1 || r[0].ID != montaje.ID {
		t.Fatalf("services: %+v", r)
	}
	if r := search("category=" + torn.ID); len(r) != 2 {
		t.Fatalf("by category: %+v", r)
	}
	h.must(h.do("GET", "/api/products/products/"+tornillo.ID, "outsider", nil, nil), 404, "outsider")

	// Precios: una lista con tramos por volumen y vigencia; sin línea, el precio base.
	var list dapp.PriceListDTO
	h.must(h.do("POST", "/api/products/price-lists", "cataloguer", map[string]any{"company": acme.ID, "code": "mayor", "name": "Mayoristas"}, nil), 403,
		"cataloguing is not pricing")
	h.must(h.do("POST", "/api/products/price-lists", "pricer", map[string]any{"company": acme.ID, "code": "mayor", "name": "Mayoristas"}, &list), 201, "price list")
	h.must(h.do("POST", "/api/products/price-lists", "pricer", map[string]any{"company": acme.ID, "code": "MAYOR", "name": "Otra"}, nil), 422, "list code once")
	prices := "/api/products/price-lists/" + list.ID + "/prices"
	h.must(h.do("POST", prices, "pricer", map[string]any{"product": tornillo.ID, "unitPrice": "0.10", "from": "2026-01-01", "to": "2026-12-31"}, nil), 200, "price")
	h.must(h.do("POST", prices, "pricer", map[string]any{"product": tornillo.ID, "minQuantity": "1000", "unitPrice": "0.08", "discount": "5", "from": "2026-01-01"},
		&list), 200, "volume price")
	h.must(h.do("POST", prices, "pricer", map[string]any{"product": tornillo.ID, "unitPrice": "0.09", "from": "2026-06-01"}, nil), 422, "overlap")
	h.must(h.do("POST", prices, "pricer", map[string]any{"product": tornillo.ID, "unitPrice": "0.09", "discount": "120", "from": "2027-01-01"}, nil), 400, "discount")
	h.must(h.do("POST", prices, "pricer", map[string]any{"product": fw.NewUUID().String(), "unitPrice": "1", "from": "2026-01-01"}, nil), 404, "unknown product")
	if len(list.Lines) != 2 {
		t.Fatalf("lines: %+v", list.Lines)
	}
	quote := func(query string) contracts.Quote {
		var q contracts.Quote
		h.must(h.do("GET", "/api/products/quote?company="+acme.ID+"&product="+tornillo.ID+"&"+query, "pricer", nil, &q), 200, "quote "+query)
		return q
	}
	if q := quote("priceList=" + list.ID + "&quantity=10&on=2026-10-04"); q.Net != "0.1000" || q.Source != "customer_list" {
		t.Fatalf("small quantity: %+v", q)
	}
	if q := quote("priceList=" + list.ID + "&quantity=1000&on=2026-10-04"); q.UnitPrice != "0.0800" || q.Discount != "5.00" || q.Net != "0.0760" {
		t.Fatalf("volume: %+v", q)
	}
	if q := quote("priceList=" + list.ID + "&quantity=10&on=2027-02-01"); q.Net != "0.1250" || q.Source != "base" {
		t.Fatalf("after the validity: %+v", q)
	}
	if q := quote("quantity=10&on=2026-10-04"); q.Net != "0.1250" || q.Source != "base" {
		t.Fatalf("base: %+v", q)
	}
	h.must(h.do("GET", "/api/products/quote?company="+acme.ID+"&product="+tornillo.ID+"&quantity=0&on=2026-10-04", "pricer", nil, nil), 400, "quantity")
	h.must(h.do("PUT", "/api/products/price-lists/"+list.ID+"/active", "pricer", map[string]any{"active": false}, nil), 200, "retire list")
	if q := quote("priceList=" + list.ID + "&quantity=10&on=2026-10-04"); q.Source != "base" {
		t.Fatalf("retired list: %+v", q)
	}
	h.must(h.do("POST", prices+"/remove", "pricer", map[string]any{"product": tornillo.ID, "minQuantity": "1000", "from": "2026-01-01"}, &list), 200, "remove price")
	if len(list.Lines) != 1 {
		t.Fatalf("after removal: %+v", list.Lines)
	}
	h.specialPrices(acme.ID, tornillo.ID, list.ID, org("Cliente").ID)

	// Un producto se retira, nunca se borra; los demás contextos lo ven a través del puerto Catalog.
	h.must(h.do("POST", "/api/products/products/"+tuerca.ID+"/discontinue", "cataloguer", map[string]any{"on": "2026-11-01"}, &tuerca), 200, "discontinue")
	h.must(h.do("POST", "/api/products/products/"+tuerca.ID+"/discontinue", "cataloguer", nil, nil), 422, "discontinued once")
	refs, err := h.prod.Catalog.Products(context.Background(), []string{tornillo.ID, tuerca.ID, fw.NewUUID().String(), "x"})
	h.ok(err)
	if len(refs) != 2 || refs[tuerca.ID].Discontinued != "2026-11-01" || refs[tornillo.ID].Tracking != "lot" || !refs[tornillo.ID].Stocked ||
		refs[tornillo.ID].ExpenseCategory != "goods" || refs[tornillo.ID].StandardCost != "0.0400" {
		t.Fatalf("catalog port: %+v", refs)
	}
}

// specialPrices recorre la cadena de D-148 por HTTP: precio especial del cliente > tarifa del cliente
// > tarifa general de la empresa > precio base (0.125). retired es una tarifa retirada de la empresa.
func (h *host) specialPrices(company, product, retired, customer string) {
	t := h.t
	// La tarifa general: un ajuste de la empresa, que aquí da un puerto falso.
	var general, vip dapp.PriceListDTO
	h.must(h.do("POST", "/api/products/price-lists", "pricer", map[string]any{"company": company, "code": "general", "name": "General"}, &general), 201,
		"general list")
	h.must(h.do("POST", "/api/products/price-lists/"+general.ID+"/prices", "pricer", map[string]any{"product": product, "unitPrice": "0.12",
		"from": "2026-01-01"}, nil), 200, "general price")
	h.generals.Store(company, general.ID)
	// La tarifa del cliente, con un tramo por cantidad más barato que su precio especial.
	h.must(h.do("POST", "/api/products/price-lists", "pricer", map[string]any{"company": company, "code": "vip", "name": "VIP"}, &vip), 201, "vip list")
	for _, p := range []map[string]any{{"product": product, "unitPrice": "0.10", "from": "2026-01-01"},
		{"product": product, "minQuantity": "1000", "unitPrice": "0.07", "from": "2026-01-01"}} {
		h.must(h.do("POST", "/api/products/price-lists/"+vip.ID+"/prices", "pricer", p, nil), 200, "vip price")
	}

	// Precios especiales: su propio permiso, sin solapes, de productos de la empresa.
	special := map[string]any{"company": company, "customer": customer, "product": product, "unitPrice": "0.09", "discount": "5", "from": "2026-01-01",
		"to": "2026-12-31"}
	var sp dapp.SpecialPricesDTO
	h.must(h.do("POST", "/api/products/special-prices", "pricer", special, nil), 403, "pricing lists is not dealing")
	h.must(h.do("POST", "/api/products/special-prices", "outsider", special, nil), 404, "outsider")
	h.must(h.do("POST", "/api/products/special-prices", "dealer", merge(special, map[string]any{"discount": "120"}), nil), 400, "discount")
	h.must(h.do("POST", "/api/products/special-prices", "dealer", merge(special, map[string]any{"product": fw.NewUUID().String()}), nil), 404, "unknown product")
	h.must(h.do("POST", "/api/products/special-prices", "dealer", special, &sp), 200, "special price")
	h.must(h.do("POST", "/api/products/special-prices", "dealer", merge(special, map[string]any{"from": "2026-12-01", "to": "2027-06-30"}), nil), 422, "overlap")
	h.must(h.do("POST", "/api/products/special-prices", "dealer", merge(special, map[string]any{"minQuantity": "5000", "unitPrice": "0.05", "discount": ""}),
		&sp), 200, "special volume price")
	h.must(h.do("GET", "/api/products/special-prices?company="+company+"&customer="+customer, "dealer", nil, &sp), 200, "special prices")
	if sp.ID == "" || sp.Customer != customer || len(sp.Lines) != 2 || sp.Lines[0].UnitPrice != "0.0900" || sp.Lines[0].To != "2026-12-31" {
		t.Fatalf("special prices: %+v", sp)
	}
	var none dapp.SpecialPricesDTO
	h.must(h.do("GET", "/api/products/special-prices?company="+company+"&customer="+fw.NewUUID().String(), "dealer", nil, &none), 200, "no special prices")
	if none.ID != "" || len(none.Lines) != 0 {
		t.Fatalf("no special prices: %+v", none)
	}

	// Ver la cadena con un cliente pide también ver sus precios especiales.
	h.must(h.do("GET", "/api/products/quote?company="+company+"&product="+product+"&customer="+customer+"&quantity=10&on=2026-10-04", "pricer", nil, nil),
		403, "special prices are not price lists")
	h.must(h.do("GET", "/api/products/quote?company="+company+"&product="+product+"&quantity=10&on=2026-10-04", "pricer", nil, nil), 200,
		"quote without a customer")

	// La cadena, un caso por nivel.
	quote := func(query string) contracts.Quote {
		var q contracts.Quote
		h.must(h.do("GET", "/api/products/quote?company="+company+"&product="+product+"&"+query, "dealer", nil, &q), 200, "quote "+query)
		return q
	}
	for query, want := range map[string][2]string{
		"customer=" + customer + "&priceList=" + vip.ID + "&quantity=10&on=2026-10-04":   {"special", "0.0855"},       // 0.09 × 0.95
		"customer=" + customer + "&priceList=" + vip.ID + "&quantity=2000&on=2026-10-04": {"special", "0.0855"},       // gana al tramo de 0.07
		"customer=" + customer + "&priceList=" + vip.ID + "&quantity=6000&on=2026-10-04": {"special", "0.0500"},       // su propio tramo
		"customer=" + customer + "&priceList=" + vip.ID + "&quantity=10&on=2027-02-01":   {"customer_list", "0.1000"}, // el especial caducó
		"priceList=" + vip.ID + "&quantity=2000&on=2026-10-04":                           {"customer_list", "0.0700"},
		"customer=" + customer + "&quantity=10&on=2027-02-01":                            {"default_list", "0.1200"},
		"quantity=10&on=2026-10-04":                                                      {"default_list", "0.1200"},
		"quantity=10&on=2025-10-04":                                                      {"base", "0.1250"},
	} {
		if q := quote(query); q.Source != want[0] || q.Net != want[1] {
			t.Fatalf("%s: %+v, want %v", query, q, want)
		}
	}
	// Una tarifa general que no da precio se salta: ninguna, una que no existe, una de otra empresa,
	// una retirada.
	foreign, err := h.prod.Service.CreatePriceList.Handle(h.adminCtx, dapp.CreatePriceList{Company: fw.NewUUID().String(), Code: "general",
		Name: "Ajena"})
	h.ok(err)
	// Una tarifa del cliente que no existe o es de otra empresa también se salta: la general.
	for what, id := range map[string]string{"unknown": fw.NewUUID().String(), "foreign": foreign.ID} {
		if q := quote("priceList=" + id + "&quantity=10&on=2026-10-04"); q.Source != "default_list" || q.Net != "0.1200" {
			t.Fatalf("customer list %s: %+v", what, q)
		}
	}
	h.must(h.do("PUT", "/api/products/price-lists/"+general.ID+"/active", "pricer", map[string]any{"active": false}, nil), 200, "retire general")
	for what, id := range map[string]string{"none": "", "unknown": fw.NewUUID().String(), "foreign": foreign.ID, "retired": general.ID, "other retired": retired} {
		h.generals.Store(company, id)
		if q := quote("quantity=10&on=2026-10-04"); q.Source != "base" || q.Net != "0.1250" {
			t.Fatalf("general list %s: %+v", what, q)
		}
	}
	h.generals.Delete(company)

	// Borrar un precio especial.
	remove := map[string]any{"company": company, "customer": customer, "product": product, "from": "2026-01-01"}
	h.must(h.do("POST", "/api/products/special-prices/remove", "dealer", remove, &sp), 200, "remove special")
	h.must(h.do("POST", "/api/products/special-prices/remove", "dealer", remove, nil), 404, "remove special twice")
	h.must(h.do("POST", "/api/products/special-prices/remove", "dealer", merge(remove, map[string]any{"customer": fw.NewUUID().String()}), nil), 404,
		"no special prices")
	if len(sp.Lines) != 1 || sp.Lines[0].MinQuantity != "5000" {
		t.Fatalf("after removal: %+v", sp)
	}
}

func TestProducts_CatalogAndPrices_MemoryThenSQLite(t *testing.T) {
	h := compose(t)
	h.scenario("m")

	ctx := context.Background()
	raw, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "host.db")+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	raw.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = raw.Close() })
	db := sqlite.Open(raw, sqlrepo.WithName("sqlite"))
	m, err := sqlrepo.NewMigrator(db, []sqlrepo.MigrationSet{pinfra.Migrations(), dinfra.Migrations()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := h.sw.Swap(ctx, db); err != nil {
		t.Fatal(err)
	}
	h.scenario("s")
}

func TestProducts_LayersRespectTheArchitecture(t *testing.T) {
	const m = "github.com/jhermoso/karpo-fw-go" // el framework
	const e = "github.com/jhermoso/karpo-fw-go" // el ERP: karpo-erp-go al separarlos
	archtest.AssertOnlyImports(t, "domain", false, archtest.Std, m+"/pkg/domain/...", e+"/contexts/products/domain")
	archtest.AssertOnlyImports(t, "contracts", false, archtest.Std)
	archtest.AssertTreeDoesNotImport(t, "application", []string{"/pkg/persistence", "/pkg/distribution", "database/sql", "net/http"})
}
