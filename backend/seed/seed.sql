INSERT INTO "public"."users" (name, email, password)
VALUES ('Test User', 'test@example.com', '$2a$12$dummyhashedpassword');

INSERT INTO "public"."projects" (name, description, owner_id)
SELECT 'Demo Project', 'Sample project', id FROM "public"."users" LIMIT 1;

INSERT INTO "public"."tasks" (title, status, priority, project_id)
SELECT 'Task 1', 'todo', 'low', id FROM "public"."projects" LIMIT 1;

INSERT INTO "public"."tasks" (title, status, priority, project_id)
SELECT 'Task 2', 'in_progress', 'medium', id FROM "public"."projects" LIMIT 1;

INSERT INTO "public"."tasks" (title, status, priority, project_id)
SELECT 'Task 3', 'done', 'high', id FROM "public"."projects" LIMIT 1;