CREATE SCHEMA IF NOT EXISTS "public";
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ENUMS
CREATE TYPE "public"."task_status" AS ENUM ('todo', 'in_progress', 'done');
CREATE TYPE "public"."task_priority" AS ENUM ('low', 'medium', 'high');

CREATE TABLE "public"."projects" (
    "id" uuid NOT NULL DEFAULT uuid_generate_v4(),
    "name" text NOT NULL,
    "description" text,
    "owner_id" uuid,
    "created_at" timestamp DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."tasks" (
    "id" uuid NOT NULL DEFAULT uuid_generate_v4(),
    "title" text NOT NULL,
    "description" text,
    "status" "public"."task_status" DEFAULT 'todo',
    "priority" "public"."task_priority" DEFAULT 'medium',
    "project_id" uuid,
    "assignee_id" uuid,
    "due_date" date,
    "created_at" timestamp DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

CREATE TABLE "public"."users" (
    "id" uuid NOT NULL DEFAULT uuid_generate_v4(),
    "name" text NOT NULL,
    "email" text NOT NULL UNIQUE,
    "password" text NOT NULL,
    "created_at" timestamp DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);
-- Indexes
CREATE INDEX "users_idx_users_email" ON "public"."users" ("email");

-- Foreign key constraints
-- Schema: public
ALTER TABLE "public"."projects" ADD CONSTRAINT "fk_projects_owner_id_users_id" FOREIGN KEY("owner_id") REFERENCES "public"."users"("id");
ALTER TABLE "public"."tasks" ADD CONSTRAINT "fk_tasks_project_id_projects_id" FOREIGN KEY("project_id") REFERENCES "public"."projects"("id");
ALTER TABLE "public"."tasks" ADD CONSTRAINT "fk_tasks_assignee_id_users_id" FOREIGN KEY("assignee_id") REFERENCES "public"."users"("id");
