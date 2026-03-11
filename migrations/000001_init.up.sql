-- 000001_init.up.sql
-- Initial schema for Kontrol

-- ============================================================
-- Environments
-- ============================================================
CREATE TABLE environments (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name          TEXT        NOT NULL UNIQUE,
    description   TEXT,
    state         TEXT        NOT NULL DEFAULT 'active',
    orchestration TEXT        NOT NULL DEFAULT 'kontrol',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- Hosts
-- ============================================================
CREATE TABLE hosts (
    id                 UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    environment_id     UUID        NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    name               TEXT        NOT NULL,
    ip                 TEXT        NOT NULL,
    agent_state        TEXT        NOT NULL DEFAULT 'disconnected',
    cpu_total          INT,
    mem_total_mb       INT,
    disk_total_gb      INT,
    cpu_used           FLOAT,
    mem_used_mb        INT,
    disk_used_gb       INT,
    labels             JSONB       NOT NULL DEFAULT '{}',
    docker_version     TEXT,
    os                 TEXT,
    kernel             TEXT,
    registration_token TEXT        UNIQUE,
    last_seen_at       TIMESTAMPTZ,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_hosts_environment_id ON hosts(environment_id);
CREATE INDEX idx_hosts_agent_state    ON hosts(agent_state);

-- ============================================================
-- Stacks
-- ============================================================
CREATE TABLE stacks (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    environment_id  UUID        NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    name            TEXT        NOT NULL,
    state           TEXT        NOT NULL DEFAULT 'active',
    description     TEXT,
    docker_compose  TEXT,
    kontrol_compose TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (environment_id, name)
);

CREATE INDEX idx_stacks_environment_id ON stacks(environment_id);

-- ============================================================
-- Services
-- ============================================================
CREATE TABLE services (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    stack_id         UUID        NOT NULL REFERENCES stacks(id) ON DELETE CASCADE,
    name             TEXT        NOT NULL,
    state            TEXT        NOT NULL DEFAULT 'active',
    image            TEXT,
    desired_scale    INT         NOT NULL DEFAULT 1,
    current_scale    INT         NOT NULL DEFAULT 0,
    ports            JSONB       NOT NULL DEFAULT '[]',
    expose           JSONB       NOT NULL DEFAULT '[]',
    network_mode     TEXT        NOT NULL DEFAULT 'managed',
    volumes          JSONB       NOT NULL DEFAULT '[]',
    environment      JSONB       NOT NULL DEFAULT '{}',
    labels           JSONB       NOT NULL DEFAULT '{}',
    links            JSONB       NOT NULL DEFAULT '[]',
    health_check     JSONB,
    upgrade_strategy JSONB       NOT NULL DEFAULT '{"batch_size":1,"interval_ms":2000,"start_first":false}',
    scheduling_rules JSONB       NOT NULL DEFAULT '[]',
    sidekick_of      UUID        REFERENCES services(id) ON DELETE SET NULL,
    is_sidekick      BOOLEAN     NOT NULL DEFAULT FALSE,
    is_lb            BOOLEAN     NOT NULL DEFAULT FALSE,
    lb_config        JSONB,
    is_external      BOOLEAN     NOT NULL DEFAULT FALSE,
    external_ips     JSONB       NOT NULL DEFAULT '[]',
    is_alias         BOOLEAN     NOT NULL DEFAULT FALSE,
    previous_image   TEXT,
    upgrade_state    TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (stack_id, name)
);

CREATE INDEX idx_services_stack_id ON services(stack_id);
CREATE INDEX idx_services_state    ON services(state);

-- ============================================================
-- Containers
-- ============================================================
CREATE TABLE containers (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    service_id    UUID        NOT NULL REFERENCES services(id) ON DELETE CASCADE,
    host_id       UUID        NOT NULL REFERENCES hosts(id) ON DELETE CASCADE,
    docker_id     TEXT,
    name          TEXT        NOT NULL,
    state         TEXT        NOT NULL DEFAULT 'running',
    health_state  TEXT        NOT NULL DEFAULT 'unknown',
    image         TEXT,
    overlay_ip    TEXT,
    ports         JSONB       NOT NULL DEFAULT '[]',
    env           JSONB       NOT NULL DEFAULT '{}',
    labels        JSONB       NOT NULL DEFAULT '{}',
    restart_count INT         NOT NULL DEFAULT 0,
    exit_code     INT,
    started_at    TIMESTAMPTZ,
    finished_at   TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_containers_service_id ON containers(service_id);
CREATE INDEX idx_containers_host_id    ON containers(host_id);
CREATE INDEX idx_containers_state      ON containers(state);

-- ============================================================
-- Volumes
-- ============================================================
CREATE TABLE volumes (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    environment_id UUID        NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    name           TEXT        NOT NULL,
    driver         TEXT        NOT NULL DEFAULT 'local',
    driver_opts    JSONB       NOT NULL DEFAULT '{}',
    labels         JSONB       NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (environment_id, name)
);

-- ============================================================
-- Networks
-- ============================================================
CREATE TABLE networks (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    environment_id UUID        NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    name           TEXT        NOT NULL,
    driver         TEXT        NOT NULL DEFAULT 'bridge',
    subnet         TEXT,
    gateway        TEXT,
    internal       BOOLEAN     NOT NULL DEFAULT FALSE,
    labels         JSONB       NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (environment_id, name)
);

-- ============================================================
-- Secrets
-- ============================================================
CREATE TABLE secrets (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    environment_id  UUID        NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    name            TEXT        NOT NULL,
    value_encrypted TEXT        NOT NULL,
    type            TEXT        NOT NULL DEFAULT 'env',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    rotated_at      TIMESTAMPTZ,

    UNIQUE (environment_id, name)
);

-- ============================================================
-- Registries
-- ============================================================
CREATE TABLE registries (
    id                 UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    environment_id     UUID        NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    name               TEXT        NOT NULL,
    server_address     TEXT        NOT NULL,
    username           TEXT,
    password_encrypted TEXT,
    is_default         BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- Events
-- ============================================================
CREATE TABLE events (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    environment_id  UUID        NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    resource_type   TEXT        NOT NULL,
    resource_id     UUID,
    action          TEXT        NOT NULL,
    state           TEXT,
    message         TEXT,
    actor           TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_events_environment_created ON events(environment_id, created_at DESC);

-- ============================================================
-- Users
-- ============================================================
CREATE TABLE users (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    login         TEXT        NOT NULL UNIQUE,
    password_hash TEXT,
    display_name  TEXT,
    email         TEXT,
    is_admin      BOOLEAN     NOT NULL DEFAULT FALSE,
    auth_provider TEXT        NOT NULL DEFAULT 'local',
    external_id   TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- Environment Members (join table)
-- ============================================================
CREATE TABLE environment_members (
    environment_id UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role           TEXT NOT NULL DEFAULT 'member',

    PRIMARY KEY (environment_id, user_id)
);

-- ============================================================
-- API Keys
-- ============================================================
CREATE TABLE api_keys (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    environment_id  UUID        NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    name            TEXT        NOT NULL,
    access_key      TEXT        NOT NULL UNIQUE,
    secret_key_hash TEXT        NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_used_at    TIMESTAMPTZ
);
