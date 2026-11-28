package integration

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/jhermoso/karpo-fw-go/contexts/billing"
	bapp "github.com/jhermoso/karpo-fw-go/contexts/billing/application"
	bdomain "github.com/jhermoso/karpo-fw-go/contexts/billing/domain"
	binfra "github.com/jhermoso/karpo-fw-go/contexts/billing/infrastructure"
	fcinfra "github.com/jhermoso/karpo-fw-go/contexts/facilities/infrastructure"
	"github.com/jhermoso/karpo-fw-go/contexts/fiscal"
	fapp "github.com/jhermoso/karpo-fw-go/contexts/fiscal/application"
	finfra "github.com/jhermoso/karpo-fw-go/contexts/fiscal/infrastructure"
	ginfra "github.com/jhermoso/karpo-fw-go/contexts/geography/infrastructure"
	hinfra "github.com/jhermoso/karpo-fw-go/contexts/hr/infrastructure"
	"github.com/jhermoso/karpo-fw-go/contexts/parties"
	papp "github.com/jhermoso/karpo-fw-go/contexts/parties/application"
	pdomain "github.com/jhermoso/karpo-fw-go/contexts/parties/domain"
	pinfra "github.com/jhermoso/karpo-fw-go/contexts/parties/infrastructure"
	yinfra "github.com/jhermoso/karpo-fw-go/contexts/payroll/infrastructure"
	"github.com/jhermoso/karpo-fw-go/host"
	"github.com/jhermoso/karpo-fw-go/pkg/application/authz"
	fw "github.com/jhermoso/karpo-fw-go/pkg/domain"
	"github.com/jhermoso/karpo-fw-go/pkg/domain/vocab"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/hotswap"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo"
	"github.com/jhermoso/karpo-fw-go/pkg/testing/enginetest"
)

// TestBillingContext ejecuta Billing con Fiscal y Parties en cada motor: series, líneas de factura
// con decimales exactos, impuestos calculados por la jurisdicción española y congelados al emitir,
// numeración sin huecos en la misma transacción, factura rectificativa que referencia a la
// original (FK a sí misma).
func TestBillingContext(t *testing.T) {
	for _, e := range enginetest.Engines() {
		if e.Name == enginetest.DotNetGUIDs {
			continue
		}
		t.Run(e.Name, func(t *testing.T) {
			db := enginetest.Open(t, e)
			ctx := context.Background()
			binfra.DropAll(ctx, db)
			finfra.DropAll(ctx, db)
			yinfra.DropAll(ctx, db)
			hinfra.DropAll(ctx, db)
			fcinfra.DropAll(ctx, db)
			ginfra.DropAll(ctx, db)
			dropPartiesTables(ctx, db)
			m, err := sqlrepo.NewMigrator(db, []sqlrepo.MigrationSet{pinfra.Migrations(), finfra.Migrations(), binfra.Migrations()})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := m.Migrate(ctx); err != nil {
				t.Fatal(err)
			}
			sw := hotswap.New(db)
			pm := parties.Compose(sw)
			fm := fiscal.Compose(sw, finfra.PartiesIdentities{TaxIdentities: pm.TaxIdentities})
			pricing := &fixedPricing{product: bdomain.ProductID{UUID: fw.NewUUID()}}
			bm := billing.Compose(sw, binfra.FiscalTaxes{Engine: fm.TaxEngine}, binfra.PartiesIdentities{TaxIdentities: pm.TaxIdentities},
				billing.WithSettings(host.BillingSettings{Profiles: pm.CompanyProfiles}), billing.WithPricing(pricing, pricing))
			admin, _ := authz.NewContext(authz.Context{Subject: fw.NewUUID(), SubjectName: "admin", Kind: authz.Service, Permissions: []authz.Permission{authz.Wildcard}})
			admin.GlobalAdmin = true
			actx := authz.WithContext(ctx, admin)
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}

			acme, err := pm.Service.RegisterOrganization.Handle(actx, papp.RegisterOrganization{LegalName: "Acme", Roles: []string{pdomain.RoleInternalOrganization.String()}})
			must(err)
			ana, err := pm.Service.RegisterPerson.Handle(actx, papp.RegisterPerson{GivenName: "Ana", FirstSurname: "García"})
			must(err)
			for party, d := range map[string][2]string{acme.ID: {"c0000000-0004-0000-0000-000000000003", "A58818501"}, ana.ID: {"c0000000-0004-0000-0000-000000000002", "12345678Z"}} {
				id, _ := pdomain.ParsePartyID(party)
				_, err := pm.Service.AddIdentification.Handle(actx, papp.AddIdentification{PartyID: id, DocumentType: d[0], Country: "ES", Number: d[1], Primary: true})
				must(err)
			}
			// Domicilio fiscal: el de facturación de Acme gana al de por defecto (plan Sage, T1-G2).
			acmeID, _ := pdomain.ParsePartyID(acme.ID)
			for purpose, line := range map[string]string{"default": "Gran Vía 1", "billing": "Mayor 2"} {
				_, err = pm.Service.AddContact.Handle(actx, papp.AddContact{PartyID: acmeID, Kind: "postal", Purposes: []string{purpose},
					Address: &papp.AddressDTO{StreetType: "CL", Line1: line, Floor: "3", Line2: "Edificio Norte", PostalCode: "28013", Locality: "Madrid", Region: "Madrid", Country: "ES"}})
				must(err)
			}
			// El domicilio fiscal de Ana: sin él no se emite una factura completa (D-147).
			anaID, _ := pdomain.ParsePartyID(ana.ID)
			_, err = pm.Service.AddContact.Handle(actx, papp.AddContact{PartyID: anaID, Kind: "postal", Purposes: []string{"default"},
				Address: &papp.AddressDTO{Line1: "Plaza de España 7", PostalCode: "28008", Locality: "Madrid", Country: "ES"}})
			must(err)
			_, err = fm.Service.CreateRate.Handle(actx, fapp.CreateRate{Type: "vat", Territory: "common", Code: "G21", Description: "General", Rate: "21",
				Surcharge: "5.2", From: vocab.MustDate(2012, 9, 1)})
			must(err)
			_, err = fm.Service.CreateTreatment.Handle(actx, fapp.CreateTreatment{Territory: "common", Code: "E1", Description: "Exenta", Kind: "exempt"})
			must(err)
			_, err = fm.Service.RegisterTaxpayer.Handle(actx, fapp.RegisterTaxpayer{Organization: acme.ID, TermsInput: fapp.TermsInput{Territory: "common", FiscalYearStartMonth: 1}})
			must(err)

			svc := bm.Service
			fa, err := svc.OpenSeries.Handle(actx, bapp.OpenSeries{Seller: acme.ID, Code: "FA", Year: 2026})
			must(err)
			rs, err := svc.OpenSeries.Handle(actx, bapp.OpenSeries{Seller: acme.ID, Code: "R", Year: 2026, Corrective: true})
			must(err)
			inv, err := svc.DraftInvoice.Handle(actx, bapp.DraftInvoice{Seller: acme.ID, Customer: ana.ID, DetailsInput: bapp.DetailsInput{Description: "Servicios de septiembre",
				OperationDate: vocab.MustDate(2026, 9, 15), DueDate: vocab.MustDate(2026, 10, 31), EquivalenceSurcharge: true}})
			must(err)
			id, _ := bdomain.ParseInvoiceID(inv.ID)
			for _, l := range []bapp.AddLine{
				{ID: id, Description: "Consultoría", Quantity: "3", UnitPrice: "10.03", TaxCode: "G21"},
				{ID: id, Description: "Unidades", Quantity: "2.5", UnitPrice: "19.999", Discount: "12.5", TaxCode: "G21"},
				{ID: id, Description: "Formación", Quantity: "1", UnitPrice: "50", Treatment: "E1"},
			} {
				_, err = svc.AddLine.Handle(actx, l)
				must(err)
			}
			inv, err = svc.Issue.Handle(actx, bapp.IssueInvoice{ID: id, Series: fa.ID, Date: vocab.MustDate(2026, 9, 28)})
			must(err)
			// 2.5 × 19.999 = 49.9975 − 12.5 % = 43.747… → 43.75; G21 base 30.09 + 43.75 = 73.84 → 15.51; recargo 3.84.
			got, err := svc.GetInvoice.Handle(actx, bapp.GetInvoice{ID: id})
			if err != nil || got.Number != "FA-2026-000001" || got.Lines[1].Net != "43.75" || got.Lines[1].Quantity != "2.5" || got.Lines[1].UnitPrice != "19.999" ||
				got.Taxes.Net != "123.84" || got.Taxes.Tax != "15.51" || got.Taxes.Surcharge != "3.84" || got.Taxes.Total != "143.19" ||
				len(got.Taxes.Lines) != 2 || got.Taxes.Lines[0].SurchargeRate != "5.20" || got.OperationDate != "2026-09-15" || got.CustomerNIF != "12345678Z" {
				t.Fatalf("round trip: %+v %+v %v", got, got.Taxes, err)
			}
			if a := got.SellerAddress; a == nil || a.Street != "CL Mayor 2 planta 3, Edificio Norte" || a.PostalCode != "28013" || a.Locality != "Madrid" ||
				a.Region != "Madrid" || a.Country != "ES" || got.CustomerAddress == nil || got.CustomerAddress.Street != "Plaza de España 7" {
				t.Fatalf("fiscal addresses: %+v %+v", got.SellerAddress, got.CustomerAddress)
			}
			if _, err := svc.AddLine.Handle(actx, bapp.AddLine{ID: id, Description: "X", Quantity: "1", UnitPrice: "1", TaxCode: "G21"}); !errors.Is(err, fw.ErrRuleViolation) {
				t.Fatalf("immutable: %v", err)
			}
			fix, err := svc.DraftInvoice.Handle(actx, bapp.DraftInvoice{Seller: acme.ID, Corrects: inv.ID, Reason: "R4"})
			must(err)
			fixID, _ := bdomain.ParseInvoiceID(fix.ID)
			_, err = svc.AddLine.Handle(actx, bapp.AddLine{ID: fixID, Description: "Abono", Quantity: "-1", UnitPrice: "10.03", TaxCode: "G21"})
			must(err)
			fix, err = svc.Issue.Handle(actx, bapp.IssueInvoice{ID: fixID, Series: rs.ID, Date: vocab.MustDate(2026, 9, 29)})
			if err != nil || fix.Number != "R-2026-000001" || fix.Corrects != inv.ID || fix.Taxes.Tax != "-2.11" || fix.Taxes.Surcharge != "-0.52" {
				t.Fatalf("corrective: %+v %v", fix, err)
			}
			page, err := svc.SearchInvoices.Handle(actx, bapp.SearchInvoices{Seller: acme.ID, Status: "issued", From: "2026-09-28", To: "2026-09-28"})
			if err != nil || page.Total != 1 {
				t.Fatalf("search by issue date in SQL: %+v %v", page, err)
			}
			billingConcurrentIssue(actx, t, db, svc, acme.ID, ana.ID)
			pricing.seller = bdomain.OrganizationID{UUID: fw.MustParseUUID(acme.ID)}
			billingProductLine(actx, t, svc, pricing.product, acme.ID, ana.ID)
			billingCompanySettings(actx, t, pm, svc, acme.ID, ana.ID)
			if err := m.Verify(ctx); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// billingCompanySettings comprueba los ajustes de la empresa de D-144 en el motor: el patrón de las
// series (con barra, que la regla fija no admite), el redondeo del bruto y un precio de 6 decimales
// en la columna ampliada por la migración 9 de Billing; la factura emitida guarda su cálculo y no
// cambia cuando la empresa cambia sus ajustes.
func billingCompanySettings(ctx context.Context, t *testing.T, pm *parties.Module, svc *bapp.Service, seller, customer string) {
	t.Helper()
	sellerID, _ := pdomain.ParsePartyID(seller)
	six := 6
	if _, err := pm.Service.SetInternalOrganizationProfile.Handle(ctx, papp.SetInternalOrganizationProfile{ID: sellerID,
		LineRounding: pdomain.LineRoundingGrossThenDiscount, PriceDecimals: &six}); err != nil {
		t.Fatal(err)
	}
	if _, err := pm.Service.SetInternalOrganizationCodePattern.Handle(ctx, papp.SetInternalOrganizationCodePattern{ID: sellerID,
		Kind: pdomain.CodeKindInvoiceSeries, Pattern: `F[A-Z]/[0-9]{2}`}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.OpenSeries.Handle(ctx, bapp.OpenSeries{Seller: seller, Code: "FS", Year: 2026}); !isRuleViolation(err, "billing.series_code_pattern") {
		t.Fatalf("a series that does not match the pattern: %v", err)
	}
	sr, err := svc.OpenSeries.Handle(ctx, bapp.OpenSeries{Seller: seller, Code: "FS/26", Year: 2026})
	if err != nil {
		t.Fatal(err)
	}
	inv, err := svc.DraftInvoice.Handle(ctx, bapp.DraftInvoice{Seller: seller, Customer: customer, DetailsInput: bapp.DetailsInput{Description: "Energía"}})
	if err != nil {
		t.Fatal(err)
	}
	id, _ := bdomain.ParseInvoiceID(inv.ID)
	for _, l := range []bapp.AddLine{
		{ID: id, Description: "Tornillo", Quantity: "1", UnitPrice: "0.125", Discount: "50", TaxCode: "G21"}, // 0.07 (0.06 una sola vez)
		{ID: id, Description: "Kilovatio", Quantity: "1000", UnitPrice: "0.123456", TaxCode: "G21"},          // 123.46
	} {
		if _, err := svc.AddLine.Handle(ctx, l); err != nil {
			t.Fatal(err)
		}
	}
	issued, err := svc.Issue.Handle(ctx, bapp.IssueInvoice{ID: id, Series: sr.ID, Date: vocab.MustDate(2026, 9, 30)})
	if err != nil || issued.Number != "FS/26-2026-000001" || issued.Net != "123.53" {
		t.Fatalf("issued with the settings: %+v %v", issued, err)
	}
	if _, err := pm.Service.SetInternalOrganizationProfile.Handle(ctx, papp.SetInternalOrganizationProfile{ID: sellerID}); err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetInvoice.Handle(ctx, bapp.GetInvoice{ID: id})
	if err != nil || got.LineRounding != "gross_then_discount" || got.PriceDecimals != 6 || got.Lines[0].Net != "0.07" ||
		got.Lines[1].UnitPrice != "0.123456" || got.Lines[1].Net != "123.46" || got.Taxes.Net != "123.53" {
		t.Fatalf("an issued invoice keeps its calculation: %+v %v", got, err)
	}
}

// fixedPricing es un Products y un Orders de mentira (D-148): un solo producto del vendedor, a 2.5
// con un 5 % de su precio especial, y un 10 % de descuento de cliente para todos.
type fixedPricing struct {
	seller  bdomain.OrganizationID
	product bdomain.ProductID
}

func (f *fixedPricing) Product(_ context.Context, id bdomain.ProductID) (bdomain.Product, bool, error) {
	return bdomain.Product{Company: f.seller, Name: "Tornillo M8", TaxCode: "G21", Sellable: true}, id == f.product, nil
}

func (f *fixedPricing) Price(context.Context, bdomain.PriceRequest) (bdomain.Price, error) {
	return bdomain.Price{UnitPrice: vocab.MustDecimal("2.5"), Discount: vocab.MustDecimal("5"), Source: bdomain.PriceSpecial}, nil
}

func (f *fixedPricing) Terms(context.Context, bdomain.OrganizationID, bdomain.PartyID) (bdomain.Terms, error) {
	return bdomain.Terms{Discount: vocab.MustDecimal("10")}, nil
}

// billingProductLine guarda en el motor una línea con producto y precio automático (D-148, migración
// 12 de Billing): el producto y el nivel del precio vuelven de las columnas product y price_source,
// con el descuento encadenado; la línea sin producto los deja nulos.
func billingProductLine(ctx context.Context, t *testing.T, svc *bapp.Service, product bdomain.ProductID, seller, customer string) {
	t.Helper()
	inv, err := svc.DraftInvoice.Handle(ctx, bapp.DraftInvoice{Seller: seller, Customer: customer, DetailsInput: bapp.DetailsInput{Description: "Tornillería",
		OperationDate: vocab.MustDate(2026, 10, 15)}})
	if err != nil {
		t.Fatal(err)
	}
	id, _ := bdomain.ParseInvoiceID(inv.ID)
	for _, l := range []bapp.AddLine{{ID: id, Product: product.String(), Quantity: "4"}, {ID: id, Description: "Portes", Quantity: "1", UnitPrice: "5", TaxCode: "G21"}} {
		if _, err := svc.AddLine.Handle(ctx, l); err != nil {
			t.Fatal(err)
		}
	}
	got, err := svc.GetInvoice.Handle(ctx, bapp.GetInvoice{ID: id})
	if err != nil || len(got.Lines) != 2 {
		t.Fatalf("a draft with a product line: %+v %v", got, err)
	}
	withProduct, without := got.Lines[0], got.Lines[1]
	if withProduct.Product == "" {
		withProduct, without = without, withProduct
	}
	// 4 × 2.5 × 0,95 × 0,90 = 8.55
	if withProduct.Product != product.String() || withProduct.PriceSource != "special" || withProduct.UnitPrice != "2.5" || withProduct.Discount != "14.50" ||
		withProduct.Net != "8.55" || withProduct.TaxCode != "G21" || withProduct.Description != "Tornillo M8" || without.Product != "" || without.PriceSource != "" {
		t.Fatalf("product and price source in the engine: %+v", got.Lines)
	}
}

func isRuleViolation(err error, code string) bool {
	var rv *fw.RuleViolationError
	return errors.As(err, &rv) && rv.Code == code
}

// billingConcurrentIssue emite veinte borradores a la vez en la misma serie (plan Sage, T0): todos
// se emiten, sin números repetidos ni huecos, y una fecha anterior a la última se rechaza. Después comprueba que el índice único rechaza un
// número repetido aunque se escriba sin pasar por la serie.
func billingConcurrentIssue(ctx context.Context, t *testing.T, db *sqlrepo.DB, svc *bapp.Service, seller, customer string) {
	t.Helper()
	sr, err := svc.OpenSeries.Handle(ctx, bapp.OpenSeries{Seller: seller, Code: "FC", Year: 2026})
	if err != nil {
		t.Fatal(err)
	}
	const n = 20
	ids := make([]bdomain.InvoiceID, n)
	for i := range ids {
		inv, err := svc.DraftInvoice.Handle(ctx, bapp.DraftInvoice{Seller: seller, Customer: customer, DetailsInput: bapp.DetailsInput{Description: "Cuota mensual"}})
		if err != nil {
			t.Fatal(err)
		}
		ids[i], _ = bdomain.ParseInvoiceID(inv.ID)
		if _, err := svc.AddLine.Handle(ctx, bapp.AddLine{ID: ids[i], Description: "Cuota", Quantity: "1", UnitPrice: "10", TaxCode: "G21"}); err != nil {
			t.Fatal(err)
		}
	}
	numbers := make([]string, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range ids {
		wg.Go(func() {
			inv, err := svc.Issue.Handle(ctx, bapp.IssueInvoice{ID: ids[i], Series: sr.ID, Date: vocab.MustDate(2026, 9, 30)})
			numbers[i], errs[i] = inv.Number, err
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Fatalf("simultaneous issues: %v", err)
	}
	// Una fecha anterior a la última de la serie se rechaza sin gastar número.
	late, err := svc.DraftInvoice.Handle(ctx, bapp.DraftInvoice{Seller: seller, Customer: customer, DetailsInput: bapp.DetailsInput{Description: "Cuota mensual"}})
	if err != nil {
		t.Fatal(err)
	}
	lateID, _ := bdomain.ParseInvoiceID(late.ID)
	if _, err := svc.AddLine.Handle(ctx, bapp.AddLine{ID: lateID, Description: "Cuota", Quantity: "1", UnitPrice: "10", TaxCode: "G21"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Issue.Handle(ctx, bapp.IssueInvoice{ID: lateID, Series: sr.ID, Date: vocab.MustDate(2026, 9, 29)}); !isRuleViolation(err, "billing.series_date_backwards") {
		t.Fatalf("an issue date earlier than the last one of the series: %v", err)
	}
	if got, err := svc.Issue.Handle(ctx, bapp.IssueInvoice{ID: lateID, Series: sr.ID, Date: vocab.MustDate(2026, 10, 1)}); err != nil || got.Number != "FC-2026-000021" {
		t.Fatalf("the next issue date: %+v %v", got, err)
	}
	slices.Sort(numbers)
	for i, got := range numbers {
		if want := fmt.Sprintf("FC-2026-%06d", i+1); got != want {
			t.Fatalf("numbers of the simultaneous issues: %v", numbers)
		}
	}

	first, err := svc.GetInvoice.Handle(ctx, bapp.GetInvoice{ID: ids[0]})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Update(ctx, "bil_invoices", sqlrepo.Values{"invoice_number": first.Number}, sqlrepo.Values{"id": ids[1].UUID})
	if !db.ViolatesUnique(err, "bil_invoices", "ux_bil_invoices_number", "series_id", "invoice_number") {
		t.Fatalf("a repeated number in a series: %v", err)
	}
}
