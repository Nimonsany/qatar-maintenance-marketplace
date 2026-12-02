-- DEV-025 PLANNING CANDIDATE ONLY. DO NOT EXECUTE OR MOVE TO A MIGRATION RUNNER.
-- Reviewed against DEV-022 contract; this is not a production-approved schema.
-- No CREATE DATABASE / CREATE ROLE / GRANT / ALTER SYSTEM / extension statements.
-- Migration ordering, RLS/tenant boundaries, admin MFA, worker legal eligibility,
-- real session revocation and backup/restore are NOT implemented.
-- Keep all data changes disabled until an owner-approved DB build.
CREATE TABLE service_requests (
    id TEXT PRIMARY KEY CHECK (length(id) BETWEEN 1 AND 256 AND btrim(id) = id),
    customer_id TEXT NOT NULL CHECK (length(customer_id) BETWEEN 1 AND 256 AND btrim(customer_id) = customer_id),
    category TEXT NOT NULL CHECK (category IN ('plumbing','electrical','painting','mechanical','civil','welding')),
    description TEXT NOT NULL CHECK (char_length(description) BETWEEN 10 AND 2000),
    location_ref TEXT NOT NULL CHECK (char_length(location_ref) BETWEEN 1 AND 128),
    scheduled_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'requested' CHECK (status IN ('requested','quoted','accepted','assigned','in_progress','completed','cancelled')),
    version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0),
    provider_id TEXT,
    assigned_provider_id TEXT,
    quote_amount_minor BIGINT NOT NULL DEFAULT 0 CHECK (quote_amount_minor BETWEEN 0 AND 10000000000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (status <> 'requested' OR (provider_id IS NULL AND assigned_provider_id IS NULL AND quote_amount_minor = 0)),
    CHECK (status NOT IN ('quoted','accepted','assigned','in_progress','completed') OR (provider_id IS NOT NULL AND quote_amount_minor > 0)),
    CHECK (status NOT IN ('assigned','in_progress','completed') OR (assigned_provider_id IS NOT NULL AND assigned_provider_id = provider_id))
);
CREATE TABLE request_photos (
    request_id TEXT NOT NULL REFERENCES service_requests(id) ON DELETE RESTRICT,
    position SMALLINT NOT NULL CHECK (position BETWEEN 1 AND 5),
    photo_ref TEXT NOT NULL CHECK (char_length(photo_ref) BETWEEN 1 AND 128),
    PRIMARY KEY (request_id, position),
    UNIQUE (request_id, photo_ref)
);
CREATE TABLE booking_events (
    event_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    request_id TEXT NOT NULL REFERENCES service_requests(id) ON DELETE RESTRICT,
    actor_id TEXT NOT NULL CHECK (char_length(actor_id) BETWEEN 1 AND 256),
    action TEXT NOT NULL CHECK (action IN ('create','quote','accept','assign','start','complete','cancel')),
    before_status TEXT,
    after_status TEXT NOT NULL,
    booking_version BIGINT NOT NULL CHECK (booking_version > 0),
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (request_id, booking_version)
);
CREATE TABLE idempotency_records (
    actor_id TEXT NOT NULL,
    operation TEXT NOT NULL,
    idempotency_key TEXT NOT NULL,
    payload_hash BYTEA NOT NULL CHECK (octet_length(payload_hash) = 32),
    request_id TEXT NOT NULL REFERENCES service_requests(id) ON DELETE RESTRICT,
    result_version BIGINT NOT NULL CHECK (result_version > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (actor_id, operation, idempotency_key)
);
CREATE INDEX service_requests_customer_created_idx ON service_requests(customer_id, created_at DESC);
CREATE INDEX booking_events_request_event_idx ON booking_events(request_id, event_id);
-- This is intentionally incomplete: no database privileges, immutable audit
-- enforcement, idempotency retention, or concurrency/authorization coordinator.
