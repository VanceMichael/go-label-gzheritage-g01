CREATE INDEX IF NOT EXISTS idx_exhibitions_tenant_state ON exhibitions(tenant_id,state,opens_at);
CREATE INDEX IF NOT EXISTS idx_assignments_exhibition_state ON display_assignments(exhibition_id,state);
CREATE INDEX IF NOT EXISTS idx_cases_lease ON conservation_cases(state,lease_until);
CREATE INDEX IF NOT EXISTS idx_audit_object ON audit_events(tenant_id,object_type,object_id,created_at);
