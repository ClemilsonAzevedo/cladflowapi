-- =============================================================
-- SEED DEMO COMPLETO
-- Ambiente: desenvolvimento/local
-- Senha de todos os utilizadores ativos: Cladflow123!
-- =============================================================

BEGIN;

INSERT INTO academies (
    id, name, legal_name, slug, description, email, phone, timezone, status,
    address, city, province, country, latitude, longitude, address_details, opening_hours
) VALUES (
    '01KSEED000ACADEMY000000001', 'GFTeam Luanda', 'GFTeam Luanda - Academia de Jiu-Jitsu Lda',
    'gfteam-luanda', 'Academia demo completa para validar web e app com dados reais.',
    'luanda@gfteam.ao', '+244923100100', 'Africa/Luanda', 'active',
    'Rua Rei Katyavala, Maianga', 'Luanda', 'Luanda', 'AO', -8.8275100, 13.2343200,
    '{"reference":"Próximo ao Largo das Escolas","floor":"Rés-do-chão"}'::jsonb,
    '[{"weekday":1,"opensAt":"06:00","closesAt":"21:30","closed":false},{"weekday":2,"opensAt":"06:00","closesAt":"21:30","closed":false},{"weekday":3,"opensAt":"06:00","closesAt":"21:30","closed":false},{"weekday":4,"opensAt":"06:00","closesAt":"21:30","closed":false},{"weekday":5,"opensAt":"06:00","closesAt":"20:30","closed":false},{"weekday":6,"opensAt":"08:00","closesAt":"13:00","closed":false},{"weekday":0,"opensAt":"","closesAt":"","closed":true}]'::jsonb
) ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    legal_name = EXCLUDED.legal_name,
    description = EXCLUDED.description,
    email = EXCLUDED.email,
    phone = EXCLUDED.phone,
    address = EXCLUDED.address,
    city = EXCLUDED.city,
    province = EXCLUDED.province,
    latitude = EXCLUDED.latitude,
    longitude = EXCLUDED.longitude,
    address_details = EXCLUDED.address_details,
    opening_hours = EXCLUDED.opening_hours,
    updated_at = NOW();

-- Unidades
INSERT INTO locations (
    id, academy_id, name, type, address, city, province, country,
    latitude, longitude, attendance_radius_meters, description, is_active, address_details
) VALUES ('01KSEED000LOCATION000000001', '01KSEED000ACADEMY000000001', 'Sede Maianga', 'academy', 'Rua Rei Katyavala, Maianga', 'Luanda', 'Luanda', 'AO', -8.8275100, 13.2343200, 120, 'Unidade principal com tatame oficial e recepção.', true, '{"seed":true}'::jsonb)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    type = EXCLUDED.type,
    address = EXCLUDED.address,
    city = EXCLUDED.city,
    province = EXCLUDED.province,
    latitude = EXCLUDED.latitude,
    longitude = EXCLUDED.longitude,
    attendance_radius_meters = EXCLUDED.attendance_radius_meters,
    description = EXCLUDED.description,
    is_active = EXCLUDED.is_active,
    updated_at = NOW();

INSERT INTO locations (
    id, academy_id, name, type, address, city, province, country,
    latitude, longitude, attendance_radius_meters, description, is_active, address_details
) VALUES ('01KSEED000LOCATION000000002', '01KSEED000ACADEMY000000001', 'Unidade Talatona', 'academy', 'Avenida Samora Machel, Talatona', 'Luanda', 'Luanda', 'AO', -8.9188200, 13.1835400, 150, 'Unidade de apoio para turmas noturnas.', true, '{"seed":true}'::jsonb)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    type = EXCLUDED.type,
    address = EXCLUDED.address,
    city = EXCLUDED.city,
    province = EXCLUDED.province,
    latitude = EXCLUDED.latitude,
    longitude = EXCLUDED.longitude,
    attendance_radius_meters = EXCLUDED.attendance_radius_meters,
    description = EXCLUDED.description,
    is_active = EXCLUDED.is_active,
    updated_at = NOW();

INSERT INTO locations (
    id, academy_id, name, type, address, city, province, country,
    latitude, longitude, attendance_radius_meters, description, is_active, address_details
) VALUES ('01KSEED000LOCATION000000003', '01KSEED000ACADEMY000000001', 'Treino Praia do Bispo', 'external', 'Praia do Bispo', 'Luanda', 'Luanda', 'AO', -8.8172000, 13.2269000, 250, 'Ponto externo usado para treinos funcionais e eventos.', true, '{"seed":true}'::jsonb)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    type = EXCLUDED.type,
    address = EXCLUDED.address,
    city = EXCLUDED.city,
    province = EXCLUDED.province,
    latitude = EXCLUDED.latitude,
    longitude = EXCLUDED.longitude,
    attendance_radius_meters = EXCLUDED.attendance_radius_meters,
    description = EXCLUDED.description,
    is_active = EXCLUDED.is_active,
    updated_at = NOW();

-- Utilizadores
INSERT INTO users (id, name, email, password_hash, status, platform_role, email_verified_at)
VALUES ('01KSEED000USER000000000000', 'Super Administrador', 'superadmin@cladflow.ao', '$argon2id$v=19$m=65536,t=3,p=4$jsJyrxQkhJh/jYUHmg+ItQ$TGfnU+rKRnE4Dr0s0NTdZ5fFhpAAzc8D0iAp1NPNRXY', 'active', 'superadmin', NOW())
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    status = EXCLUDED.status,
    platform_role = EXCLUDED.platform_role,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

INSERT INTO users (id, name, email, password_hash, status, platform_role, email_verified_at)
VALUES ('01KSEED000USER000000000001', 'Mestre Administrador', 'master@gfteam.ao', '$argon2id$v=19$m=65536,t=3,p=4$jsJyrxQkhJh/jYUHmg+ItQ$TGfnU+rKRnE4Dr0s0NTdZ5fFhpAAzc8D0iAp1NPNRXY', 'active', 'user', NOW())
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    status = EXCLUDED.status,
    platform_role = EXCLUDED.platform_role,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

INSERT INTO users (id, name, email, password_hash, status, platform_role, email_verified_at)
VALUES ('01KSEED000USER000000000002', 'Gerente Operacional', 'staff@gfteam.ao', '$argon2id$v=19$m=65536,t=3,p=4$jsJyrxQkhJh/jYUHmg+ItQ$TGfnU+rKRnE4Dr0s0NTdZ5fFhpAAzc8D0iAp1NPNRXY', 'active', 'user', NOW())
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    status = EXCLUDED.status,
    platform_role = EXCLUDED.platform_role,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

INSERT INTO users (id, name, email, password_hash, status, platform_role, email_verified_at)
VALUES ('01KSEED000USER000000000003', 'Professor Carlos Mendes', 'carlos.mendes@gfteam.ao', '$argon2id$v=19$m=65536,t=3,p=4$jsJyrxQkhJh/jYUHmg+ItQ$TGfnU+rKRnE4Dr0s0NTdZ5fFhpAAzc8D0iAp1NPNRXY', 'active', 'user', NOW())
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    status = EXCLUDED.status,
    platform_role = EXCLUDED.platform_role,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

INSERT INTO users (id, name, email, password_hash, status, platform_role, email_verified_at)
VALUES ('01KSEED000USER000000000004', 'Professora Ana Costa', 'ana.costa@gfteam.ao', '$argon2id$v=19$m=65536,t=3,p=4$jsJyrxQkhJh/jYUHmg+ItQ$TGfnU+rKRnE4Dr0s0NTdZ5fFhpAAzc8D0iAp1NPNRXY', 'active', 'user', NOW())
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    status = EXCLUDED.status,
    platform_role = EXCLUDED.platform_role,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

INSERT INTO users (id, name, email, password_hash, status, platform_role, email_verified_at)
VALUES ('01KSEED000USER000000000005', 'Professor Bruno Matias', 'bruno.matias@gfteam.ao', '$argon2id$v=19$m=65536,t=3,p=4$jsJyrxQkhJh/jYUHmg+ItQ$TGfnU+rKRnE4Dr0s0NTdZ5fFhpAAzc8D0iAp1NPNRXY', 'active', 'user', NOW())
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    status = EXCLUDED.status,
    platform_role = EXCLUDED.platform_role,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

INSERT INTO users (id, name, email, password_hash, status, platform_role, email_verified_at)
VALUES ('01KSEED000USER000000000006', 'João Pedro', 'joao.pedro@example.ao', '$argon2id$v=19$m=65536,t=3,p=4$jsJyrxQkhJh/jYUHmg+ItQ$TGfnU+rKRnE4Dr0s0NTdZ5fFhpAAzc8D0iAp1NPNRXY', 'active', 'user', NOW())
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    status = EXCLUDED.status,
    platform_role = EXCLUDED.platform_role,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

INSERT INTO users (id, name, email, password_hash, status, platform_role, email_verified_at)
VALUES ('01KSEED000USER000000000007', 'Marta Silva', 'marta.silva@example.ao', '$argon2id$v=19$m=65536,t=3,p=4$jsJyrxQkhJh/jYUHmg+ItQ$TGfnU+rKRnE4Dr0s0NTdZ5fFhpAAzc8D0iAp1NPNRXY', 'active', 'user', NOW())
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    status = EXCLUDED.status,
    platform_role = EXCLUDED.platform_role,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

INSERT INTO users (id, name, email, password_hash, status, platform_role, email_verified_at)
VALUES ('01KSEED000USER000000000008', 'Edson Lopes', 'edson.lopes@example.ao', '$argon2id$v=19$m=65536,t=3,p=4$jsJyrxQkhJh/jYUHmg+ItQ$TGfnU+rKRnE4Dr0s0NTdZ5fFhpAAzc8D0iAp1NPNRXY', 'active', 'user', NOW())
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    status = EXCLUDED.status,
    platform_role = EXCLUDED.platform_role,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

INSERT INTO users (id, name, email, password_hash, status, platform_role, email_verified_at)
VALUES ('01KSEED000USER000000000009', 'Beatriz Manuel', 'beatriz.manuel@example.ao', '$argon2id$v=19$m=65536,t=3,p=4$jsJyrxQkhJh/jYUHmg+ItQ$TGfnU+rKRnE4Dr0s0NTdZ5fFhpAAzc8D0iAp1NPNRXY', 'active', 'user', NOW())
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    status = EXCLUDED.status,
    platform_role = EXCLUDED.platform_role,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

INSERT INTO users (id, name, email, password_hash, status, platform_role, email_verified_at)
VALUES ('01KSEED000USER000000000010', 'Nuno Ferreira', 'nuno.ferreira@example.ao', '$argon2id$v=19$m=65536,t=3,p=4$jsJyrxQkhJh/jYUHmg+ItQ$TGfnU+rKRnE4Dr0s0NTdZ5fFhpAAzc8D0iAp1NPNRXY', 'active', 'user', NOW())
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    status = EXCLUDED.status,
    platform_role = EXCLUDED.platform_role,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

INSERT INTO users (id, name, email, password_hash, status, platform_role, email_verified_at)
VALUES ('01KSEED000USER000000000011', 'Carla Domingos', 'carla.domingos@example.ao', '$argon2id$v=19$m=65536,t=3,p=4$jsJyrxQkhJh/jYUHmg+ItQ$TGfnU+rKRnE4Dr0s0NTdZ5fFhpAAzc8D0iAp1NPNRXY', 'active', 'user', NOW())
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    status = EXCLUDED.status,
    platform_role = EXCLUDED.platform_role,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

INSERT INTO users (id, name, email, password_hash, status, platform_role, email_verified_at)
VALUES ('01KSEED000USER000000000012', 'Atleta Convidado', 'convite.atleta@example.ao', '', 'invited', 'user', NULL)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    status = EXCLUDED.status,
    platform_role = EXCLUDED.platform_role,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

INSERT INTO users (id, name, email, password_hash, status, platform_role, email_verified_at)
VALUES ('01KSEED000USER000000000013', 'Professor Convidado', 'convite.professor@example.ao', '', 'invited', 'user', NULL)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    status = EXCLUDED.status,
    platform_role = EXCLUDED.platform_role,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

-- Staff
INSERT INTO academy_staff (id, academy_id, user_id, role, display_name, phone, status)
VALUES ('01KSEED000STAFF00000000001', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000001', 'master', 'Mestre Administrador', '+244923100101', 'active')
ON CONFLICT (id) DO UPDATE SET
    role = EXCLUDED.role,
    display_name = EXCLUDED.display_name,
    phone = EXCLUDED.phone,
    status = EXCLUDED.status,
    updated_at = NOW();

INSERT INTO academy_staff (id, academy_id, user_id, role, display_name, phone, status)
VALUES ('01KSEED000STAFF00000000002', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000002', 'staff', 'Gerente Operacional', '+244923100102', 'active')
ON CONFLICT (id) DO UPDATE SET
    role = EXCLUDED.role,
    display_name = EXCLUDED.display_name,
    phone = EXCLUDED.phone,
    status = EXCLUDED.status,
    updated_at = NOW();

-- Professores
INSERT INTO instructors (
    id, academy_id, user_id, name, phone, birth_date, national_id_number, address,
    status, belt, degree
) VALUES ('01KSEED000INSTRUCTOR000001', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000003', 'Professor Carlos Mendes', '+244923200201', '1984-04-12', '006548912LA041', 'Rua Amílcar Cabral, Ingombota', 'active', 'preta', 3)
ON CONFLICT (id) DO UPDATE SET
    user_id = EXCLUDED.user_id,
    name = EXCLUDED.name,
    phone = EXCLUDED.phone,
    birth_date = EXCLUDED.birth_date,
    national_id_number = EXCLUDED.national_id_number,
    address = EXCLUDED.address,
    status = EXCLUDED.status,
    belt = EXCLUDED.belt,
    degree = EXCLUDED.degree,
    updated_at = NOW();

INSERT INTO instructor_locations (instructor_id, location_id) VALUES ('01KSEED000INSTRUCTOR000001', '01KSEED000LOCATION000000001') ON CONFLICT DO NOTHING;
INSERT INTO instructor_locations (instructor_id, location_id) VALUES ('01KSEED000INSTRUCTOR000001', '01KSEED000LOCATION000000002') ON CONFLICT DO NOTHING;

INSERT INTO instructors (
    id, academy_id, user_id, name, phone, birth_date, national_id_number, address,
    status, belt, degree
) VALUES ('01KSEED000INSTRUCTOR000002', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000004', 'Professora Ana Costa', '+244923200202', '1990-09-03', '006548913LA042', 'Condomínio Atlântico, Talatona', 'active', 'marrom', 2)
ON CONFLICT (id) DO UPDATE SET
    user_id = EXCLUDED.user_id,
    name = EXCLUDED.name,
    phone = EXCLUDED.phone,
    birth_date = EXCLUDED.birth_date,
    national_id_number = EXCLUDED.national_id_number,
    address = EXCLUDED.address,
    status = EXCLUDED.status,
    belt = EXCLUDED.belt,
    degree = EXCLUDED.degree,
    updated_at = NOW();

INSERT INTO instructor_locations (instructor_id, location_id) VALUES ('01KSEED000INSTRUCTOR000002', '01KSEED000LOCATION000000002') ON CONFLICT DO NOTHING;

INSERT INTO instructors (
    id, academy_id, user_id, name, phone, birth_date, national_id_number, address,
    status, belt, degree
) VALUES ('01KSEED000INSTRUCTOR000003', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000005', 'Professor Bruno Matias', '+244923200203', '1988-11-21', '006548914LA043', 'Bairro Azul, Luanda', 'traveling', 'preta', 1)
ON CONFLICT (id) DO UPDATE SET
    user_id = EXCLUDED.user_id,
    name = EXCLUDED.name,
    phone = EXCLUDED.phone,
    birth_date = EXCLUDED.birth_date,
    national_id_number = EXCLUDED.national_id_number,
    address = EXCLUDED.address,
    status = EXCLUDED.status,
    belt = EXCLUDED.belt,
    degree = EXCLUDED.degree,
    updated_at = NOW();

INSERT INTO instructor_locations (instructor_id, location_id) VALUES ('01KSEED000INSTRUCTOR000003', '01KSEED000LOCATION000000001') ON CONFLICT DO NOTHING;
INSERT INTO instructor_locations (instructor_id, location_id) VALUES ('01KSEED000INSTRUCTOR000003', '01KSEED000LOCATION000000003') ON CONFLICT DO NOTHING;

INSERT INTO instructors (
    id, academy_id, user_id, name, phone, birth_date, national_id_number, address,
    status, belt, degree
) VALUES ('01KSEED000INSTRUCTOR000004', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000013', 'Professor Convidado', '+244923200204', '1992-02-18', '006548915LA044', 'Rua dos Coqueiros, Luanda', 'inactive', 'roxa', 4)
ON CONFLICT (id) DO UPDATE SET
    user_id = EXCLUDED.user_id,
    name = EXCLUDED.name,
    phone = EXCLUDED.phone,
    birth_date = EXCLUDED.birth_date,
    national_id_number = EXCLUDED.national_id_number,
    address = EXCLUDED.address,
    status = EXCLUDED.status,
    belt = EXCLUDED.belt,
    degree = EXCLUDED.degree,
    updated_at = NOW();

INSERT INTO instructor_locations (instructor_id, location_id) VALUES ('01KSEED000INSTRUCTOR000004', '01KSEED000LOCATION000000001') ON CONFLICT DO NOTHING;

-- Planos
INSERT INTO membership_plans (id, academy_id, name, amount, currency, billing_day, is_active)
VALUES ('01KSEED000PLAN000000000001', '01KSEED000ACADEMY000000001', 'Plano Kids 2x por semana', 18000, 'AOA', 10, true)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    amount = EXCLUDED.amount,
    billing_day = EXCLUDED.billing_day,
    is_active = EXCLUDED.is_active,
    updated_at = NOW();

INSERT INTO membership_plans (id, academy_id, name, amount, currency, billing_day, is_active)
VALUES ('01KSEED000PLAN000000000002', '01KSEED000ACADEMY000000001', 'Plano Adulto Livre', 28000, 'AOA', 10, true)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    amount = EXCLUDED.amount,
    billing_day = EXCLUDED.billing_day,
    is_active = EXCLUDED.is_active,
    updated_at = NOW();

INSERT INTO membership_plans (id, academy_id, name, amount, currency, billing_day, is_active)
VALUES ('01KSEED000PLAN000000000003', '01KSEED000ACADEMY000000001', 'Plano Competidor', 38000, 'AOA', 10, true)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    amount = EXCLUDED.amount,
    billing_day = EXCLUDED.billing_day,
    is_active = EXCLUDED.is_active,
    updated_at = NOW();

INSERT INTO membership_plans (id, academy_id, name, amount, currency, billing_day, is_active)
VALUES ('01KSEED000PLAN000000000004', '01KSEED000ACADEMY000000001', 'Plano Antigo Inativo', 15000, 'AOA', 10, false)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    amount = EXCLUDED.amount,
    billing_day = EXCLUDED.billing_day,
    is_active = EXCLUDED.is_active,
    updated_at = NOW();

-- Atletas
INSERT INTO athletes (
    id, academy_id, user_id, primary_location_id, responsible_instructor_id, code, name,
    status, badge, belt, degree, birth_date, joined_at, weight_kg, height_cm,
    email, phone, guardian_name, national_id_number, address, notes
) VALUES ('01KSEED000ATHLETE000000001', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000006', '01KSEED000LOCATION000000001', '01KSEED000INSTRUCTOR000001', 'ATL-001', 'João Pedro', 'active', 'student', 'branca', 2, '2001-05-14', '2025-01-08', 78, 176, 'joao.pedro@example.ao', '+244923300301', NULL, '005121998LA001', 'Rua da Samba, Luanda', 'Aluno assíduo em turma noturna.')
ON CONFLICT (id) DO UPDATE SET
    primary_location_id = EXCLUDED.primary_location_id,
    responsible_instructor_id = EXCLUDED.responsible_instructor_id,
    code = EXCLUDED.code,
    name = EXCLUDED.name,
    status = EXCLUDED.status,
    belt = EXCLUDED.belt,
    degree = EXCLUDED.degree,
    birth_date = EXCLUDED.birth_date,
    joined_at = EXCLUDED.joined_at,
    weight_kg = EXCLUDED.weight_kg,
    height_cm = EXCLUDED.height_cm,
    email = EXCLUDED.email,
    phone = EXCLUDED.phone,
    guardian_name = EXCLUDED.guardian_name,
    national_id_number = EXCLUDED.national_id_number,
    address = EXCLUDED.address,
    notes = EXCLUDED.notes,
    updated_at = NOW();

INSERT INTO athlete_instructors (athlete_id, instructor_id, relationship_type) VALUES ('01KSEED000ATHLETE000000001', '01KSEED000INSTRUCTOR000001', 'responsible') ON CONFLICT DO NOTHING;

INSERT INTO athletes (
    id, academy_id, user_id, primary_location_id, responsible_instructor_id, code, name,
    status, badge, belt, degree, birth_date, joined_at, weight_kg, height_cm,
    email, phone, guardian_name, national_id_number, address, notes
) VALUES ('01KSEED000ATHLETE000000002', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000007', '01KSEED000LOCATION000000002', '01KSEED000INSTRUCTOR000002', 'ATL-002', 'Marta Silva', 'active', 'student', 'azul', 1, '1998-08-22', '2024-06-12', 62, 165, 'marta.silva@example.ao', '+244923300302', NULL, '005121998LA002', 'Talatona, Luanda', 'Preparação para competição interna.')
ON CONFLICT (id) DO UPDATE SET
    primary_location_id = EXCLUDED.primary_location_id,
    responsible_instructor_id = EXCLUDED.responsible_instructor_id,
    code = EXCLUDED.code,
    name = EXCLUDED.name,
    status = EXCLUDED.status,
    belt = EXCLUDED.belt,
    degree = EXCLUDED.degree,
    birth_date = EXCLUDED.birth_date,
    joined_at = EXCLUDED.joined_at,
    weight_kg = EXCLUDED.weight_kg,
    height_cm = EXCLUDED.height_cm,
    email = EXCLUDED.email,
    phone = EXCLUDED.phone,
    guardian_name = EXCLUDED.guardian_name,
    national_id_number = EXCLUDED.national_id_number,
    address = EXCLUDED.address,
    notes = EXCLUDED.notes,
    updated_at = NOW();

INSERT INTO athlete_instructors (athlete_id, instructor_id, relationship_type) VALUES ('01KSEED000ATHLETE000000002', '01KSEED000INSTRUCTOR000002', 'responsible') ON CONFLICT DO NOTHING;

INSERT INTO athletes (
    id, academy_id, user_id, primary_location_id, responsible_instructor_id, code, name,
    status, badge, belt, degree, birth_date, joined_at, weight_kg, height_cm,
    email, phone, guardian_name, national_id_number, address, notes
) VALUES ('01KSEED000ATHLETE000000003', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000008', '01KSEED000LOCATION000000001', '01KSEED000INSTRUCTOR000001', 'ATL-003', 'Edson Lopes', 'active', 'student', 'branca', 0, '2006-12-03', '2025-03-02', 58, 170, 'edson.lopes@example.ao', '+244923300303', 'Mariana Lopes', '005121998LA003', 'Vila Alice, Luanda', 'Menor de idade com encarregado informado.')
ON CONFLICT (id) DO UPDATE SET
    primary_location_id = EXCLUDED.primary_location_id,
    responsible_instructor_id = EXCLUDED.responsible_instructor_id,
    code = EXCLUDED.code,
    name = EXCLUDED.name,
    status = EXCLUDED.status,
    belt = EXCLUDED.belt,
    degree = EXCLUDED.degree,
    birth_date = EXCLUDED.birth_date,
    joined_at = EXCLUDED.joined_at,
    weight_kg = EXCLUDED.weight_kg,
    height_cm = EXCLUDED.height_cm,
    email = EXCLUDED.email,
    phone = EXCLUDED.phone,
    guardian_name = EXCLUDED.guardian_name,
    national_id_number = EXCLUDED.national_id_number,
    address = EXCLUDED.address,
    notes = EXCLUDED.notes,
    updated_at = NOW();

INSERT INTO athlete_instructors (athlete_id, instructor_id, relationship_type) VALUES ('01KSEED000ATHLETE000000003', '01KSEED000INSTRUCTOR000001', 'responsible') ON CONFLICT DO NOTHING;

INSERT INTO athletes (
    id, academy_id, user_id, primary_location_id, responsible_instructor_id, code, name,
    status, badge, belt, degree, birth_date, joined_at, weight_kg, height_cm,
    email, phone, guardian_name, national_id_number, address, notes
) VALUES ('01KSEED000ATHLETE000000004', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000009', '01KSEED000LOCATION000000002', '01KSEED000INSTRUCTOR000002', 'ATL-004', 'Beatriz Manuel', 'paused', 'student', 'roxa', 3, '1994-01-19', '2023-09-20', 67, 168, 'beatriz.manuel@example.ao', '+244923300304', NULL, '005121998LA004', 'Benfica, Luanda', 'Pausada por viagem profissional.')
ON CONFLICT (id) DO UPDATE SET
    primary_location_id = EXCLUDED.primary_location_id,
    responsible_instructor_id = EXCLUDED.responsible_instructor_id,
    code = EXCLUDED.code,
    name = EXCLUDED.name,
    status = EXCLUDED.status,
    belt = EXCLUDED.belt,
    degree = EXCLUDED.degree,
    birth_date = EXCLUDED.birth_date,
    joined_at = EXCLUDED.joined_at,
    weight_kg = EXCLUDED.weight_kg,
    height_cm = EXCLUDED.height_cm,
    email = EXCLUDED.email,
    phone = EXCLUDED.phone,
    guardian_name = EXCLUDED.guardian_name,
    national_id_number = EXCLUDED.national_id_number,
    address = EXCLUDED.address,
    notes = EXCLUDED.notes,
    updated_at = NOW();

INSERT INTO athlete_instructors (athlete_id, instructor_id, relationship_type) VALUES ('01KSEED000ATHLETE000000004', '01KSEED000INSTRUCTOR000002', 'responsible') ON CONFLICT DO NOTHING;

INSERT INTO athletes (
    id, academy_id, user_id, primary_location_id, responsible_instructor_id, code, name,
    status, badge, belt, degree, birth_date, joined_at, weight_kg, height_cm,
    email, phone, guardian_name, national_id_number, address, notes
) VALUES ('01KSEED000ATHLETE000000005', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000010', '01KSEED000LOCATION000000001', '01KSEED000INSTRUCTOR000003', 'ATL-005', 'Nuno Ferreira', 'active', 'student', 'marrom', 4, '1989-07-30', '2022-11-11', 84, 181, 'nuno.ferreira@example.ao', '+244923300305', NULL, '005121998LA005', 'Maculusso, Luanda', 'Aluno avançado com apoio a turmas iniciantes.')
ON CONFLICT (id) DO UPDATE SET
    primary_location_id = EXCLUDED.primary_location_id,
    responsible_instructor_id = EXCLUDED.responsible_instructor_id,
    code = EXCLUDED.code,
    name = EXCLUDED.name,
    status = EXCLUDED.status,
    belt = EXCLUDED.belt,
    degree = EXCLUDED.degree,
    birth_date = EXCLUDED.birth_date,
    joined_at = EXCLUDED.joined_at,
    weight_kg = EXCLUDED.weight_kg,
    height_cm = EXCLUDED.height_cm,
    email = EXCLUDED.email,
    phone = EXCLUDED.phone,
    guardian_name = EXCLUDED.guardian_name,
    national_id_number = EXCLUDED.national_id_number,
    address = EXCLUDED.address,
    notes = EXCLUDED.notes,
    updated_at = NOW();

INSERT INTO athlete_instructors (athlete_id, instructor_id, relationship_type) VALUES ('01KSEED000ATHLETE000000005', '01KSEED000INSTRUCTOR000003', 'responsible') ON CONFLICT DO NOTHING;

INSERT INTO athletes (
    id, academy_id, user_id, primary_location_id, responsible_instructor_id, code, name,
    status, badge, belt, degree, birth_date, joined_at, weight_kg, height_cm,
    email, phone, guardian_name, national_id_number, address, notes
) VALUES ('01KSEED000ATHLETE000000006', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000011', '01KSEED000LOCATION000000001', '01KSEED000INSTRUCTOR000001', 'ATL-006', 'Carla Domingos', 'inactive', 'student', 'azul', 2, '1999-10-10', '2024-02-05', 59, 162, 'carla.domingos@example.ao', '+244923300306', NULL, '005121998LA006', 'Maianga, Luanda', 'Inativa por falta de renovação.')
ON CONFLICT (id) DO UPDATE SET
    primary_location_id = EXCLUDED.primary_location_id,
    responsible_instructor_id = EXCLUDED.responsible_instructor_id,
    code = EXCLUDED.code,
    name = EXCLUDED.name,
    status = EXCLUDED.status,
    belt = EXCLUDED.belt,
    degree = EXCLUDED.degree,
    birth_date = EXCLUDED.birth_date,
    joined_at = EXCLUDED.joined_at,
    weight_kg = EXCLUDED.weight_kg,
    height_cm = EXCLUDED.height_cm,
    email = EXCLUDED.email,
    phone = EXCLUDED.phone,
    guardian_name = EXCLUDED.guardian_name,
    national_id_number = EXCLUDED.national_id_number,
    address = EXCLUDED.address,
    notes = EXCLUDED.notes,
    updated_at = NOW();

INSERT INTO athlete_instructors (athlete_id, instructor_id, relationship_type) VALUES ('01KSEED000ATHLETE000000006', '01KSEED000INSTRUCTOR000001', 'responsible') ON CONFLICT DO NOTHING;

INSERT INTO athletes (
    id, academy_id, user_id, primary_location_id, responsible_instructor_id, code, name,
    status, badge, belt, degree, birth_date, joined_at, weight_kg, height_cm,
    email, phone, guardian_name, national_id_number, address, notes
) VALUES ('01KSEED000ATHLETE000000007', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000012', '01KSEED000LOCATION000000001', '01KSEED000INSTRUCTOR000001', 'ATL-007', 'Atleta Convidado', 'inactive', 'student', 'branca', 0, '2002-03-11', '2026-05-01', 73, 174, 'convite.atleta@example.ao', '+244923300307', NULL, '005121998LA007', 'Kilamba, Luanda', 'Pré-cadastro criado por convite pendente.')
ON CONFLICT (id) DO UPDATE SET
    primary_location_id = EXCLUDED.primary_location_id,
    responsible_instructor_id = EXCLUDED.responsible_instructor_id,
    code = EXCLUDED.code,
    name = EXCLUDED.name,
    status = EXCLUDED.status,
    belt = EXCLUDED.belt,
    degree = EXCLUDED.degree,
    birth_date = EXCLUDED.birth_date,
    joined_at = EXCLUDED.joined_at,
    weight_kg = EXCLUDED.weight_kg,
    height_cm = EXCLUDED.height_cm,
    email = EXCLUDED.email,
    phone = EXCLUDED.phone,
    guardian_name = EXCLUDED.guardian_name,
    national_id_number = EXCLUDED.national_id_number,
    address = EXCLUDED.address,
    notes = EXCLUDED.notes,
    updated_at = NOW();

INSERT INTO athlete_instructors (athlete_id, instructor_id, relationship_type) VALUES ('01KSEED000ATHLETE000000007', '01KSEED000INSTRUCTOR000001', 'responsible') ON CONFLICT DO NOTHING;

-- Convites pendentes
INSERT INTO user_invitations (
    id, academy_id, user_id, invited_by_user_id, target_type, target_id, email,
    token_hash, otp_code_hash, status, expires_at, resent_at, resend_count
) VALUES
    ('01KSEED000INVITE0000000001', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000012', '01KSEED000USER000000000002', 'athlete', '01KSEED000ATHLETE000000007', 'convite.atleta@example.ao', 'seed-token-athlete', 'seed-otp-athlete', 'pending', NOW() + INTERVAL '7 days', NOW() - INTERVAL '1 day', 1),
    ('01KSEED000INVITE0000000002', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000013', '01KSEED000USER000000000002', 'instructor', '01KSEED000INSTRUCTOR000004', 'convite.professor@example.ao', 'seed-token-instructor', 'seed-otp-instructor', 'pending', NOW() + INTERVAL '7 days', NULL, 0)
ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    expires_at = EXCLUDED.expires_at,
    resent_at = EXCLUDED.resent_at,
    resend_count = EXCLUDED.resend_count,
    updated_at = NOW();

-- Matrículas, cobranças e pagamentos
INSERT INTO athlete_memberships (id, academy_id, athlete_id, plan_id, status, started_at, ended_at)
VALUES ('01KSEED000MEMBERSHIP000001', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000001', '01KSEED000PLAN000000000002', 'active', '2025-01-08', NULL)
ON CONFLICT (id) DO UPDATE SET
    plan_id = EXCLUDED.plan_id,
    status = EXCLUDED.status,
    started_at = EXCLUDED.started_at,
    ended_at = EXCLUDED.ended_at,
    updated_at = NOW();

INSERT INTO membership_charges (
    id, academy_id, athlete_id, membership_id, charge_type, reference_month, amount, currency, status, due_date, paid_at, description
) VALUES
    ('01KSEED000CHARGEENROLL000001', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000001', '01KSEED000MEMBERSHIP000001', 'enrollment', DATE '2026-05-01', 12000, 'AOA', 'paid', DATE '2026-05-10', NOW() - INTERVAL '20 days', 'Matrícula inicial'),
    ('01KSEED000CHARGEMONTH0000001', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000001', '01KSEED000MEMBERSHIP000001', 'monthly', DATE '2026-05-01', 28000, 'AOA', 'paid', DATE '2026-05-10', NOW() - INTERVAL '2 days', 'Mensalidade Maio 2026'),
    ('01KSEED000CHARGENEXT00000001', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000001', '01KSEED000MEMBERSHIP000001', 'monthly', DATE '2026-06-01', 28000, 'AOA', 'due_soon', DATE '2026-06-10', NULL, 'Mensalidade Junho 2026 adiantada')
ON CONFLICT (athlete_id, reference_month, charge_type) DO UPDATE SET
    amount = EXCLUDED.amount,
    status = EXCLUDED.status,
    due_date = EXCLUDED.due_date,
    paid_at = EXCLUDED.paid_at,
    description = EXCLUDED.description,
    updated_at = NOW();

INSERT INTO payments (
    id, academy_id, charge_id, athlete_id, amount, currency, method, reference, status, paid_at,
    proof_file_name, proof_file_path, proof_mime_type, proof_file_size, registered_by
) VALUES (
    '01KSEED000PAYMENT000000001', '01KSEED000ACADEMY000000001', '01KSEED000CHARGEMONTH0000001', '01KSEED000ATHLETE000000001', 28000, 'AOA', 'bank_transfer', 'PAY-2026-05-001', 'paid', NOW() - INTERVAL '1 days',
    'comprovativo-atl001.pdf', '/demo/proofs/atl001-maio-2026.pdf', 'application/pdf', 248192, '01KSEED000USER000000000002'
) ON CONFLICT (id) DO UPDATE SET
    amount = EXCLUDED.amount,
    method = EXCLUDED.method,
    reference = EXCLUDED.reference,
    status = EXCLUDED.status,
    paid_at = EXCLUDED.paid_at,
    proof_file_name = EXCLUDED.proof_file_name,
    proof_file_path = EXCLUDED.proof_file_path,
    updated_at = NOW();

INSERT INTO athlete_memberships (id, academy_id, athlete_id, plan_id, status, started_at, ended_at)
VALUES ('01KSEED000MEMBERSHIP000002', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000002', '01KSEED000PLAN000000000003', 'active', '2024-06-12', NULL)
ON CONFLICT (id) DO UPDATE SET
    plan_id = EXCLUDED.plan_id,
    status = EXCLUDED.status,
    started_at = EXCLUDED.started_at,
    ended_at = EXCLUDED.ended_at,
    updated_at = NOW();

INSERT INTO membership_charges (
    id, academy_id, athlete_id, membership_id, charge_type, reference_month, amount, currency, status, due_date, paid_at, description
) VALUES
    ('01KSEED000CHARGEENROLL000002', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000002', '01KSEED000MEMBERSHIP000002', 'enrollment', DATE '2026-05-01', 12000, 'AOA', 'paid', DATE '2026-05-10', NOW() - INTERVAL '20 days', 'Matrícula inicial'),
    ('01KSEED000CHARGEMONTH0000002', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000002', '01KSEED000MEMBERSHIP000002', 'monthly', DATE '2026-05-01', 28000, 'AOA', 'paid', DATE '2026-05-10', NOW() - INTERVAL '5 days', 'Mensalidade Maio 2026'),
    ('01KSEED000CHARGENEXT00000002', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000002', '01KSEED000MEMBERSHIP000002', 'monthly', DATE '2026-06-01', 28000, 'AOA', 'paid', DATE '2026-06-10', NOW() - INTERVAL '1 day', 'Mensalidade Junho 2026 adiantada')
ON CONFLICT (athlete_id, reference_month, charge_type) DO UPDATE SET
    amount = EXCLUDED.amount,
    status = EXCLUDED.status,
    due_date = EXCLUDED.due_date,
    paid_at = EXCLUDED.paid_at,
    description = EXCLUDED.description,
    updated_at = NOW();

INSERT INTO payments (
    id, academy_id, charge_id, athlete_id, amount, currency, method, reference, status, paid_at,
    proof_file_name, proof_file_path, proof_mime_type, proof_file_size, registered_by
) VALUES (
    '01KSEED000PAYMENT000000002', '01KSEED000ACADEMY000000001', '01KSEED000CHARGEMONTH0000002', '01KSEED000ATHLETE000000002', 28000, 'AOA', 'tpa', 'PAY-2026-05-002', 'paid', NOW() - INTERVAL '2 days',
    'comprovativo-atl002.pdf', '/demo/proofs/atl002-maio-2026.pdf', 'application/pdf', 248192, '01KSEED000USER000000000002'
) ON CONFLICT (id) DO UPDATE SET
    amount = EXCLUDED.amount,
    method = EXCLUDED.method,
    reference = EXCLUDED.reference,
    status = EXCLUDED.status,
    paid_at = EXCLUDED.paid_at,
    proof_file_name = EXCLUDED.proof_file_name,
    proof_file_path = EXCLUDED.proof_file_path,
    updated_at = NOW();

INSERT INTO athlete_memberships (id, academy_id, athlete_id, plan_id, status, started_at, ended_at)
VALUES ('01KSEED000MEMBERSHIP000003', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000003', '01KSEED000PLAN000000000001', 'active', '2025-03-02', NULL)
ON CONFLICT (id) DO UPDATE SET
    plan_id = EXCLUDED.plan_id,
    status = EXCLUDED.status,
    started_at = EXCLUDED.started_at,
    ended_at = EXCLUDED.ended_at,
    updated_at = NOW();

INSERT INTO membership_charges (
    id, academy_id, athlete_id, membership_id, charge_type, reference_month, amount, currency, status, due_date, paid_at, description
) VALUES
    ('01KSEED000CHARGEENROLL000003', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000003', '01KSEED000MEMBERSHIP000003', 'enrollment', DATE '2026-05-01', 12000, 'AOA', 'paid', DATE '2026-05-10', NOW() - INTERVAL '20 days', 'Matrícula inicial'),
    ('01KSEED000CHARGEMONTH0000003', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000003', '01KSEED000MEMBERSHIP000003', 'monthly', DATE '2026-05-01', 28000, 'AOA', 'overdue', DATE '2026-05-10', NULL, 'Mensalidade Maio 2026'),
    ('01KSEED000CHARGENEXT00000003', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000003', '01KSEED000MEMBERSHIP000003', 'monthly', DATE '2026-06-01', 28000, 'AOA', 'due_soon', DATE '2026-06-10', NULL, 'Mensalidade Junho 2026 adiantada')
ON CONFLICT (athlete_id, reference_month, charge_type) DO UPDATE SET
    amount = EXCLUDED.amount,
    status = EXCLUDED.status,
    due_date = EXCLUDED.due_date,
    paid_at = EXCLUDED.paid_at,
    description = EXCLUDED.description,
    updated_at = NOW();

INSERT INTO athlete_memberships (id, academy_id, athlete_id, plan_id, status, started_at, ended_at)
VALUES ('01KSEED000MEMBERSHIP000004', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000004', '01KSEED000PLAN000000000002', 'paused', '2023-09-20', NULL)
ON CONFLICT (id) DO UPDATE SET
    plan_id = EXCLUDED.plan_id,
    status = EXCLUDED.status,
    started_at = EXCLUDED.started_at,
    ended_at = EXCLUDED.ended_at,
    updated_at = NOW();

INSERT INTO membership_charges (
    id, academy_id, athlete_id, membership_id, charge_type, reference_month, amount, currency, status, due_date, paid_at, description
) VALUES
    ('01KSEED000CHARGEENROLL000004', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000004', '01KSEED000MEMBERSHIP000004', 'enrollment', DATE '2026-05-01', 12000, 'AOA', 'paid', DATE '2026-05-10', NOW() - INTERVAL '20 days', 'Matrícula inicial'),
    ('01KSEED000CHARGEMONTH0000004', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000004', '01KSEED000MEMBERSHIP000004', 'monthly', DATE '2026-05-01', 28000, 'AOA', 'due_soon', DATE '2026-05-10', NULL, 'Mensalidade Maio 2026'),
    ('01KSEED000CHARGENEXT00000004', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000004', '01KSEED000MEMBERSHIP000004', 'monthly', DATE '2026-06-01', 28000, 'AOA', 'due_soon', DATE '2026-06-10', NULL, 'Mensalidade Junho 2026 adiantada')
ON CONFLICT (athlete_id, reference_month, charge_type) DO UPDATE SET
    amount = EXCLUDED.amount,
    status = EXCLUDED.status,
    due_date = EXCLUDED.due_date,
    paid_at = EXCLUDED.paid_at,
    description = EXCLUDED.description,
    updated_at = NOW();

INSERT INTO athlete_memberships (id, academy_id, athlete_id, plan_id, status, started_at, ended_at)
VALUES ('01KSEED000MEMBERSHIP000005', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000005', '01KSEED000PLAN000000000003', 'active', '2022-11-11', NULL)
ON CONFLICT (id) DO UPDATE SET
    plan_id = EXCLUDED.plan_id,
    status = EXCLUDED.status,
    started_at = EXCLUDED.started_at,
    ended_at = EXCLUDED.ended_at,
    updated_at = NOW();

INSERT INTO membership_charges (
    id, academy_id, athlete_id, membership_id, charge_type, reference_month, amount, currency, status, due_date, paid_at, description
) VALUES
    ('01KSEED000CHARGEENROLL000005', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000005', '01KSEED000MEMBERSHIP000005', 'enrollment', DATE '2026-05-01', 12000, 'AOA', 'paid', DATE '2026-05-10', NOW() - INTERVAL '20 days', 'Matrícula inicial'),
    ('01KSEED000CHARGEMONTH0000005', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000005', '01KSEED000MEMBERSHIP000005', 'monthly', DATE '2026-05-01', 28000, 'AOA', 'paid', DATE '2026-05-10', NOW() - INTERVAL '1 day', 'Mensalidade Maio 2026'),
    ('01KSEED000CHARGENEXT00000005', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000005', '01KSEED000MEMBERSHIP000005', 'monthly', DATE '2026-06-01', 28000, 'AOA', 'due_soon', DATE '2026-06-10', NULL, 'Mensalidade Junho 2026 adiantada')
ON CONFLICT (athlete_id, reference_month, charge_type) DO UPDATE SET
    amount = EXCLUDED.amount,
    status = EXCLUDED.status,
    due_date = EXCLUDED.due_date,
    paid_at = EXCLUDED.paid_at,
    description = EXCLUDED.description,
    updated_at = NOW();

INSERT INTO payments (
    id, academy_id, charge_id, athlete_id, amount, currency, method, reference, status, paid_at,
    proof_file_name, proof_file_path, proof_mime_type, proof_file_size, registered_by
) VALUES (
    '01KSEED000PAYMENT000000005', '01KSEED000ACADEMY000000001', '01KSEED000CHARGEMONTH0000005', '01KSEED000ATHLETE000000005', 28000, 'AOA', 'cash', 'PAY-2026-05-005', 'paid', NOW() - INTERVAL '5 days',
    'comprovativo-atl005.pdf', '/demo/proofs/atl005-maio-2026.pdf', 'application/pdf', 248192, '01KSEED000USER000000000002'
) ON CONFLICT (id) DO UPDATE SET
    amount = EXCLUDED.amount,
    method = EXCLUDED.method,
    reference = EXCLUDED.reference,
    status = EXCLUDED.status,
    paid_at = EXCLUDED.paid_at,
    proof_file_name = EXCLUDED.proof_file_name,
    proof_file_path = EXCLUDED.proof_file_path,
    updated_at = NOW();

INSERT INTO athlete_memberships (id, academy_id, athlete_id, plan_id, status, started_at, ended_at)
VALUES ('01KSEED000MEMBERSHIP000006', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000006', '01KSEED000PLAN000000000002', 'cancelled', '2024-02-05', '2026-04-30')
ON CONFLICT (id) DO UPDATE SET
    plan_id = EXCLUDED.plan_id,
    status = EXCLUDED.status,
    started_at = EXCLUDED.started_at,
    ended_at = EXCLUDED.ended_at,
    updated_at = NOW();

INSERT INTO membership_charges (
    id, academy_id, athlete_id, membership_id, charge_type, reference_month, amount, currency, status, due_date, paid_at, description
) VALUES
    ('01KSEED000CHARGEENROLL000006', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000006', '01KSEED000MEMBERSHIP000006', 'enrollment', DATE '2026-05-01', 12000, 'AOA', 'paid', DATE '2026-05-10', NOW() - INTERVAL '20 days', 'Matrícula inicial'),
    ('01KSEED000CHARGEMONTH0000006', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000006', '01KSEED000MEMBERSHIP000006', 'monthly', DATE '2026-05-01', 28000, 'AOA', 'cancelled', DATE '2026-05-10', NULL, 'Mensalidade Maio 2026'),
    ('01KSEED000CHARGENEXT00000006', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000006', '01KSEED000MEMBERSHIP000006', 'monthly', DATE '2026-06-01', 28000, 'AOA', 'cancelled', DATE '2026-06-10', NULL, 'Mensalidade Junho 2026 adiantada')
ON CONFLICT (athlete_id, reference_month, charge_type) DO UPDATE SET
    amount = EXCLUDED.amount,
    status = EXCLUDED.status,
    due_date = EXCLUDED.due_date,
    paid_at = EXCLUDED.paid_at,
    description = EXCLUDED.description,
    updated_at = NOW();

-- Graduações
INSERT INTO graduation_records (
    id, academy_id, athlete_id, awarded_by_instructor_id, award_type, belt, degree,
    professor_name_snapshot, academy_name_snapshot, awarded_at, notes
) VALUES ('01KSEED000GRAD000000000001', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000001', '01KSEED000INSTRUCTOR000001', 'grau', 'branca', 2, 'Professor Carlos Mendes', 'GFTeam Luanda', '2026-03-15', 'Evolução consistente em defesa pessoal.')
ON CONFLICT (id) DO UPDATE SET
    belt = EXCLUDED.belt,
    degree = EXCLUDED.degree,
    awarded_at = EXCLUDED.awarded_at,
    notes = EXCLUDED.notes,
    updated_at = NOW();

INSERT INTO graduation_records (
    id, academy_id, athlete_id, awarded_by_instructor_id, award_type, belt, degree,
    professor_name_snapshot, academy_name_snapshot, awarded_at, notes
) VALUES ('01KSEED000GRAD000000000002', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000002', '01KSEED000INSTRUCTOR000002', 'faixa', 'azul', 1, 'Professora Ana Costa', 'GFTeam Luanda', '2025-12-20', 'Promoção em exame técnico.')
ON CONFLICT (id) DO UPDATE SET
    belt = EXCLUDED.belt,
    degree = EXCLUDED.degree,
    awarded_at = EXCLUDED.awarded_at,
    notes = EXCLUDED.notes,
    updated_at = NOW();

INSERT INTO graduation_records (
    id, academy_id, athlete_id, awarded_by_instructor_id, award_type, belt, degree,
    professor_name_snapshot, academy_name_snapshot, awarded_at, notes
) VALUES ('01KSEED000GRAD000000000003', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000005', '01KSEED000INSTRUCTOR000003', 'grau', 'marrom', 4, 'Professor Bruno Matias', 'GFTeam Luanda', '2026-01-27', 'Aprovado em avaliação competitiva.')
ON CONFLICT (id) DO UPDATE SET
    belt = EXCLUDED.belt,
    degree = EXCLUDED.degree,
    awarded_at = EXCLUDED.awarded_at,
    notes = EXCLUDED.notes,
    updated_at = NOW();

-- Agenda e presenças
INSERT INTO agenda_events (
    id, academy_id, location_id, responsible_instructor_id, type, status, title, description,
    category, category_accent, starts_at, ends_at, capacity, training_type, training_level,
    recurrence_label, published_at, finalized_at, created_by, updated_by
) VALUES (
    '01KSEED000EVENT000000000001', '01KSEED000ACADEMY000000001', '01KSEED000LOCATION000000001', '01KSEED000INSTRUCTOR000001', 'training', 'finalized', 'Jiu-Jitsu Adulto No-Gi', 'Evento gerado pelo seed demo completo.',
    'training', 'primary', NOW() - INTERVAL '20 days', NOW() - INTERVAL '20 days' + INTERVAL '90 minutes', 28, 'No-Gi', 'intermediário',
    'Semanal', NOW() - INTERVAL '10 days', NOW() - INTERVAL '6 days', '01KSEED000USER000000000002', '01KSEED000USER000000000002'
) ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    title = EXCLUDED.title,
    starts_at = EXCLUDED.starts_at,
    ends_at = EXCLUDED.ends_at,
    capacity = EXCLUDED.capacity,
    training_type = EXCLUDED.training_type,
    training_level = EXCLUDED.training_level,
    finalized_at = EXCLUDED.finalized_at,
    updated_at = NOW();

INSERT INTO agenda_events (
    id, academy_id, location_id, responsible_instructor_id, type, status, title, description,
    category, category_accent, starts_at, ends_at, capacity, training_type, training_level,
    recurrence_label, published_at, finalized_at, created_by, updated_by
) VALUES (
    '01KSEED000EVENT000000000002', '01KSEED000ACADEMY000000001', '01KSEED000LOCATION000000001', '01KSEED000INSTRUCTOR000001', 'training', 'finalized', 'Fundamentos Manhã', 'Evento gerado pelo seed demo completo.',
    'training', 'primary', NOW() - INTERVAL '7 days', NOW() - INTERVAL '7 days' + INTERVAL '75 minutes', 24, 'Gi', 'iniciante',
    'Semanal', NOW() - INTERVAL '10 days', NOW() - INTERVAL '6 days', '01KSEED000USER000000000002', '01KSEED000USER000000000002'
) ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    title = EXCLUDED.title,
    starts_at = EXCLUDED.starts_at,
    ends_at = EXCLUDED.ends_at,
    capacity = EXCLUDED.capacity,
    training_type = EXCLUDED.training_type,
    training_level = EXCLUDED.training_level,
    finalized_at = EXCLUDED.finalized_at,
    updated_at = NOW();

INSERT INTO agenda_events (
    id, academy_id, location_id, responsible_instructor_id, type, status, title, description,
    category, category_accent, starts_at, ends_at, capacity, training_type, training_level,
    recurrence_label, published_at, finalized_at, created_by, updated_by
) VALUES (
    '01KSEED000EVENT000000000003', '01KSEED000ACADEMY000000001', '01KSEED000LOCATION000000002', '01KSEED000INSTRUCTOR000002', 'training', 'open_for_check_in', 'Treino Livre Talatona', 'Evento gerado pelo seed demo completo.',
    'training', 'primary', NOW() + INTERVAL '2 hours', NOW() + INTERVAL '3 hours 30 minutes', 30, 'Gi', 'todos',
    'Semanal', NOW() - INTERVAL '10 days', NULL, '01KSEED000USER000000000002', '01KSEED000USER000000000002'
) ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    title = EXCLUDED.title,
    starts_at = EXCLUDED.starts_at,
    ends_at = EXCLUDED.ends_at,
    capacity = EXCLUDED.capacity,
    training_type = EXCLUDED.training_type,
    training_level = EXCLUDED.training_level,
    finalized_at = EXCLUDED.finalized_at,
    updated_at = NOW();

INSERT INTO agenda_events (
    id, academy_id, location_id, responsible_instructor_id, type, status, title, description,
    category, category_accent, starts_at, ends_at, capacity, training_type, training_level,
    recurrence_label, published_at, finalized_at, created_by, updated_by
) VALUES (
    '01KSEED000EVENT000000000004', '01KSEED000ACADEMY000000001', '01KSEED000LOCATION000000001', '01KSEED000INSTRUCTOR000001', 'training', 'scheduled', 'Kids Jiu-Jitsu', 'Evento gerado pelo seed demo completo.',
    'training', 'primary', NOW() + INTERVAL '1 day', NOW() + INTERVAL '1 day 1 hour', 18, 'Kids', 'iniciante',
    'Semanal', NOW() - INTERVAL '10 days', NULL, '01KSEED000USER000000000002', '01KSEED000USER000000000002'
) ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    title = EXCLUDED.title,
    starts_at = EXCLUDED.starts_at,
    ends_at = EXCLUDED.ends_at,
    capacity = EXCLUDED.capacity,
    training_type = EXCLUDED.training_type,
    training_level = EXCLUDED.training_level,
    finalized_at = EXCLUDED.finalized_at,
    updated_at = NOW();

INSERT INTO agenda_events (
    id, academy_id, location_id, responsible_instructor_id, type, status, title, description,
    category, category_accent, starts_at, ends_at, capacity, training_type, training_level,
    recurrence_label, published_at, finalized_at, created_by, updated_by
) VALUES (
    '01KSEED000EVENT000000000005', '01KSEED000ACADEMY000000001', '01KSEED000LOCATION000000003', '01KSEED000INSTRUCTOR000003', 'seminar', 'scheduled', 'Seminário de Defesa Pessoal', 'Evento gerado pelo seed demo completo.',
    'seminar', 'primary', NOW() + INTERVAL '5 days', NOW() + INTERVAL '5 days 3 hours', 60, NULL, NULL,
    'Semanal', NOW() - INTERVAL '10 days', NULL, '01KSEED000USER000000000002', '01KSEED000USER000000000002'
) ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    title = EXCLUDED.title,
    starts_at = EXCLUDED.starts_at,
    ends_at = EXCLUDED.ends_at,
    capacity = EXCLUDED.capacity,
    training_type = EXCLUDED.training_type,
    training_level = EXCLUDED.training_level,
    finalized_at = EXCLUDED.finalized_at,
    updated_at = NOW();

INSERT INTO agenda_events (
    id, academy_id, location_id, responsible_instructor_id, type, status, title, description,
    category, category_accent, starts_at, ends_at, capacity, training_type, training_level,
    recurrence_label, published_at, finalized_at, created_by, updated_by
) VALUES (
    '01KSEED000EVENT000000000006', '01KSEED000ACADEMY000000001', '01KSEED000LOCATION000000002', '01KSEED000INSTRUCTOR000002', 'graduation_exam', 'scheduled', 'Exame de Graduação Azul', 'Evento gerado pelo seed demo completo.',
    'graduation_exam', 'primary', NOW() + INTERVAL '12 days', NOW() + INTERVAL '12 days 2 hours', 40, NULL, NULL,
    'Semanal', NOW() - INTERVAL '10 days', NULL, '01KSEED000USER000000000002', '01KSEED000USER000000000002'
) ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    title = EXCLUDED.title,
    starts_at = EXCLUDED.starts_at,
    ends_at = EXCLUDED.ends_at,
    capacity = EXCLUDED.capacity,
    training_type = EXCLUDED.training_type,
    training_level = EXCLUDED.training_level,
    finalized_at = EXCLUDED.finalized_at,
    updated_at = NOW();

INSERT INTO agenda_events (
    id, academy_id, location_id, responsible_instructor_id, type, status, title, description,
    category, category_accent, starts_at, ends_at, capacity, training_type, training_level,
    recurrence_label, published_at, finalized_at, created_by, updated_by
) VALUES (
    '01KSEED000EVENT000000000007', '01KSEED000ACADEMY000000001', '01KSEED000LOCATION000000001', '01KSEED000INSTRUCTOR000001', 'block', 'scheduled', 'Manutenção do Tatame', 'Evento gerado pelo seed demo completo.',
    'block', 'primary', NOW() + INTERVAL '8 days', NOW() + INTERVAL '8 days 4 hours', 1, NULL, NULL,
    'Semanal', NOW() - INTERVAL '10 days', NULL, '01KSEED000USER000000000002', '01KSEED000USER000000000002'
) ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    title = EXCLUDED.title,
    starts_at = EXCLUDED.starts_at,
    ends_at = EXCLUDED.ends_at,
    capacity = EXCLUDED.capacity,
    training_type = EXCLUDED.training_type,
    training_level = EXCLUDED.training_level,
    finalized_at = EXCLUDED.finalized_at,
    updated_at = NOW();

INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000001', '01KSEED000EVENT000000000001', '01KSEED000ATHLETE000000001', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000002', '01KSEED000EVENT000000000001', '01KSEED000ATHLETE000000002', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000003', '01KSEED000EVENT000000000001', '01KSEED000ATHLETE000000003', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000004', '01KSEED000EVENT000000000001', '01KSEED000ATHLETE000000004', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000005', '01KSEED000EVENT000000000001', '01KSEED000ATHLETE000000005', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000006', '01KSEED000EVENT000000000002', '01KSEED000ATHLETE000000001', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000007', '01KSEED000EVENT000000000002', '01KSEED000ATHLETE000000002', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000008', '01KSEED000EVENT000000000002', '01KSEED000ATHLETE000000003', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000009', '01KSEED000EVENT000000000002', '01KSEED000ATHLETE000000004', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000010', '01KSEED000EVENT000000000002', '01KSEED000ATHLETE000000005', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000011', '01KSEED000EVENT000000000003', '01KSEED000ATHLETE000000001', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000012', '01KSEED000EVENT000000000003', '01KSEED000ATHLETE000000002', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000013', '01KSEED000EVENT000000000003', '01KSEED000ATHLETE000000003', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000014', '01KSEED000EVENT000000000003', '01KSEED000ATHLETE000000004', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000015', '01KSEED000EVENT000000000003', '01KSEED000ATHLETE000000005', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000016', '01KSEED000EVENT000000000004', '01KSEED000ATHLETE000000001', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000017', '01KSEED000EVENT000000000004', '01KSEED000ATHLETE000000002', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000018', '01KSEED000EVENT000000000004', '01KSEED000ATHLETE000000003', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000019', '01KSEED000EVENT000000000004', '01KSEED000ATHLETE000000004', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000020', '01KSEED000EVENT000000000004', '01KSEED000ATHLETE000000005', 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, instructor_id, role, is_responsible_professor, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000021', '01KSEED000EVENT000000000001', '01KSEED000INSTRUCTOR000001', 'professor', TRUE, 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, instructor_id, role, is_responsible_professor, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000022', '01KSEED000EVENT000000000002', '01KSEED000INSTRUCTOR000001', 'professor', TRUE, 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, instructor_id, role, is_responsible_professor, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000023', '01KSEED000EVENT000000000003', '01KSEED000INSTRUCTOR000002', 'professor', TRUE, 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, instructor_id, role, is_responsible_professor, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000024', '01KSEED000EVENT000000000004', '01KSEED000INSTRUCTOR000001', 'professor', TRUE, 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, instructor_id, role, is_responsible_professor, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000025', '01KSEED000EVENT000000000005', '01KSEED000INSTRUCTOR000003', 'professor', TRUE, 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO agenda_event_participants (id, event_id, instructor_id, role, is_responsible_professor, eligibility_status)
VALUES ('01KSEED000PARTICIPANT000026', '01KSEED000EVENT000000000006', '01KSEED000INSTRUCTOR000002', 'professor', TRUE, 'enrolled')
ON CONFLICT (id) DO NOTHING;
INSERT INTO attendance_records (
    id, event_id, athlete_id, instructor_id, role, status, is_self_request,
    pending_marked_at, location_validated_at, confirmed_at, confirmed_by_instructor_id,
    last_validated_latitude, last_validated_longitude, distance_meters, source, client_mutation_id
) VALUES (
    '01KSEED000ATTEND0000000001', '01KSEED000EVENT000000000001', '01KSEED000ATHLETE000000001', NULL, 'athlete', 'confirmed', true,
    NOW() - INTERVAL '20 days', NOW() - INTERVAL '20 days' + INTERVAL '10 minutes', NOW() - INTERVAL '20 days' + INTERVAL '20 minutes', '01KSEED000INSTRUCTOR000001',
    -8.8275000, 13.2343000, 18, 'mobile', 'seed-01KSEED000ATTEND0000000001'
) ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    location_validated_at = EXCLUDED.location_validated_at,
    confirmed_at = EXCLUDED.confirmed_at,
    confirmed_by_instructor_id = EXCLUDED.confirmed_by_instructor_id,
    updated_at = NOW();

INSERT INTO attendance_records (
    id, event_id, athlete_id, instructor_id, role, status, is_self_request,
    pending_marked_at, location_validated_at, confirmed_at, confirmed_by_instructor_id,
    last_validated_latitude, last_validated_longitude, distance_meters, source, client_mutation_id
) VALUES (
    '01KSEED000ATTEND0000000002', '01KSEED000EVENT000000000001', '01KSEED000ATHLETE000000002', NULL, 'athlete', 'confirmed', true,
    NOW() - INTERVAL '20 days', NOW() - INTERVAL '20 days' + INTERVAL '10 minutes', NOW() - INTERVAL '20 days' + INTERVAL '20 minutes', '01KSEED000INSTRUCTOR000001',
    -8.8275000, 13.2343000, 18, 'mobile', 'seed-01KSEED000ATTEND0000000002'
) ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    location_validated_at = EXCLUDED.location_validated_at,
    confirmed_at = EXCLUDED.confirmed_at,
    confirmed_by_instructor_id = EXCLUDED.confirmed_by_instructor_id,
    updated_at = NOW();

INSERT INTO attendance_records (
    id, event_id, athlete_id, instructor_id, role, status, is_self_request,
    pending_marked_at, location_validated_at, confirmed_at, confirmed_by_instructor_id,
    last_validated_latitude, last_validated_longitude, distance_meters, source, client_mutation_id
) VALUES (
    '01KSEED000ATTEND0000000003', '01KSEED000EVENT000000000001', '01KSEED000ATHLETE000000003', NULL, 'athlete', 'missed', true,
    NOW() - INTERVAL '20 days', NULL, NULL, NULL,
    -8.8275000, 13.2343000, 18, 'mobile', 'seed-01KSEED000ATTEND0000000003'
) ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    location_validated_at = EXCLUDED.location_validated_at,
    confirmed_at = EXCLUDED.confirmed_at,
    confirmed_by_instructor_id = EXCLUDED.confirmed_by_instructor_id,
    updated_at = NOW();

INSERT INTO attendance_records (
    id, event_id, athlete_id, instructor_id, role, status, is_self_request,
    pending_marked_at, location_validated_at, confirmed_at, confirmed_by_instructor_id,
    last_validated_latitude, last_validated_longitude, distance_meters, source, client_mutation_id
) VALUES (
    '01KSEED000ATTEND0000000004', '01KSEED000EVENT000000000001', NULL, '01KSEED000INSTRUCTOR000001', 'professor', 'confirmed', true,
    NOW() - INTERVAL '20 days', NOW() - INTERVAL '20 days' + INTERVAL '10 minutes', NOW() - INTERVAL '20 days' + INTERVAL '20 minutes', '01KSEED000INSTRUCTOR000001',
    -8.8275000, 13.2343000, 18, 'mobile', 'seed-01KSEED000ATTEND0000000004'
) ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    location_validated_at = EXCLUDED.location_validated_at,
    confirmed_at = EXCLUDED.confirmed_at,
    confirmed_by_instructor_id = EXCLUDED.confirmed_by_instructor_id,
    updated_at = NOW();

INSERT INTO attendance_records (
    id, event_id, athlete_id, instructor_id, role, status, is_self_request,
    pending_marked_at, location_validated_at, confirmed_at, confirmed_by_instructor_id,
    last_validated_latitude, last_validated_longitude, distance_meters, source, client_mutation_id
) VALUES (
    '01KSEED000ATTEND0000000005', '01KSEED000EVENT000000000002', '01KSEED000ATHLETE000000001', NULL, 'athlete', 'location_validated', true,
    NOW() - INTERVAL '20 days', NOW() - INTERVAL '20 days' + INTERVAL '10 minutes', NULL, NULL,
    -8.8275000, 13.2343000, 18, 'mobile', 'seed-01KSEED000ATTEND0000000005'
) ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    location_validated_at = EXCLUDED.location_validated_at,
    confirmed_at = EXCLUDED.confirmed_at,
    confirmed_by_instructor_id = EXCLUDED.confirmed_by_instructor_id,
    updated_at = NOW();

INSERT INTO attendance_records (
    id, event_id, athlete_id, instructor_id, role, status, is_self_request,
    pending_marked_at, location_validated_at, confirmed_at, confirmed_by_instructor_id,
    last_validated_latitude, last_validated_longitude, distance_meters, source, client_mutation_id
) VALUES (
    '01KSEED000ATTEND0000000006', '01KSEED000EVENT000000000002', '01KSEED000ATHLETE000000004', NULL, 'athlete', 'pending', false,
    NOW() - INTERVAL '20 days', NULL, NULL, NULL,
    -8.8275000, 13.2343000, 18, 'web', 'seed-01KSEED000ATTEND0000000006'
) ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    location_validated_at = EXCLUDED.location_validated_at,
    confirmed_at = EXCLUDED.confirmed_at,
    confirmed_by_instructor_id = EXCLUDED.confirmed_by_instructor_id,
    updated_at = NOW();

INSERT INTO attendance_records (
    id, event_id, athlete_id, instructor_id, role, status, is_self_request,
    pending_marked_at, location_validated_at, confirmed_at, confirmed_by_instructor_id,
    last_validated_latitude, last_validated_longitude, distance_meters, source, client_mutation_id
) VALUES (
    '01KSEED000ATTEND0000000007', '01KSEED000EVENT000000000002', NULL, '01KSEED000INSTRUCTOR000001', 'professor', 'missed', false,
    NOW() - INTERVAL '20 days', NULL, NULL, NULL,
    -8.8275000, 13.2343000, 18, 'system', 'seed-01KSEED000ATTEND0000000007'
) ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    location_validated_at = EXCLUDED.location_validated_at,
    confirmed_at = EXCLUDED.confirmed_at,
    confirmed_by_instructor_id = EXCLUDED.confirmed_by_instructor_id,
    updated_at = NOW();

-- Documentos, comunicações e auditoria
INSERT INTO athlete_documents (id, academy_id, athlete_id, doc_type, file_name, file_path, mime_type, file_size)
VALUES
    ('01KSEED000DOCUMENT00000001', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000001', 'national_id', 'bi-joao-pedro.pdf', '/demo/documents/bi-joao-pedro.pdf', 'application/pdf', 302912),
    ('01KSEED000DOCUMENT00000002', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000001', 'payment_proof', 'comprovativo-maio-joao.pdf', '/demo/proofs/atl001-maio-2026.pdf', 'application/pdf', 248192),
    ('01KSEED000DOCUMENT00000003', '01KSEED000ACADEMY000000001', '01KSEED000ATHLETE000000002', 'enrollment_proof', 'ficha-marta.pdf', '/demo/documents/ficha-marta.pdf', 'application/pdf', 189210)
ON CONFLICT (id) DO NOTHING;

INSERT INTO communications (id, academy_id, title, summary, body, channel, audience_type, status, scheduled_at, sent_at, created_by)
VALUES
    ('01KSEED000COMM000000000001', '01KSEED000ACADEMY000000001', 'Treino especial de sábado', 'Treino aberto para todas as faixas.', 'No sábado teremos treino especial na Sede Maianga às 08h00.', 'in_app', 'all', 'sent', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days', '01KSEED000USER000000000002'),
    ('01KSEED000COMM000000000002', '01KSEED000ACADEMY000000001', 'Mensalidades de Maio', 'Lembrete de pagamento até dia 10.', 'A mensalidade vence no dia 10. Após essa data há multa semanal.', 'email', 'membership_status', 'scheduled', NOW() + INTERVAL '1 day', NULL, '01KSEED000USER000000000002')
ON CONFLICT (id) DO UPDATE SET
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body = EXCLUDED.body,
    status = EXCLUDED.status,
    updated_at = NOW();

INSERT INTO communication_recipients (id, communication_id, athlete_id, user_id, status, sent_at, read_at)
VALUES
    ('01KSEED000COMMRCP000000001', '01KSEED000COMM000000000001', '01KSEED000ATHLETE000000001', '01KSEED000USER000000000006', 'read', NOW() - INTERVAL '2 days', NOW() - INTERVAL '1 day'),
    ('01KSEED000COMMRCP000000002', '01KSEED000COMM000000000001', '01KSEED000ATHLETE000000002', '01KSEED000USER000000000007', 'sent', NOW() - INTERVAL '2 days', NULL)
ON CONFLICT (id) DO NOTHING;

INSERT INTO content_pages (id, academy_id, key, title, body, is_published, updated_by)
VALUES
    ('01KSEED000CONTENT000000001', '01KSEED000ACADEMY000000001', 'help', 'Ajuda da Academia', 'Contacte a recepção ou fale com o professor responsável durante o horário de funcionamento.', TRUE, '01KSEED000USER000000000002'),
    ('01KSEED000CONTENT000000002', '01KSEED000ACADEMY000000001', 'terms', 'Termos de Participação', 'O aluno deve respeitar horários, higiene do kimono e regras de presença por GPS.', TRUE, '01KSEED000USER000000000002')
ON CONFLICT (academy_id, key) DO UPDATE SET
    title = EXCLUDED.title,
    body = EXCLUDED.body,
    is_published = EXCLUDED.is_published,
    updated_at = NOW();

INSERT INTO audit_logs (id, academy_id, actor_user_id, action, entity_type, entity_id, metadata)
VALUES
    ('01KSEED000AUDIT00000000001', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000002', 'seed.created', 'academy', '01KSEED000ACADEMY000000001', '{"source":"seed_demo"}'::jsonb),
    ('01KSEED000AUDIT00000000002', '01KSEED000ACADEMY000000001', '01KSEED000USER000000000002', 'payment.registered', 'payment', '01KSEED000PAYMENT000000001', '{"amount":28000,"currency":"AOA"}'::jsonb)
ON CONFLICT (id) DO NOTHING;

INSERT INTO sync_changes (academy_id, domain, entity_type, entity_id, operation, changed_at, payload)
VALUES
    ('01KSEED000ACADEMY000000001', 'athlete', 'athlete', '01KSEED000ATHLETE000000001', 'created', NOW() - INTERVAL '20 days', '{"seed":true}'::jsonb),
    ('01KSEED000ACADEMY000000001', 'agenda', 'agenda_event', '01KSEED000EVENT000000003', 'created', NOW() - INTERVAL '1 day', '{"seed":true}'::jsonb),
    ('01KSEED000ACADEMY000000001', 'membership', 'membership_charge', '01KSEED000CHARGEMONTH000001', 'updated', NOW() - INTERVAL '2 days', '{"status":"paid"}'::jsonb);

COMMIT;

-- =============================================================
-- Credenciais
-- =============================================================
-- Superadmin:      superadmin@cladflow.ao    / Cladflow123!
-- Web master:      master@gfteam.ao           / Cladflow123!
-- Web staff:       staff@gfteam.ao            / Cladflow123!
-- App professor:   carlos.mendes@gfteam.ao    / Cladflow123!
-- App professor:   ana.costa@gfteam.ao        / Cladflow123!
-- App atleta:      joao.pedro@example.ao      / Cladflow123!
-- App atleta:      marta.silva@example.ao     / Cladflow123!
-- Convite atleta:  convite.atleta@example.ao  / pendente
-- Convite prof.:   convite.professor@example.ao / pendente
-- =============================================================
