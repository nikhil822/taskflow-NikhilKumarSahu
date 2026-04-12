INSERT INTO "public"."users" ("id", "name", "email", "password")
VALUES (
    '11111111-1111-1111-1111-111111111111',
    'Test User',
    'test@example.com',
    '$2a$12$S25TPOIXQQr0CHb9b/brWuN.J9mPUS6UL3lLXebd860W1y08Czmqy'
)
ON CONFLICT ("email") DO UPDATE
SET
    "name" = EXCLUDED."name",
    "password" = EXCLUDED."password";

INSERT INTO "public"."projects" ("id", "name", "description", "owner_id")
VALUES (
    '22222222-2222-2222-2222-222222222222',
    'Demo Project',
    'Seeded project for local testing',
    '11111111-1111-1111-1111-111111111111'
)
ON CONFLICT ("id") DO UPDATE
SET
    "name" = EXCLUDED."name",
    "description" = EXCLUDED."description",
    "owner_id" = EXCLUDED."owner_id";

INSERT INTO "public"."tasks" ("id", "title", "description", "status", "priority", "project_id", "assignee_id")
VALUES
(
    '33333333-3333-3333-3333-333333333331',
    'Task 1',
    'Seed task in todo state',
    'todo',
    'low',
    '22222222-2222-2222-2222-222222222222',
    '11111111-1111-1111-1111-111111111111'
),
(
    '33333333-3333-3333-3333-333333333332',
    'Task 2',
    'Seed task in progress state',
    'in_progress',
    'medium',
    '22222222-2222-2222-2222-222222222222',
    '11111111-1111-1111-1111-111111111111'
),
(
    '33333333-3333-3333-3333-333333333333',
    'Task 3',
    'Seed task in done state',
    'done',
    'high',
    '22222222-2222-2222-2222-222222222222',
    '11111111-1111-1111-1111-111111111111'
)
ON CONFLICT ("id") DO UPDATE
SET
    "title" = EXCLUDED."title",
    "description" = EXCLUDED."description",
    "status" = EXCLUDED."status",
    "priority" = EXCLUDED."priority",
    "project_id" = EXCLUDED."project_id",
    "assignee_id" = EXCLUDED."assignee_id";
