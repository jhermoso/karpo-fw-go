package application

import (
	"context"

	"github.com/jhermoso/karpo-fw-go/contexts/geography/domain"
)

// mapParents devuelve, para cada límite, el code de su primer antecesor en la escalera del mapa.
// Sube por rondas, una consulta (por tramos de 500) por ronda, como CountryOf: nunca una por
// límite.
func mapParents(ctx context.Context, p Ports, bs []*domain.Boundary) (map[domain.BoundaryID]string, error) {
	return domain.MapParents(bs, MaxDepth, func(ids []domain.BoundaryID) ([]*domain.Boundary, error) {
		return p.boundaries(ctx, ids)
	})
}

// chainParents calcula los parentCode de b y de sus antecesores ya cargados, sin consultas:
// todo antecesor que haga falta está en la cadena.
func chainParents(b *domain.Boundary, chain []*domain.Boundary) map[domain.BoundaryID]string {
	all := append([]*domain.Boundary{b}, chain...)
	byID := make(map[domain.BoundaryID]*domain.Boundary, len(all))
	for _, x := range all {
		byID[x.ID()] = x
	}
	// El error se descarta a sabiendas: la carga es en memoria, sobre la cadena ya leída, y nunca
	// devuelve error; un antecesor que falte sólo deja su parentCode vacío.
	parents, _ := domain.MapParents(all, MaxDepth, func(ids []domain.BoundaryID) ([]*domain.Boundary, error) {
		out := make([]*domain.Boundary, 0, len(ids))
		for _, id := range ids {
			if x, ok := byID[id]; ok {
				out = append(out, x)
			}
		}
		return out, nil
	})
	return parents
}
