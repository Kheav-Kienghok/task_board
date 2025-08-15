# Task Board Backend

A simple backend to manage tasks with **Go**, **Gin**, and **PostgreSQL**, with automatic overdue updates using **pg_cron**.

---

## Features

- Create, read, update, delete tasks (CRUD)
- Track task status: `in_progress`, `done`, `overdue`
- Automatically mark overdue tasks
- User-specific tasks

---

## Tech Stack

- Go + Gin
- GORM
- PostgreSQL
- pg_cron
- Docker & Docker Compose

---

## Setup

### 1. Clone the project

```bash
git clone https://github.com/Kheav-Kienghok/task_board
cd task_board
```

### 2. Start PostgreSQL

```bash
docker-compose up -d
```

### 3. Connect and enable pg_cron

```bash
docker-compose exec postgres psql -U postgres
```

Then run:

```sql
CREATE EXTENSION IF NOT EXISTS pg_cron;
```

---

## Schedule Example

**Update overdue tasks every minute**

```sql
CREATE OR REPLACE FUNCTION public.update_overdue_tasks()
RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    UPDATE tasks
    SET status = 'overdue', updated_at = now()
    WHERE status = 'in_progress' AND due_date < current_date;
END;
$$;

SELECT cron.schedule(
    'update_overdue_tasks_every_min',
    '* * * * *',
    'SELECT public.update_overdue_tasks();'
);
```