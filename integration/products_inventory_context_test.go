package integration

import (
	"context"
	"errors"
	"testing"

	"github.com/jhermoso/karpo-fw-go/contexts/inventory"
	iapp "github.com/jhermoso/karpo-fw-go/contexts/inventory/application"
	idomain "github.com/jhermoso/karpo-fw-go/contexts/inventory/domain"
	iinfra "github.com/jhermoso/karpo-fw-go/contexts/inventory/infrastructure"
	"github.com/jhermoso/karpo-fw-go/contexts/parties"
	papp "github.com/jhermoso/karpo-fw-go/contexts/parties/application"
	pdomain "github.com/jhermoso/karpo-fw-go/contexts/parties/domain"
	pinfra "github.com/jhermoso/karpo-fw-go/contexts/parties/infrastructure"
	"github.com/jhermoso/karpo-fw-go/contexts/products"
	dapp "github.com/jhermoso/karpo-fw-go/contexts/products/application"
	dcontracts "github.com/jhermoso/karpo-fw-go/contexts/products/contracts"
	ddomain "github.com/jhermoso/karpo-fw-go/contexts/products/domain"
	dinfra "github.com/jhermoso/karpo-fw-go/contexts/products/infrastructure"
	"github.com/jhermoso/karpo-fw-go/host"
	"github.com/jhermoso/karpo-fw-go/pkg/application/authz"
	fw "github.com/jhermoso/karpo-fw-go/pkg/domain"
	"github.com/jhermoso/karpo-fw-go/pkg/domain/vocab"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/hotswap"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo"
	"github.com/jhermoso/karpo-fw-go/pkg/testing/enginetest"
)

// TestProductsAndInventoryContexts ejecuta Products e Inventory con Parties en cada motor.
// Products: categorías, ida y vuelta de un producto con códigos de barras, componentes y
// proveedores, búsqueda por código de barras (EXISTS sobre la tabla hija) y por nombre, SKU único,
// tarifa con tramos, precios especiales, la tarifa general y la cadena de precios de D-148 (especial
// > tarifa del cliente > tarifa general > precio base) por el puerto Pricing. Inventory: entradas con coste medio ponderado, idempotentes por
// origen, salida, reserva y su salida, traspaso, recuento, la ficha de stock en orden de registro,
// valoración y disponibilidad.
func TestProductsAndInventoryContexts(t *testing.T) {
	for _, e := range enginetest.Engines() {
		if e.Name == enginetest.DotNetGUIDs {
			continue
		}
		t.Run(e.Name, func(t *testing.T) {
			db := enginetest.Open(t, e)
			ctx := context.Background()
			iinfra.DropAll(ctx, db)
			dinfra.DropAll(ctx, db)
			dropPartiesTables(ctx, db)
			m, err := sqlrepo.NewMigrator(db, []sqlrepo.MigrationSet{pinfra.Migrations(), dinfra.Migrations(), iinfra.Migrations()})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := m.Migrate(ctx); err != nil {
				t.Fatal(err)
			}
			sw := hotswap.New(db)
			pm := parties.Compose(sw)
			dm := products.Compose(sw, products.WithSettings(host.ProductsSettings{Profiles: pm.CompanyProfiles}))
			im := inventory.Compose(sw, iinfra.ProductsCatalog{Catalog: dm.Catalog})
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			admin, _ := authz.NewContext(authz.Context{Subject: fw.NewUUID(), SubjectName: "admin", Kind: authz.Service, Permissions: []authz.Permission{authz.Wildcard}})
			admin.GlobalAdmin = true
			actx := authz.WithContext(ctx, admin)
			ps, is := dm.Service, im.Service

			acme, err := pm.Service.RegisterOrganization.Handle(actx, papp.RegisterOrganization{LegalName: "Acme, S.A.", Roles: []string{pdomain.RoleInternalOrganization.String()}})
			must(err)
			proveedor, err := pm.Service.RegisterOrganization.Handle(actx, papp.RegisterOrganization{LegalName: "Tornillería, S.L."})
			must(err)

			// Products.
			cat, err := ps.CreateCategory.Handle(actx, dapp.CreateCategory{Company: acme.ID, Code: "torn", Name: "Tornillería"})
			must(err)
			tuerca, err := ps.RegisterProduct.Handle(actx, dapp.RegisterProduct{Company: acme.ID, SKU: "TUE-M8", DetailsInput: dapp.DetailsInput{
				Name: "Tuerca M8", Kind: "good", UoM: "ea", BasePrice: "0.05", Stocked: true}})
			must(err)
			tornillo, err := ps.RegisterProduct.Handle(actx, dapp.RegisterProduct{Company: acme.ID, SKU: "tor-m8", DetailsInput: dapp.DetailsInput{
				Name: "Tornillo M8 zincado", Description: "DIN 933", Kind: "good", UoM: "ea", Category: cat.ID, TaxCode: "G21", ExpenseCategory: "goods",
				BasePrice: "0.125", StandardCost: "0.04", ForSale: true, ForPurchase: true, Stocked: true, Tracking: "lot",
				Barcodes:   []dapp.BarcodeInput{{Type: "ean-13", Value: "8412345678905"}, {Type: "internal", Value: "T-M8"}},
				Components: []dapp.ComponentInput{{Product: tuerca.ID, Quantity: "1.5"}},
				Suppliers:  []dapp.SupplierInput{{Supplier: proveedor.ID, Code: "M8-ZN", LeadDays: 7, Preferred: true}}}})
			must(err)
			if _, err := ps.RegisterProduct.Handle(actx, dapp.RegisterProduct{Company: acme.ID, SKU: "TOR-M8", DetailsInput: dapp.DetailsInput{
				Name: "Otro", Kind: "good", UoM: "ea"}}); !errors.Is(err, fw.ErrRuleViolation) {
				t.Fatalf("duplicate SKU: %v", err)
			}
			if _, err := ps.RegisterProduct.Handle(actx, dapp.RegisterProduct{Company: acme.ID, SKU: "X", DetailsInput: dapp.DetailsInput{
				Name: "Otro", Kind: "good", UoM: "ea", Barcodes: []dapp.BarcodeInput{{Type: "internal", Value: "T-M8"}}}}); !errors.Is(err, fw.ErrRuleViolation) {
				t.Fatalf("duplicate barcode: %v", err)
			}
			tid, _ := ddomain.ParseProductID(tornillo.ID)
			got, err := ps.GetProduct.Handle(actx, dapp.GetProduct{ID: tid})
			if err != nil || got.SKU != "TOR-M8" || got.Description != "DIN 933" || got.Category != cat.ID || got.BasePrice != "0.1250" || got.Tracking != "lot" ||
				len(got.Barcodes) != 2 || got.Barcodes[1].Value != "T-M8" || len(got.Components) != 1 || got.Components[0].Quantity != "1.5" ||
				len(got.Suppliers) != 1 || !got.Suppliers[0].Preferred || got.Suppliers[0].LeadDays != 7 {
				t.Fatalf("product round trip: %+v %v", got, err)
			}
			// Una lista y no un mapa: SearchProducts lleva IDs (B-15) y ya no es comparable.
			for _, c := range []struct {
				query dapp.SearchProducts
				want  int
			}{{dapp.SearchProducts{Company: acme.ID, Barcode: "8412345678905"}, 1}, {dapp.SearchProducts{Company: acme.ID, Text: "ZINCADO"}, 1},
				{dapp.SearchProducts{Company: acme.ID, Text: "tue-m8"}, 1}, {dapp.SearchProducts{Company: acme.ID, Category: cat.ID}, 1},
				{dapp.SearchProducts{Company: acme.ID, Kind: "good"}, 2}, {dapp.SearchProducts{Company: acme.ID, Barcode: "nope"}, 0}} {
				query, want := c.query, c.want
				page, err := ps.SearchProducts.Handle(actx, query)
				if err != nil || len(page.Items) != want {
					t.Fatalf("search %+v: %d %v", query, len(page.Items), err)
				}
			}
			pl, err := ps.CreatePriceList.Handle(actx, dapp.CreatePriceList{Company: acme.ID, Code: "mayor", Name: "Mayoristas"})
			must(err)
			plid, _ := ddomain.ParsePriceListID(pl.ID)
			_, err = ps.SetPrice.Handle(actx, dapp.SetPrice{ID: plid, Product: tornillo.ID, UnitPrice: "0.10", From: vocab.MustDate(2026, 1, 1), To: vocab.MustDate(2026, 12, 31)})
			must(err)
			_, err = ps.SetPrice.Handle(actx, dapp.SetPrice{ID: plid, Product: tornillo.ID, MinQuantity: "1000", UnitPrice: "0.08", Discount: "5", From: vocab.MustDate(2026, 1, 1)})
			must(err)
			if _, err := ps.SetPrice.Handle(actx, dapp.SetPrice{ID: plid, Product: tornillo.ID, UnitPrice: "0.09", From: vocab.MustDate(2026, 6, 1)}); !errors.Is(err, fw.ErrRuleViolation) {
				t.Fatalf("overlap: %v", err)
			}
			pl, err = ps.GetPriceList.Handle(actx, dapp.GetPriceList{ID: plid})
			if err != nil || len(pl.Lines) != 2 || pl.Lines[0].To != "2026-12-31" || pl.Lines[1].MinQuantity != "1000" || pl.Lines[1].To != "" {
				t.Fatalf("price list round trip: %+v %v", pl, err)
			}
			quote := func(customer, list, qty, on string) dcontracts.Quote {
				t.Helper()
				q, err := dm.Pricing.Quote(ctx, dcontracts.QuoteRequest{Company: acme.ID, Customer: customer, Product: tornillo.ID, PriceList: list,
					Quantity: qty, On: on})
				must(err)
				return q
			}
			if q := quote("", pl.ID, "2500", "2026-10-04"); q.Net != "0.0760" || q.Source != "customer_list" {
				t.Fatalf("quote: %+v", q)
			}

			// Tarifa general (el ajuste default_price_list del perfil de la empresa en Parties) y precios
			// especiales de un cliente.
			general, err := ps.CreatePriceList.Handle(actx, dapp.CreatePriceList{Company: acme.ID, Code: "general", Name: "General"})
			must(err)
			gid, _ := ddomain.ParsePriceListID(general.ID)
			_, err = ps.SetPrice.Handle(actx, dapp.SetPrice{ID: gid, Product: tornillo.ID, UnitPrice: "0.12", From: vocab.MustDate(2026, 1, 1)})
			must(err)
			acmeID, _ := pdomain.ParsePartyID(acme.ID)
			_, err = pm.Service.SetInternalOrganizationProfile.Handle(actx, papp.SetInternalOrganizationProfile{ID: acmeID, DefaultPriceList: general.ID})
			must(err)
			cliente, err := pm.Service.RegisterOrganization.Handle(actx, papp.RegisterOrganization{LegalName: "Cliente, S.L."})
			must(err)
			_, err = ps.SetSpecialPrice.Handle(actx, dapp.SetSpecialPrice{Company: acme.ID, Customer: cliente.ID, Product: tornillo.ID, UnitPrice: "0.09",
				Discount: "5", From: vocab.MustDate(2026, 1, 1), To: vocab.MustDate(2026, 12, 31)})
			must(err)
			if _, err := ps.SetSpecialPrice.Handle(actx, dapp.SetSpecialPrice{Company: acme.ID, Customer: cliente.ID, Product: tornillo.ID, UnitPrice: "0.08",
				From: vocab.MustDate(2026, 6, 1)}); !errors.Is(err, fw.ErrRuleViolation) {
				t.Fatalf("special overlap: %v", err)
			}
			_, err = ps.SetSpecialPrice.Handle(actx, dapp.SetSpecialPrice{Company: acme.ID, Customer: cliente.ID, Product: tornillo.ID, MinQuantity: "5000",
				UnitPrice: "0.05", From: vocab.MustDate(2026, 1, 1)})
			must(err)
			sp, err := ps.GetSpecialPrices.Handle(actx, dapp.GetSpecialPrices{Company: acme.ID, Customer: cliente.ID})
			if err != nil || len(sp.Lines) != 2 || sp.Lines[0].UnitPrice != "0.0900" || sp.Lines[0].Discount != "5.00" || sp.Lines[0].To != "2026-12-31" ||
				sp.Lines[1].MinQuantity != "5000" || sp.Lines[1].To != "" {
				t.Fatalf("special prices round trip: %+v %v", sp, err)
			}
			for _, c := range []struct{ customer, list, qty, on, source, net string }{
				{cliente.ID, pl.ID, "2500", "2026-10-04", "special", "0.0855"},       // gana al tramo de 1000 de la tarifa
				{cliente.ID, pl.ID, "6000", "2026-10-04", "special", "0.0500"},       // su propio tramo
				{cliente.ID, pl.ID, "2500", "2027-02-01", "customer_list", "0.0760"}, // el especial de 2026 caducó
				{"", pl.ID, "10", "2026-10-04", "customer_list", "0.1000"},
				{cliente.ID, "", "10", "2027-02-01", "default_list", "0.1200"},
				{"", "", "10", "2025-10-04", "base", "0.1250"},
			} {
				if q := quote(c.customer, c.list, c.qty, c.on); q.Source != c.source || q.Net != c.net {
					t.Fatalf("chain %+v: %+v", c, q)
				}
			}
			_, err = ps.SetPriceListActive.Handle(actx, dapp.SetPriceListActive{ID: gid, Active: false})
			must(err)
			if q := quote(cliente.ID, "", "10", "2027-02-01"); q.Source != "base" || q.Net != "0.1250" {
				t.Fatalf("a retired general list is skipped: %+v", q)
			}
			sp, err = ps.RemoveSpecialPrice.Handle(actx, dapp.RemoveSpecialPrice{Company: acme.ID, Customer: cliente.ID, Product: tornillo.ID,
				From: vocab.MustDate(2026, 1, 1)})
			if err != nil || len(sp.Lines) != 1 {
				t.Fatalf("remove special price: %+v %v", sp, err)
			}

			// Inventory.
			al1, err := is.CreateWarehouse.Handle(actx, iapp.CreateWarehouse{Company: acme.ID, Code: "al1", Name: "Central"})
			must(err)
			al2, err := is.CreateWarehouse.Handle(actx, iapp.CreateWarehouse{Company: acme.ID, Code: "al2", Name: "Tienda"})
			must(err)
			if _, err := is.CreateWarehouse.Handle(actx, iapp.CreateWarehouse{Company: acme.ID, Code: "AL1", Name: "Otro"}); !errors.Is(err, fw.ErrRuleViolation) {
				t.Fatalf("duplicate warehouse: %v", err)
			}
			if _, err := is.Receive.Handle(actx, iapp.Receive{Warehouse: al1.ID, Product: tornillo.ID, Quantity: "100", UnitCost: "2"}); !errors.Is(err, fw.ErrRuleViolation) {
				t.Fatalf("lot required: %v", err)
			}
			r1 := iapp.Receive{Warehouse: al1.ID, Product: tornillo.ID, Quantity: "100", UnitCost: "2", Date: vocab.MustDate(2026, 10, 1), Lot: "L-1",
				SourceType: "purchases.receipt", SourceID: "ALB-1"}
			a, err := is.Receive.Handle(actx, r1)
			must(err)
			b, err := is.Receive.Handle(actx, r1)
			if err != nil || a.ID != b.ID {
				t.Fatalf("idempotent receipt: %v", err)
			}
			_, err = is.Receive.Handle(actx, iapp.Receive{Warehouse: al1.ID, Product: tornillo.ID, Quantity: "300", UnitCost: "3", Date: vocab.MustDate(2026, 10, 1), Lot: "L-2"})
			must(err)
			out, err := is.Issue.Handle(actx, iapp.Issue{Warehouse: al1.ID, Product: tornillo.ID, Quantity: "150.5", Date: vocab.MustDate(2026, 10, 2), Lot: "L-1"})
			if err != nil || out.UnitCost != "2.7500" || out.Value != "-413.88" || out.Balance != "249.5" {
				t.Fatalf("issue: %+v %v", out, err)
			}
			if _, err := is.Issue.Handle(actx, iapp.Issue{Warehouse: al1.ID, Product: tornillo.ID, Quantity: "250", Lot: "L-1"}); !errors.Is(err, fw.ErrRuleViolation) {
				t.Fatalf("insufficient stock: %v", err)
			}
			res, err := is.Reserve.Handle(actx, iapp.Reserve{Warehouse: al1.ID, Product: tornillo.ID, Quantity: "200", SourceType: "orders.sales-order", SourceID: "SO-1"})
			must(err)
			if _, err := is.Issue.Handle(actx, iapp.Issue{Warehouse: al1.ID, Product: tornillo.ID, Quantity: "50", Lot: "L-1"}); !errors.Is(err, fw.ErrRuleViolation) {
				t.Fatalf("reserved stock is not taken: %v", err)
			}
			_, err = is.Issue.Handle(actx, iapp.Issue{Warehouse: al1.ID, Product: tornillo.ID, Quantity: "120", Lot: "L-2", Reservation: res.ID, Date: vocab.MustDate(2026, 10, 2)})
			must(err)
			rid, _ := idomain.ParseReservationID(res.ID)
			res, err = is.Release.Handle(actx, iapp.Release{ID: rid})
			if err != nil || res.Open != "0" {
				t.Fatalf("release: %+v %v", res, err)
			}
			moves, err := is.Transfer.Handle(actx, iapp.Transfer{From: al1.ID, To: al2.ID, Product: tornillo.ID, Quantity: "29.5", Date: vocab.MustDate(2026, 10, 3), Lot: "L-2"})
			if err != nil || len(moves) != 2 || moves[1].UnitCost != "2.7500" {
				t.Fatalf("transfer: %+v %v", moves, err)
			}
			lvl, err := is.Adjust.Handle(actx, iapp.Adjust{Warehouse: al1.ID, Product: tornillo.ID, Counted: "98", Date: vocab.MustDate(2026, 10, 4), Reason: "Recuento"})
			if err != nil || lvl.OnHand != "98" || lvl.Reserved != "0" || lvl.AverageCost != "2.7500" || lvl.SKU != "TOR-M8" {
				t.Fatalf("count: %+v %v", lvl, err)
			}
			card, err := is.Ledger.Handle(actx, iapp.GetLedger{Company: acme.ID, Warehouse: al1.ID, Product: tornillo.ID})
			must(err)
			if len(card.Items) != 6 || card.Items[0].Lot != "L-1" || card.Items[0].SourceID != "ALB-1" || card.Items[4].Kind != "transfer-out" ||
				card.Items[5].Kind != "adjustment" || card.Items[5].Quantity != "-2" || card.Items[5].Seq != 6 {
				t.Fatalf("stock card: %+v", card.Items)
			}
			oct3, err := is.Ledger.Handle(actx, iapp.GetLedger{Company: acme.ID, From: "2026-10-03"})
			if err != nil || len(oct3.Items) != 3 {
				t.Fatalf("ledger from 3 October: %+v %v", oct3.Items, err)
			}
			val, err := is.Valuation.Handle(actx, iapp.GetValuation{Company: acme.ID})
			// (98 + 29.5) × 2.75 = 269.50 + 81.13
			if err != nil || val.Total != "350.63" || len(val.Lines) != 1 || val.Lines[0].OnHand != "127.5" {
				t.Fatalf("valuation: %+v %v", val, err)
			}
			av, err := im.Availability.Stock(ctx, acme.ID, tornillo.ID, al2.ID)
			if err != nil || av.Available != "29.5" {
				t.Fatalf("availability: %+v %v", av, err)
			}
			wid, _ := idomain.ParseWarehouseID(al2.ID)
			if _, err := is.CloseWarehouse.Handle(actx, iapp.CloseWarehouse{ID: wid}); !errors.Is(err, fw.ErrRuleViolation) {
				t.Fatalf("close a warehouse with stock: %v", err)
			}
		})
	}
}
