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
VALUES
(
    '22222222-2222-2222-2222-222222222221',
    'Demo Project 1',
    'Seeded project 1 for local testing',
    '11111111-1111-1111-1111-111111111111'
),
(
    '22222222-2222-2222-2222-222222222222',
    'Demo Project 2',
    'Seeded project 2 for local testing',
    '11111111-1111-1111-1111-111111111111'
),
(
    '22222222-2222-2222-2222-222222222223',
    'Demo Project 3',
    'Seeded project 3 for local testing',
    '11111111-1111-1111-1111-111111111111'
),
(
    '22222222-2222-2222-2222-222222222224',
    'Demo Project 4',
    'Seeded project 4 for local testing',
    '11111111-1111-1111-1111-111111111111'
),
(
    '22222222-2222-2222-2222-222222222225',
    'Demo Project 5',
    'Seeded project 5 for local testing',
    '11111111-1111-1111-1111-111111111111'
),
(
    '22222222-2222-2222-2222-222222222226',
    'Demo Project 6',
    'Seeded project 6 for local testing',
    '11111111-1111-1111-1111-111111111111'
),
(
    '22222222-2222-2222-2222-222222222227',
    'Demo Project 7',
    'Seeded project 7 for local testing',
    '11111111-1111-1111-1111-111111111111'
),
(
    '22222222-2222-2222-2222-222222222228',
    'Demo Project 8',
    'Seeded project 8 for local testing',
    '11111111-1111-1111-1111-111111111111'
),
(
    '22222222-2222-2222-2222-222222222229',
    'Demo Project 9',
    'Seeded project 9 for local testing',
    '11111111-1111-1111-1111-111111111111'
),
(
    '22222222-2222-2222-2222-222222222230',
    'Demo Project 10',
    'Seeded project 10 for local testing',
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
    '22222222-2222-2222-2222-222222222221',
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
    '22222222-2222-2222-2222-222222222223',
    '11111111-1111-1111-1111-111111111111'
),
(
    '33333333-3333-3333-3333-333333333334',
    'Task 4',
    'Seed task in todo state',
    'todo',
    'medium',
    '22222222-2222-2222-2222-222222222224',
    '11111111-1111-1111-1111-111111111111'
),
(
    '33333333-3333-3333-3333-333333333335',
    'Task 5',
    'Seed task in progress state',
    'in_progress',
    'high',
    '22222222-2222-2222-2222-222222222225',
    '11111111-1111-1111-1111-111111111111'
),
(
    '33333333-3333-3333-3333-333333333336',
    'Task 6',
    'Seed task in done state',
    'done',
    'low',
    '22222222-2222-2222-2222-222222222226',
    '11111111-1111-1111-1111-111111111111'
),
(
    '33333333-3333-3333-3333-333333333337',
    'Task 7',
    'Seed task in todo state',
    'todo',
    'high',
    '22222222-2222-2222-2222-222222222227',
    '11111111-1111-1111-1111-111111111111'
),
(
    '33333333-3333-3333-3333-333333333338',
    'Task 8',
    'Seed task in progress state',
    'in_progress',
    'low',
    '22222222-2222-2222-2222-222222222228',
    '11111111-1111-1111-1111-111111111111'
),
(
    '33333333-3333-3333-3333-333333333339',
    'Task 9',
    'Seed task in done state',
    'done',
    'medium',
    '22222222-2222-2222-2222-222222222229',
    '11111111-1111-1111-1111-111111111111'
),
(
    '33333333-3333-3333-3333-333333333340',
    'Task 10',
    'Seed task in todo state',
    'todo',
    'high',
    '22222222-2222-2222-2222-222222222230',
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
