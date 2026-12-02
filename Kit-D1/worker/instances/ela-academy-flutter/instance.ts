/**
 * Migraciones propias de esta instancia. Se ejecutan antes del bootstrap
 * genérico (`ensureSchema`) en el primer arranque en frío del Worker.
 *
 * Unificación «Personas»: `users` absorbe a `teacher`. La Fase 1 añadió los
 * campos del profesor a `users`; la Fase 2 reapunta los FK de `student`/`curso`
 * a `users.id` y archiva `teacher` como `teacher_legacy_merge_v1`.
 */

const FLAG_PEOPLE_COLUMNS = 'people_columns_v1';
const FLAG_PEOPLE_MERGE = 'people_merge_v1';
const FLAG_STUDENT_TEACHER_HISTORY = 'student_teacher_history_v1';
const FLAG_DROP_LEGACY_COLUMNS = 'drop_legacy_columns_v2';

const PEOPLE_COLUMNS = [
  'is_teacher INTEGER DEFAULT 0',
  'email TEXT',
  'phone TEXT',
  'address TEXT',
];

async function ensureMeta(env: any): Promise<void> {
  await env.DB.prepare(
    'CREATE TABLE IF NOT EXISTS sync_metadata (key TEXT PRIMARY KEY, value INTEGER NOT NULL DEFAULT 0)',
  ).run();
}

async function isDone(env: any, key: string): Promise<boolean> {
  await ensureMeta(env);
  const row = await env.DB.prepare('SELECT value FROM sync_metadata WHERE key = ?1')
    .bind(key)
    .first();
  return !!row && Number((row as any).value) === 1;
}

async function markDone(env: any, key: string): Promise<void> {
  await env.DB.prepare(
    'INSERT INTO sync_metadata (key, value) VALUES (?1, 1) '
      + 'ON CONFLICT(key) DO UPDATE SET value = 1',
  ).bind(key).run();
}

async function tableExists(env: any, name: string): Promise<boolean> {
  const row = await env.DB.prepare(
    "SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?1",
  ).bind(name).first();
  return !!row;
}

/** Fase 1: columnas del profesor en `users` + copia desde `teacher`. */
async function migratePeopleColumns(env: any): Promise<void> {
  if (await isDone(env, FLAG_PEOPLE_COLUMNS)) return;
  if (!(await tableExists(env, 'users'))) return;

  for (const column of PEOPLE_COLUMNS) {
    try {
      await env.DB.prepare(`ALTER TABLE users ADD COLUMN ${column}`).run();
    } catch {
      // Ya existe.
    }
  }

  if (!(await tableExists(env, 'teacher'))) {
    await markDone(env, FLAG_PEOPLE_COLUMNS);
    return;
  }

  // Profesores sin usuario: se crea la cuenta para no perder cursos/alumnos.
  // Sin contraseña: el administrador debe asignarla desde «Personas».
  const orphans = await env.DB.prepare(`
    SELECT t.id, t.name, t.email, t.phone, t.address, t.level, t.modality,
           t.created_at, t.updated_at, t.sk
    FROM teacher t
    WHERE t.deleted_at IS NULL
      AND NOT EXISTS (
        SELECT 1 FROM users u
        WHERE (u.teacher_id = t.id OR u.username = t.name)
          AND u.deleted_at IS NULL
      )
  `).all();

  for (const t of (orphans.results ?? []) as any[]) {
    const sid = crypto.randomUUID();
    const stamp = t.updated_at || t.created_at || new Date().toISOString();
    await env.DB.prepare(`
      INSERT INTO users (
        sync_id, name, username, role, password_hash, permissions,
        is_teacher, email, phone, address, level, modality,
        created_at, updated_at, sk
      ) VALUES (?, ?, ?, 'Staff', NULL, '["students"]', 1, ?, ?, ?, ?, ?, ?, ?, ?)
    `).bind(
      sid, t.name, t.name, t.email, t.phone, t.address, t.level, t.modality,
      t.created_at || stamp, stamp, t.sk || '',
    ).run();
    console.warn(`[people_columns_v1] cuenta creada para profesor huérfano: ${t.name}`);
  }

  await env.DB.prepare(`
    UPDATE users SET
      is_teacher = CASE WHEN is_teacher = 1 OR teacher_id IS NOT NULL
        OR EXISTS (SELECT 1 FROM teacher t
                   WHERE t.deleted_at IS NULL AND t.name = users.username)
        THEN 1 ELSE 0 END,
      email = COALESCE(NULLIF(email, ''),
        (SELECT t.email FROM teacher t WHERE t.id = users.teacher_id AND t.deleted_at IS NULL)),
      phone = COALESCE(NULLIF(phone, ''),
        (SELECT t.phone FROM teacher t WHERE t.id = users.teacher_id AND t.deleted_at IS NULL)),
      address = COALESCE(NULLIF(address, ''),
        (SELECT t.address FROM teacher t WHERE t.id = users.teacher_id AND t.deleted_at IS NULL))
    WHERE deleted_at IS NULL
  `).run();

  await markDone(env, FLAG_PEOPLE_COLUMNS);
}

/** Fase 2: una sola tabla. Reapunta los FK y archiva `teacher`. */
async function migratePeopleMerge(env: any): Promise<void> {
  if (await isDone(env, FLAG_PEOPLE_MERGE)) return;
  if (!(await tableExists(env, 'teacher'))) {
    await markDone(env, FLAG_PEOPLE_MERGE);
    return;
  }

  // Mapa profesor antiguo → usuario unificado.
  await env.DB.prepare('DROP TABLE IF EXISTS mig_teacher_map').run();
  await env.DB.prepare(
    'CREATE TABLE mig_teacher_map ('
      + 'old_teacher_id INTEGER PRIMARY KEY, new_user_id INTEGER, new_user_sync_id TEXT)',
  ).run();
  await env.DB.prepare(`
    INSERT OR IGNORE INTO mig_teacher_map (old_teacher_id, new_user_id, new_user_sync_id)
    SELECT t.id, u.id, u.sync_id
    FROM teacher t
    JOIN users u ON (u.teacher_id = t.id OR u.username = t.name)
      AND u.deleted_at IS NULL
    GROUP BY t.id
  `).run();

  await env.DB.prepare(
    'UPDATE users SET is_teacher = 1 WHERE id IN (SELECT new_user_id FROM mig_teacher_map)',
  ).run();

  await env.DB.prepare(`
    UPDATE student SET
      teacher_id = (SELECT m.new_user_id FROM mig_teacher_map m
                    WHERE m.old_teacher_id = student.teacher_id),
      teacher_sync_id = (SELECT m.new_user_sync_id FROM mig_teacher_map m
                         WHERE m.old_teacher_id = student.teacher_id)
    WHERE teacher_id IN (SELECT old_teacher_id FROM mig_teacher_map)
  `).run();
  await env.DB.prepare(`
    UPDATE curso SET
      teacher_id = (SELECT m.new_user_id FROM mig_teacher_map m
                    WHERE m.old_teacher_id = curso.teacher_id),
      teacher_sync_id = (SELECT m.new_user_sync_id FROM mig_teacher_map m
                         WHERE m.old_teacher_id = curso.teacher_id)
    WHERE teacher_id IN (SELECT old_teacher_id FROM mig_teacher_map)
  `).run();

  // Referencias que solo traían sync_id.
  await env.DB.prepare(`
    UPDATE student SET teacher_sync_id = (
      SELECT u.sync_id FROM teacher t
      JOIN users u ON (u.teacher_id = t.id OR u.username = t.name)
        AND u.deleted_at IS NULL
      WHERE t.sync_id = student.teacher_sync_id LIMIT 1)
    WHERE teacher_id IS NULL AND teacher_sync_id IS NOT NULL
  `).run();
  await env.DB.prepare(`
    UPDATE curso SET teacher_sync_id = (
      SELECT u.sync_id FROM teacher t
      JOIN users u ON (u.teacher_id = t.id OR u.username = t.name)
        AND u.deleted_at IS NULL
      WHERE t.sync_id = curso.teacher_sync_id LIMIT 1)
    WHERE teacher_id IS NULL AND teacher_sync_id IS NOT NULL
  `).run();

  // Referencias huérfanas que no correspondían a ningún profesor.
  await env.DB.prepare(
    'UPDATE curso SET teacher_id = NULL '
      + 'WHERE teacher_id IS NOT NULL AND teacher_id NOT IN (SELECT id FROM users)',
  ).run();
  await env.DB.prepare(
    'UPDATE student SET teacher_id = NULL '
      + 'WHERE teacher_id IS NOT NULL AND teacher_id NOT IN (SELECT id FROM users)',
  ).run();

  // La relación ya es implícita (users.is_teacher + student.teacher_id).
  try {
    await env.DB.prepare('UPDATE users SET teacher_id = NULL').run();
  } catch {
    // La columna pudo eliminarse en una base nueva.
  }

  await env.DB.prepare('ALTER TABLE teacher RENAME TO teacher_legacy_merge_v1').run();
  try {
    await env.DB.prepare("DELETE FROM sync_tombstone WHERE tabla = 'teacher'").run();
  } catch {
    // Sin tombstones todavía.
  }
  await env.DB.prepare('DROP TABLE IF EXISTS mig_teacher_map').run();

  await markDone(env, FLAG_PEOPLE_MERGE);
}

/** Historial de profesor: tabla nueva para auditar transferencias. */
async function migrateStudentTeacherHistory(env: any): Promise<void> {
  if (await isDone(env, FLAG_STUDENT_TEACHER_HISTORY)) return;

  await env.DB.prepare(`
    CREATE TABLE IF NOT EXISTS student_teacher_history (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      sync_id TEXT UNIQUE,
      student_id INTEGER NOT NULL,
      teacher_id INTEGER,
      teacher_name TEXT,
      started_at TEXT,
      ended_at TEXT,
      created_at TEXT,
      updated_at TEXT
    )
  `).run();

  await markDone(env, FLAG_STUDENT_TEACHER_HISTORY);
}

/** Nivel/modalidad ya no son del profesor ni del curso; se eliminan. */
async function migrateDropLegacyColumns(env: any): Promise<void> {
  if (await isDone(env, FLAG_DROP_LEGACY_COLUMNS)) return;

  for (const [table, column] of [
    ['users', 'level'],
    ['users', 'modality'],
    ['curso', 'level'],
    ['users', 'teacher_sync_id'],
    ['users', 'teacher_id'],
    ['curso', 'teacher_sync_id'],
    ['curso', 'teacher_id'],
  ] as const) {
    try {
      await env.DB.prepare(`ALTER TABLE ${table} DROP COLUMN ${column}`).run();
    } catch {
      // La columna ya no existe o el motor no soporta DROP COLUMN.
    }
  }

  await markDone(env, FLAG_DROP_LEGACY_COLUMNS);
}

export async function legacyMigrations(env: any): Promise<void> {
  await migratePeopleColumns(env);
  await migratePeopleMerge(env);
  await migrateStudentTeacherHistory(env);
  await migrateDropLegacyColumns(env);
}
