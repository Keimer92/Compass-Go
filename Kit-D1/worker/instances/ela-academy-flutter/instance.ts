/**
 * Migraciones propias de esta instancia. Se ejecutan antes del bootstrap
 * genérico (`ensureSchema`) en el primer arranque en frío del Worker.
 *
 * Fase 1 de la unificación Personas: `users` pasa a llevar los campos del
 * profesor. `teacher` sigue vivo y sincronizándose para no romper equipos
 * con la versión anterior de la app.
 */

const FLAG_PEOPLE_COLUMNS = 'people_columns_v1';

const PEOPLE_COLUMNS = [
  'is_teacher INTEGER DEFAULT 0',
  'email TEXT',
  'phone TEXT',
  'address TEXT',
  'level TEXT',
  'modality TEXT',
];

async function isDone(env: any, key: string): Promise<boolean> {
  await env.DB.prepare(
    'CREATE TABLE IF NOT EXISTS sync_metadata (key TEXT PRIMARY KEY, value INTEGER NOT NULL DEFAULT 0)',
  ).run();
  const row = await env.DB.prepare('SELECT value FROM sync_metadata WHERE key = ?1')
    .bind(key)
    .first();
  return !!row && Number((row as any).value) === 1;
}

/** ¿Existe ya la tabla de negocio? En una base recién provisionada todavía no. */
async function tableExists(env: any, name: string): Promise<boolean> {
  const row = await env.DB.prepare(
    "SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?1",
  ).bind(name).first();
  return !!row;
}

async function markDone(env: any, key: string): Promise<void> {
  await env.DB.prepare(
    'INSERT INTO sync_metadata (key, value) VALUES (?1, 1) '
      + 'ON CONFLICT(key) DO UPDATE SET value = 1',
  ).bind(key).run();
}

async function migratePeopleColumns(env: any): Promise<void> {
  if (await isDone(env, FLAG_PEOPLE_COLUMNS)) return;
  // Base recién provisionada: aún no hay tablas de negocio. Se reintentará en
  // el siguiente arranque en frío, cuando `schema.sql` ya se haya aplicado.
  if (!(await tableExists(env, 'users'))) return;

  // 1. Columnas nuevas (ALTER repetido es inofensivo: se ignoran errores).
  for (const column of PEOPLE_COLUMNS) {
    try {
      await env.DB.prepare(`ALTER TABLE users ADD COLUMN ${column}`).run();
    } catch {
      // Ya existe.
    }
  }

  // 2. Profesores sin usuario: se crea la cuenta para que no se pierda el
  //    profesor con cursos/alumnos asignados. Sin contraseña: el administrador
  //    debe asignarla desde la página «Personas» antes de que pueda entrar.
  const orphans = await env.DB.prepare(`
    SELECT t.id, t.sync_id AS teacher_sync_id, t.name, t.email, t.phone,
           t.address, t.level, t.modality, t.created_at, t.updated_at, t.sk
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

  // 3. Copia de los datos del profesor al usuario vinculado. No sobrescribe
  //    valores que el usuario ya tenga; el flag se deriva del vínculo real.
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
        (SELECT t.address FROM teacher t WHERE t.id = users.teacher_id AND t.deleted_at IS NULL)),
      level = COALESCE(NULLIF(level, ''),
        (SELECT t.level FROM teacher t WHERE t.id = users.teacher_id AND t.deleted_at IS NULL)),
      modality = COALESCE(NULLIF(modality, ''),
        (SELECT t.modality FROM teacher t WHERE t.id = users.teacher_id AND t.deleted_at IS NULL))
    WHERE deleted_at IS NULL
  `).run();

  await markDone(env, FLAG_PEOPLE_COLUMNS);
}

export async function legacyMigrations(env: any): Promise<void> {
  await migratePeopleColumns(env);
}
