package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jhermoso/karpo-fw-go/contexts/geography"
	gapp "github.com/jhermoso/karpo-fw-go/contexts/geography/application"
	"github.com/jhermoso/karpo-fw-go/contexts/geography/contracts"
	gdomain "github.com/jhermoso/karpo-fw-go/contexts/geography/domain"
	ginfra "github.com/jhermoso/karpo-fw-go/contexts/geography/infrastructure"
	"github.com/jhermoso/karpo-fw-go/pkg/application"
	"github.com/jhermoso/karpo-fw-go/pkg/application/authz"
	fw "github.com/jhermoso/karpo-fw-go/pkg/domain"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/hotswap"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo"
	"github.com/jhermoso/karpo-fw-go/pkg/testing/enginetest"
)

// TestGeographyContext carga la semilla de 32.500 filas en cada motor (inserciones por lotes,
// INSERT ALL en Oracle) y la recorre: búsqueda, ascendientes, toda España (listas IN dentro del
// límite de parámetros de SQL Server), códigos postales, países e IBAN.
func TestGeographyContext(t *testing.T) {
	for _, e := range enginetest.Engines() {
		t.Run(e.Name, func(t *testing.T) {
			db := enginetest.Open(t, e)
			ctx := context.Background()
			ginfra.DropAll(ctx, db)
			_, _ = db.ExecContext(ctx, "DELETE FROM "+sqlrepo.DefaultMigrationsTable+" WHERE context = '"+ginfra.Context+"'")
			m, err := ginfra.Migrator(db)
			if err != nil {
				t.Fatal(err)
			}
			if err := m.Verify(ctx); !errors.Is(err, application.ErrSchemaOutdated) {
				t.Fatalf("empty database: %v", err)
			}
			start := time.Now()
			if _, err := m.Migrate(ctx); err != nil {
				t.Fatal(err)
			}
			t.Logf("%s: schema and seed in %v", e.Name, time.Since(start).Round(time.Millisecond))

			ac, _ := authz.NewContext(authz.Context{Subject: fw.NewUUID(), SubjectName: "reader", Kind: authz.Service,
				Permissions: []authz.Permission{gapp.PermBoundaryRead, gapp.PermReferenceRead}})
			ctx = authz.WithContext(ctx, ac)
			mod := geography.Compose(hotswap.New(db))
			svc, p := mod.Service, mod.Ports

			towns, err := svc.SearchBoundaries.Handle(ctx, gapp.SearchBoundaries{Text: "madrid", Type: gdomain.TypeMunicipality.String(), Size: 50})
			if err != nil {
				t.Fatal(err)
			}
			var madrid gapp.BoundaryDTO
			for _, b := range towns.Items {
				if b.Name == "Madrid" {
					madrid = b
				}
			}
			if madrid.INE != "28079" || madrid.Country != "ES" || madrid.Level != "local" {
				t.Fatalf("Madrid: %+v", towns.Items)
			}

			// Niveles (migraciones 5 y 6): las comunidades autónomas, una isla y su provincia.
			communities, err := svc.SearchBoundaries.Handle(ctx, gapp.SearchBoundaries{Country: "ES", Level: "2", Size: 50})
			if err != nil || communities.Total != 19 || communities.Items[0].TypeName != "Autonomous Community" {
				t.Fatalf("level 2 of Spain: %d %v", communities.Total, err)
			}
			islands, err := svc.SearchBoundaries.Handle(ctx, gapp.SearchBoundaries{Text: "mallorca", Level: "3"})
			if err != nil || islands.Total != 1 || islands.Items[0].NUTS != "ES532" {
				t.Fatalf("Mallorca: %+v %v", islands.Items, err)
			}
			balears, err := svc.GetBoundary.Handle(ctx, gapp.GetBoundary{ID: islands.Items[0].Parent})
			if err != nil || balears.INE != "07" || balears.NUTS != "" {
				t.Fatalf("the province of Mallorca: %+v %v", balears.BoundaryDTO, err)
			}
			levels, err := svc.ListCatalog.Handle(ctx, gapp.ListCatalog{Name: "boundary-levels", Country: "ES"})
			if ls, ok := levels.([]gapp.BoundaryLevelDTO); err != nil || !ok || len(ls) != 4 {
				t.Fatalf("levels of Spain: %+v %v", levels, err)
			}
			detail, err := svc.GetBoundary.Handle(ctx, gapp.GetBoundary{ID: madrid.ID})
			if err != nil || len(detail.Ancestors) < 3 || detail.Ancestors[0].Name != "Madrid" {
				t.Fatalf("ancestors: %+v %v", detail.Ancestors, err)
			}
			es, err := svc.GetCountry.Handle(ctx, gapp.GetCountry{Alpha2: "ES"})
			if err != nil || es.Name != "Spain" || es.Currencies[0] != "EUR" || es.TimeZones[0] != "Europe/Madrid" {
				t.Fatalf("Spain: %+v %v", es, err)
			}
			all, err := p.Descendants(ctx, []string{es.Boundary})
			if err != nil || len(all) < 8000 {
				t.Fatalf("all of Spain: %d %v", len(all), err)
			}
			of, err := p.CountryOf(ctx, []string{madrid.ID})
			if err != nil || of[madrid.ID] != "ES" {
				t.Fatalf("country of Madrid: %v %v", of, err)
			}
			res, err := p.CheckPostalAddress(ctx, contracts.PostalAddressQuery{Country: "ES", PostalCode: "28013", Boundary: madrid.ID})
			if err != nil || res.PostalCodeID == "" {
				t.Fatalf("28013 in Madrid: %+v %v", res, err)
			}
			if _, err := p.CheckPostalAddress(ctx, contracts.PostalAddressQuery{Country: "ES", PostalCode: "08001", Boundary: madrid.ID}); !errors.Is(err, fw.ErrValidation) {
				t.Fatalf("08001 is not in Madrid: %v", err)
			}
			if err := p.CheckIBAN(ctx, "ES9121000418450200051332"); err != nil {
				t.Fatal(err)
			}
			countries, err := svc.ListCountries.Handle(ctx, gapp.ListCountries{})
			if err != nil || len(countries) != 248 {
				t.Fatalf("countries: %d %v", len(countries), err)
			}

			// El contrato de mantenimiento de los festivos: la página con lugar, año y nombre, por
			// nombre descendente, y el cambio de nombre con versión.
			keeper, _ := authz.NewContext(authz.Context{Subject: fw.NewUUID(), SubjectName: "keeper", Kind: authz.Service,
				Permissions: []authz.Permission{gapp.PermBoundaryRead, gapp.PermHolidayRead, gapp.PermHolidayUpdate}})
			kctx := authz.WithContext(context.Background(), keeper)
			h := mod.Holidays
			var first gapp.HolidayDTO
			for _, d := range []struct{ date, name string }{{"2031-01-01", "Año Nuevo"}, {"2031-01-06", "Epifanía"}, {"2031-12-25", "Navidad"}, {"2030-12-25", "Navidad"}} {
				x, err := h.Register(kctx, gapp.RegisterHoliday{Boundary: es.Boundary, Date: d.date, Name: d.name})
				if err != nil {
					t.Fatal(err)
				}
				if first.ID == "" {
					first = x
				}
			}
			page, err := h.Page(kctx, gapp.PageHolidays{Boundary: es.Boundary, Year: 2031, Text: "a", ByName: true, Desc: true, Page: 1, Size: 2})
			if err != nil || page.Total != 3 || len(page.Items) != 2 || page.Items[0].Name != "Navidad" || page.Items[1].Name != "Epifanía" {
				t.Fatalf("holidays page: %+v %v", page, err)
			}
			id, _ := gdomain.ParseHolidayID(first.ID)
			renamed, err := h.Rename(kctx, gapp.RenameHoliday{ID: id, Name: " Año  Nuevo 2031 ", Version: first.Version})
			if err != nil || renamed.Name != "Año Nuevo 2031" || renamed.Version != first.Version+1 {
				t.Fatalf("rename: %+v %v", renamed, err)
			}
			if _, err := h.Rename(kctx, gapp.RenameHoliday{ID: id, Name: "Otro", Version: first.Version}); !errors.Is(err, fw.ErrConflict) {
				t.Fatalf("a stale version: %v", err)
			}
			if again, err := h.Get(kctx, id); err != nil || again.Name != "Año Nuevo 2031" || again.Version != renamed.Version {
				t.Fatalf("read back: %+v %v", again, err)
			}

			if err := m.Verify(ctx); err != nil {
				t.Fatal(err)
			}
		})
	}
}
