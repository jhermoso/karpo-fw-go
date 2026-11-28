package integration

import (
	"context"

	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo"
)

// dropPartiesTables borra las tablas del contexto Parties y las del ejemplo del framework, que
// comparten nombres en las bases de datos de integración, primero las hijas. Es la lista del ERP;
// el framework tiene la suya (dropExampleTables), para que cada uno pase sus pruebas solo. Mientras
// compartan repositorio, una tabla nueva de Parties se añade en las dos listas.
func dropPartiesTables(ctx context.Context, db *sqlrepo.DB) {
	for _, t := range []string{"internal_org_approval_action", "internal_organization_code_pattern", "internal_organization_profile", "party_idempotency_keys", "party_data_protection_consents", "party_relationships", "party_roles", "party_contacts", "party_identifications", "party_affiliations", "party_facility_roles", "facility_role_types", "parties_inbox",
		"party_data_quality_issues",
		"party_classifications", "parties", "relationship_types", "role_types", "country_document_rules", "document_types",
		"classification_types", "outbox_messages", "parties_integration_outbox", "parties_outbox", "audit_log", "parties_audit_log",
		"schema_migrations", "schema_migrations_lock"} {
		_, _ = db.ExecContext(ctx, "DROP TABLE "+t)
	}
}
