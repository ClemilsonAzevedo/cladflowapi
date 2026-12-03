//go:build ignore

package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argon2Time    uint32 = 3
	argon2Memory  uint32 = 64 * 1024
	argon2Threads uint8  = 4
	argon2KeyLen  uint32 = 32
	argon2SaltLen        = 16

	demoPassword = "Cladflow123!"
	academyID    = "01KSEED000ACADEMY000000001"
)

func hashPassword(password string) (string, error) {
	salt := make([]byte, argon2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, argon2Time, argon2Memory, argon2Threads, argon2KeyLen)
	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argon2Memory, argon2Time, argon2Threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

func q(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func nullable(value string) string {
	if value == "" {
		return "NULL"
	}
	return q(value)
}

func main() {
	passwordHash, err := hashPassword(demoPassword)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro ao gerar hash:", err)
		os.Exit(1)
	}

	var b strings.Builder
	w := func(format string, args ...any) {
		fmt.Fprintf(&b, format, args...)
	}

	w(`-- =============================================================
-- SEED DEMO COMPLETO
-- Ambiente: desenvolvimento/local
-- Senha de todos os utilizadores ativos: %s
-- =============================================================

BEGIN;

`, demoPassword)

	w(`INSERT INTO academies (
    id, name, legal_name, slug, description, email, phone, timezone, status,
    address, city, province, country, latitude, longitude, address_details, opening_hours
) VALUES (
    %s, 'GFTeam Luanda', 'GFTeam Luanda - Academia de Jiu-Jitsu Lda',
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

`, q(academyID))

	locations := []struct {
		id, name, kind, address, city, province, description string
		lat, lng                                             string
		radius                                               int
		active                                               bool
	}{
		{"01KSEED000LOCATION000000001", "Sede Maianga", "academy", "Rua Rei Katyavala, Maianga", "Luanda", "Luanda", "Unidade principal com tatame oficial e recepção.", "-8.8275100", "13.2343200", 120, true},
		{"01KSEED000LOCATION000000002", "Unidade Talatona", "academy", "Avenida Samora Machel, Talatona", "Luanda", "Luanda", "Unidade de apoio para turmas noturnas.", "-8.9188200", "13.1835400", 150, true},
		{"01KSEED000LOCATION000000003", "Treino Praia do Bispo", "external", "Praia do Bispo", "Luanda", "Luanda", "Ponto externo usado para treinos funcionais e eventos.", "-8.8172000", "13.2269000", 250, true},
	}
	w("-- Unidades\n")
	for _, l := range locations {
		w(`INSERT INTO locations (
    id, academy_id, name, type, address, city, province, country,
    latitude, longitude, attendance_radius_meters, description, is_active, address_details
) VALUES (%s, %s, %s, %s, %s, %s, %s, 'AO', %s, %s, %d, %s, %t, '{"seed":true}'::jsonb)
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

`, q(l.id), q(academyID), q(l.name), q(l.kind), q(l.address), q(l.city), q(l.province), l.lat, l.lng, l.radius, q(l.description), l.active)
	}

	users := []struct {
		id, name, email, status, platformRole string
	}{
		{"01KSEED000USER000000000000", "Super Administrador", "superadmin@cladflow.ao", "active", "superadmin"},
		{"01KSEED000USER000000000001", "Mestre Administrador", "master@gfteam.ao", "active", "user"},
		{"01KSEED000USER000000000002", "Gerente Operacional", "staff@gfteam.ao", "active", "user"},
		{"01KSEED000USER000000000003", "Professor Carlos Mendes", "carlos.mendes@gfteam.ao", "active", "user"},
		{"01KSEED000USER000000000004", "Professora Ana Costa", "ana.costa@gfteam.ao", "active", "user"},
		{"01KSEED000USER000000000005", "Professor Bruno Matias", "bruno.matias@gfteam.ao", "active", "user"},
		{"01KSEED000USER000000000006", "João Pedro", "joao.pedro@example.ao", "active", "user"},
		{"01KSEED000USER000000000007", "Marta Silva", "marta.silva@example.ao", "active", "user"},
		{"01KSEED000USER000000000008", "Edson Lopes", "edson.lopes@example.ao", "active", "user"},
		{"01KSEED000USER000000000009", "Beatriz Manuel", "beatriz.manuel@example.ao", "active", "user"},
		{"01KSEED000USER000000000010", "Nuno Ferreira", "nuno.ferreira@example.ao", "active", "user"},
		{"01KSEED000USER000000000011", "Carla Domingos", "carla.domingos@example.ao", "active", "user"},
		{"01KSEED000USER000000000012", "Atleta Convidado", "convite.atleta@example.ao", "invited", "user"},
		{"01KSEED000USER000000000013", "Professor Convidado", "convite.professor@example.ao", "invited", "user"},
	}
	w("-- Utilizadores\n")
	for _, u := range users {
		userHash := passwordHash
		verifiedAt := "NOW()"
		if u.status == "invited" {
			userHash = ""
			verifiedAt = "NULL"
		}
		w(`INSERT INTO users (id, name, email, password_hash, status, platform_role, email_verified_at)
VALUES (%s, %s, %s, %s, %s, %s, %s)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    status = EXCLUDED.status,
    platform_role = EXCLUDED.platform_role,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

`, q(u.id), q(u.name), q(u.email), q(userHash), q(u.status), q(u.platformRole), verifiedAt)
	}

	staff := []struct {
		id, userID, role, name, phone string
	}{
		{"01KSEED000STAFF00000000001", "01KSEED000USER000000000001", "master", "Mestre Administrador", "+244923100101"},
		{"01KSEED000STAFF00000000002", "01KSEED000USER000000000002", "staff", "Gerente Operacional", "+244923100102"},
	}
	w("-- Staff\n")
	for _, s := range staff {
		w(`INSERT INTO academy_staff (id, academy_id, user_id, role, display_name, phone, status)
VALUES (%s, %s, %s, %s, %s, %s, 'active')
ON CONFLICT (id) DO UPDATE SET
    role = EXCLUDED.role,
    display_name = EXCLUDED.display_name,
    phone = EXCLUDED.phone,
    status = EXCLUDED.status,
    updated_at = NOW();

`, q(s.id), q(academyID), q(s.userID), q(s.role), q(s.name), q(s.phone))
	}

	instructors := []struct {
		id, userID, name, phone, birth, nid, address, status, belt string
		degree                                                     int
		locations                                                  []string
	}{
		{"01KSEED000INSTRUCTOR000001", "01KSEED000USER000000000003", "Professor Carlos Mendes", "+244923200201", "1984-04-12", "006548912LA041", "Rua Amílcar Cabral, Ingombota", "active", "preta", 3, []string{"01KSEED000LOCATION000000001", "01KSEED000LOCATION000000002"}},
		{"01KSEED000INSTRUCTOR000002", "01KSEED000USER000000000004", "Professora Ana Costa", "+244923200202", "1990-09-03", "006548913LA042", "Condomínio Atlântico, Talatona", "active", "marrom", 2, []string{"01KSEED000LOCATION000000002"}},
		{"01KSEED000INSTRUCTOR000003", "01KSEED000USER000000000005", "Professor Bruno Matias", "+244923200203", "1988-11-21", "006548914LA043", "Bairro Azul, Luanda", "traveling", "preta", 1, []string{"01KSEED000LOCATION000000001", "01KSEED000LOCATION000000003"}},
		{"01KSEED000INSTRUCTOR000004", "01KSEED000USER000000000013", "Professor Convidado", "+244923200204", "1992-02-18", "006548915LA044", "Rua dos Coqueiros, Luanda", "inactive", "roxa", 4, []string{"01KSEED000LOCATION000000001"}},
	}
	w("-- Professores\n")
	for _, i := range instructors {
		w(`INSERT INTO instructors (
    id, academy_id, user_id, name, phone, birth_date, national_id_number, address,
    status, belt, degree
) VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %d)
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

`, q(i.id), q(academyID), q(i.userID), q(i.name), q(i.phone), q(i.birth), q(i.nid), q(i.address), q(i.status), q(i.belt), i.degree)
		for _, locationID := range i.locations {
			w("INSERT INTO instructor_locations (instructor_id, location_id) VALUES (%s, %s) ON CONFLICT DO NOTHING;\n", q(i.id), q(locationID))
		}
		w("\n")
	}

	plans := []struct {
		id, name string
		amount   int
		active   bool
	}{
		{"01KSEED000PLAN000000000001", "Plano Kids 2x por semana", 18000, true},
		{"01KSEED000PLAN000000000002", "Plano Adulto Livre", 28000, true},
		{"01KSEED000PLAN000000000003", "Plano Competidor", 38000, true},
		{"01KSEED000PLAN000000000004", "Plano Antigo Inativo", 15000, false},
	}
	w("-- Planos\n")
	for _, p := range plans {
		w(`INSERT INTO membership_plans (id, academy_id, name, amount, currency, billing_day, is_active)
VALUES (%s, %s, %s, %d, 'AOA', 10, %t)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    amount = EXCLUDED.amount,
    billing_day = EXCLUDED.billing_day,
    is_active = EXCLUDED.is_active,
    updated_at = NOW();

`, q(p.id), q(academyID), q(p.name), p.amount, p.active)
	}

	athletes := []struct {
		id, userID, locationID, instructorID, code, name, status, belt, birth, joined, email, phone, guardian, nid, address, notes string
		degree, weight, height                                                                                                     int
		planID                                                                                                                     string
	}{
		{"01KSEED000ATHLETE000000001", "01KSEED000USER000000000006", "01KSEED000LOCATION000000001", "01KSEED000INSTRUCTOR000001", "ATL-001", "João Pedro", "active", "branca", "2001-05-14", "2025-01-08", "joao.pedro@example.ao", "+244923300301", "", "005121998LA001", "Rua da Samba, Luanda", "Aluno assíduo em turma noturna.", 2, 78, 176, "01KSEED000PLAN000000000002"},
		{"01KSEED000ATHLETE000000002", "01KSEED000USER000000000007", "01KSEED000LOCATION000000002", "01KSEED000INSTRUCTOR000002", "ATL-002", "Marta Silva", "active", "azul", "1998-08-22", "2024-06-12", "marta.silva@example.ao", "+244923300302", "", "005121998LA002", "Talatona, Luanda", "Preparação para competição interna.", 1, 62, 165, "01KSEED000PLAN000000000003"},
		{"01KSEED000ATHLETE000000003", "01KSEED000USER000000000008", "01KSEED000LOCATION000000001", "01KSEED000INSTRUCTOR000001", "ATL-003", "Edson Lopes", "active", "branca", "2006-12-03", "2025-03-02", "edson.lopes@example.ao", "+244923300303", "Mariana Lopes", "005121998LA003", "Vila Alice, Luanda", "Menor de idade com encarregado informado.", 0, 58, 170, "01KSEED000PLAN000000000001"},
		{"01KSEED000ATHLETE000000004", "01KSEED000USER000000000009", "01KSEED000LOCATION000000002", "01KSEED000INSTRUCTOR000002", "ATL-004", "Beatriz Manuel", "paused", "roxa", "1994-01-19", "2023-09-20", "beatriz.manuel@example.ao", "+244923300304", "", "005121998LA004", "Benfica, Luanda", "Pausada por viagem profissional.", 3, 67, 168, "01KSEED000PLAN000000000002"},
		{"01KSEED000ATHLETE000000005", "01KSEED000USER000000000010", "01KSEED000LOCATION000000001", "01KSEED000INSTRUCTOR000003", "ATL-005", "Nuno Ferreira", "active", "marrom", "1989-07-30", "2022-11-11", "nuno.ferreira@example.ao", "+244923300305", "", "005121998LA005", "Maculusso, Luanda", "Aluno avançado com apoio a turmas iniciantes.", 4, 84, 181, "01KSEED000PLAN000000000003"},
		{"01KSEED000ATHLETE000000006", "01KSEED000USER000000000011", "01KSEED000LOCATION000000001", "01KSEED000INSTRUCTOR000001", "ATL-006", "Carla Domingos", "inactive", "azul", "1999-10-10", "2024-02-05", "carla.domingos@example.ao", "+244923300306", "", "005121998LA006", "Maianga, Luanda", "Inativa por falta de renovação.", 2, 59, 162, "01KSEED000PLAN000000000002"},
		{"01KSEED000ATHLETE000000007", "01KSEED000USER000000000012", "01KSEED000LOCATION000000001", "01KSEED000INSTRUCTOR000001", "ATL-007", "Atleta Convidado", "inactive", "branca", "2002-03-11", "2026-05-01", "convite.atleta@example.ao", "+244923300307", "", "005121998LA007", "Kilamba, Luanda", "Pré-cadastro criado por convite pendente.", 0, 73, 174, "01KSEED000PLAN000000000001"},
	}
	w("-- Atletas\n")
	for _, a := range athletes {
		w(`INSERT INTO athletes (
    id, academy_id, user_id, primary_location_id, responsible_instructor_id, code, name,
    status, badge, belt, degree, birth_date, joined_at, weight_kg, height_cm,
    email, phone, guardian_name, national_id_number, address, notes
) VALUES (%s, %s, %s, %s, %s, %s, %s, %s, 'student', %s, %d, %s, %s, %d, %d, %s, %s, %s, %s, %s, %s)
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

`, q(a.id), q(academyID), q(a.userID), q(a.locationID), q(a.instructorID), q(a.code), q(a.name), q(a.status), q(a.belt), a.degree, q(a.birth), q(a.joined), a.weight, a.height, q(a.email), q(a.phone), nullable(a.guardian), q(a.nid), q(a.address), q(a.notes))
		w("INSERT INTO athlete_instructors (athlete_id, instructor_id, relationship_type) VALUES (%s, %s, 'responsible') ON CONFLICT DO NOTHING;\n\n", q(a.id), q(a.instructorID))
	}

	w("-- Convites pendentes\n")
	w(`INSERT INTO user_invitations (
    id, academy_id, user_id, invited_by_user_id, target_type, target_id, email,
    token_hash, otp_code_hash, status, expires_at, resent_at, resend_count
) VALUES
    ('01KSEED000INVITE0000000001', %s, '01KSEED000USER000000000012', '01KSEED000USER000000000002', 'athlete', '01KSEED000ATHLETE000000007', 'convite.atleta@example.ao', 'seed-token-athlete', 'seed-otp-athlete', 'pending', NOW() + INTERVAL '7 days', NOW() - INTERVAL '1 day', 1),
    ('01KSEED000INVITE0000000002', %s, '01KSEED000USER000000000013', '01KSEED000USER000000000002', 'instructor', '01KSEED000INSTRUCTOR000004', 'convite.professor@example.ao', 'seed-token-instructor', 'seed-otp-instructor', 'pending', NOW() + INTERVAL '7 days', NULL, 0)
ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    expires_at = EXCLUDED.expires_at,
    resent_at = EXCLUDED.resent_at,
    resend_count = EXCLUDED.resend_count,
    updated_at = NOW();

`, q(academyID), q(academyID))

	w("-- Matrículas, cobranças e pagamentos\n")
	for index, a := range athletes[:6] {
		membershipID := fmt.Sprintf("01KSEED000MEMBERSHIP%06d", index+1)
		status := "active"
		if a.status == "paused" {
			status = "paused"
		}
		if a.status == "inactive" {
			status = "cancelled"
		}
		w(`INSERT INTO athlete_memberships (id, academy_id, athlete_id, plan_id, status, started_at, ended_at)
VALUES (%s, %s, %s, %s, %s, %s, %s)
ON CONFLICT (id) DO UPDATE SET
    plan_id = EXCLUDED.plan_id,
    status = EXCLUDED.status,
    started_at = EXCLUDED.started_at,
    ended_at = EXCLUDED.ended_at,
    updated_at = NOW();

`, q(membershipID), q(academyID), q(a.id), q(a.planID), q(status), q(a.joined), nullable(map[bool]string{true: "2026-04-30"}[a.status == "inactive"]))
		enrollmentChargeID := fmt.Sprintf("01KSEED000CHARGEENROLL%06d", index+1)
		monthlyChargeID := fmt.Sprintf("01KSEED000CHARGEMONTH0%06d", index+1)
		nextChargeID := fmt.Sprintf("01KSEED000CHARGENEXT00%06d", index+1)
		w(`INSERT INTO membership_charges (
    id, academy_id, athlete_id, membership_id, charge_type, reference_month, amount, currency, status, due_date, paid_at, description
) VALUES
    (%s, %s, %s, %s, 'enrollment', DATE '2026-05-01', 12000, 'AOA', 'paid', DATE '2026-05-10', NOW() - INTERVAL '20 days', 'Matrícula inicial'),
    (%s, %s, %s, %s, 'monthly', DATE '2026-05-01', 28000, 'AOA', %s, DATE '2026-05-10', %s, 'Mensalidade Maio 2026'),
    (%s, %s, %s, %s, 'monthly', DATE '2026-06-01', 28000, 'AOA', %s, DATE '2026-06-10', %s, 'Mensalidade Junho 2026 adiantada')
ON CONFLICT (athlete_id, reference_month, charge_type) DO UPDATE SET
    amount = EXCLUDED.amount,
    status = EXCLUDED.status,
    due_date = EXCLUDED.due_date,
    paid_at = EXCLUDED.paid_at,
    description = EXCLUDED.description,
    updated_at = NOW();

`, q(enrollmentChargeID), q(academyID), q(a.id), q(membershipID),
			q(monthlyChargeID), q(academyID), q(a.id), q(membershipID), q([]string{"paid", "paid", "overdue", "due_soon", "paid", "cancelled"}[index]), []string{"NOW() - INTERVAL '2 days'", "NOW() - INTERVAL '5 days'", "NULL", "NULL", "NOW() - INTERVAL '1 day'", "NULL"}[index],
			q(nextChargeID), q(academyID), q(a.id), q(membershipID), q([]string{"due_soon", "paid", "due_soon", "due_soon", "due_soon", "cancelled"}[index]), []string{"NULL", "NOW() - INTERVAL '1 day'", "NULL", "NULL", "NULL", "NULL"}[index])
		if index == 0 || index == 1 || index == 4 {
			w(`INSERT INTO payments (
    id, academy_id, charge_id, athlete_id, amount, currency, method, reference, status, paid_at,
    proof_file_name, proof_file_path, proof_mime_type, proof_file_size, registered_by
) VALUES (
    %s, %s, %s, %s, 28000, 'AOA', %s, %s, 'paid', NOW() - INTERVAL '%d days',
    %s, %s, 'application/pdf', 248192, '01KSEED000USER000000000002'
) ON CONFLICT (id) DO UPDATE SET
    amount = EXCLUDED.amount,
    method = EXCLUDED.method,
    reference = EXCLUDED.reference,
    status = EXCLUDED.status,
    paid_at = EXCLUDED.paid_at,
    proof_file_name = EXCLUDED.proof_file_name,
    proof_file_path = EXCLUDED.proof_file_path,
    updated_at = NOW();

`, q(fmt.Sprintf("01KSEED000PAYMENT000000%03d", index+1)), q(academyID), q(monthlyChargeID), q(a.id), q([]string{"bank_transfer", "tpa", "cash"}[map[int]int{0: 0, 1: 1, 4: 2}[index]]), q(fmt.Sprintf("PAY-2026-05-%03d", index+1)), index+1, q(fmt.Sprintf("comprovativo-%s.pdf", strings.ToLower(strings.ReplaceAll(a.code, "-", "")))), q(fmt.Sprintf("/demo/proofs/%s-maio-2026.pdf", strings.ToLower(strings.ReplaceAll(a.code, "-", "")))))
		}
	}

	w("-- Graduações\n")
	graduations := []struct {
		id, athleteID, instructorID, awardType, belt, professor, date, notes string
		degree                                                               int
	}{
		{"01KSEED000GRAD000000000001", "01KSEED000ATHLETE000000001", "01KSEED000INSTRUCTOR000001", "grau", "branca", "Professor Carlos Mendes", "2026-03-15", "Evolução consistente em defesa pessoal.", 2},
		{"01KSEED000GRAD000000000002", "01KSEED000ATHLETE000000002", "01KSEED000INSTRUCTOR000002", "faixa", "azul", "Professora Ana Costa", "2025-12-20", "Promoção em exame técnico.", 1},
		{"01KSEED000GRAD000000000003", "01KSEED000ATHLETE000000005", "01KSEED000INSTRUCTOR000003", "grau", "marrom", "Professor Bruno Matias", "2026-01-27", "Aprovado em avaliação competitiva.", 4},
	}
	for _, g := range graduations {
		w(`INSERT INTO graduation_records (
    id, academy_id, athlete_id, awarded_by_instructor_id, award_type, belt, degree,
    professor_name_snapshot, academy_name_snapshot, awarded_at, notes
) VALUES (%s, %s, %s, %s, %s, %s, %d, %s, 'GFTeam Luanda', %s, %s)
ON CONFLICT (id) DO UPDATE SET
    belt = EXCLUDED.belt,
    degree = EXCLUDED.degree,
    awarded_at = EXCLUDED.awarded_at,
    notes = EXCLUDED.notes,
    updated_at = NOW();

`, q(g.id), q(academyID), q(g.athleteID), q(g.instructorID), q(g.awardType), q(g.belt), g.degree, q(g.professor), q(g.date), q(g.notes))
	}

	w("-- Agenda e presenças\n")
	events := []struct {
		id, locationID, instructorID, kind, status, title, starts, ends, trainingType, level string
		capacity                                                                             int
	}{
		{"01KSEED000EVENT000000000001", "01KSEED000LOCATION000000001", "01KSEED000INSTRUCTOR000001", "training", "finalized", "Jiu-Jitsu Adulto No-Gi", "NOW() - INTERVAL '20 days'", "NOW() - INTERVAL '20 days' + INTERVAL '90 minutes'", "No-Gi", "intermediário", 28},
		{"01KSEED000EVENT000000000002", "01KSEED000LOCATION000000001", "01KSEED000INSTRUCTOR000001", "training", "finalized", "Fundamentos Manhã", "NOW() - INTERVAL '7 days'", "NOW() - INTERVAL '7 days' + INTERVAL '75 minutes'", "Gi", "iniciante", 24},
		{"01KSEED000EVENT000000000003", "01KSEED000LOCATION000000002", "01KSEED000INSTRUCTOR000002", "training", "open_for_check_in", "Treino Livre Talatona", "NOW() + INTERVAL '2 hours'", "NOW() + INTERVAL '3 hours 30 minutes'", "Gi", "todos", 30},
		{"01KSEED000EVENT000000000004", "01KSEED000LOCATION000000001", "01KSEED000INSTRUCTOR000001", "training", "scheduled", "Kids Jiu-Jitsu", "NOW() + INTERVAL '1 day'", "NOW() + INTERVAL '1 day 1 hour'", "Kids", "iniciante", 18},
		{"01KSEED000EVENT000000000005", "01KSEED000LOCATION000000003", "01KSEED000INSTRUCTOR000003", "seminar", "scheduled", "Seminário de Defesa Pessoal", "NOW() + INTERVAL '5 days'", "NOW() + INTERVAL '5 days 3 hours'", "", "", 60},
		{"01KSEED000EVENT000000000006", "01KSEED000LOCATION000000002", "01KSEED000INSTRUCTOR000002", "graduation_exam", "scheduled", "Exame de Graduação Azul", "NOW() + INTERVAL '12 days'", "NOW() + INTERVAL '12 days 2 hours'", "", "", 40},
		{"01KSEED000EVENT000000000007", "01KSEED000LOCATION000000001", "01KSEED000INSTRUCTOR000001", "block", "scheduled", "Manutenção do Tatame", "NOW() + INTERVAL '8 days'", "NOW() + INTERVAL '8 days 4 hours'", "", "", 1},
	}
	for _, e := range events {
		w(`INSERT INTO agenda_events (
    id, academy_id, location_id, responsible_instructor_id, type, status, title, description,
    category, category_accent, starts_at, ends_at, capacity, training_type, training_level,
    recurrence_label, published_at, finalized_at, created_by, updated_by
) VALUES (
    %s, %s, %s, %s, %s, %s, %s, 'Evento gerado pelo seed demo completo.',
    %s, 'primary', %s, %s, %d, %s, %s,
    'Semanal', NOW() - INTERVAL '10 days', %s, '01KSEED000USER000000000002', '01KSEED000USER000000000002'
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

`, q(e.id), q(academyID), q(e.locationID), q(e.instructorID), q(e.kind), q(e.status), q(e.title), q(e.kind), e.starts, e.ends, e.capacity, nullable(e.trainingType), nullable(e.level), map[bool]string{true: "NOW() - INTERVAL '6 days'", false: "NULL"}[e.status == "finalized"])
	}

	participantID := 1
	for _, eventID := range []string{"01KSEED000EVENT000000000001", "01KSEED000EVENT000000000002", "01KSEED000EVENT000000000003", "01KSEED000EVENT000000000004"} {
		for _, a := range athletes[:5] {
			w(`INSERT INTO agenda_event_participants (id, event_id, athlete_id, role, eligibility_status)
VALUES (%s, %s, %s, 'athlete', 'enrolled')
ON CONFLICT (id) DO NOTHING;
`, q(fmt.Sprintf("01KSEED000PARTICIPANT%06d", participantID)), q(eventID), q(a.id))
			participantID++
		}
	}
	for _, e := range events[:6] {
		w(`INSERT INTO agenda_event_participants (id, event_id, instructor_id, role, is_responsible_professor, eligibility_status)
VALUES (%s, %s, %s, 'professor', TRUE, 'enrolled')
ON CONFLICT (id) DO NOTHING;
`, q(fmt.Sprintf("01KSEED000PARTICIPANT%06d", participantID)), q(e.id), q(e.instructorID))
		participantID++
	}

	attendance := []struct {
		id, eventID, athleteID, instructorID, role, status, source, confirmedBy string
		self                                                                    bool
	}{
		{"01KSEED000ATTEND0000000001", "01KSEED000EVENT000000000001", "01KSEED000ATHLETE000000001", "", "athlete", "confirmed", "mobile", "01KSEED000INSTRUCTOR000001", true},
		{"01KSEED000ATTEND0000000002", "01KSEED000EVENT000000000001", "01KSEED000ATHLETE000000002", "", "athlete", "confirmed", "mobile", "01KSEED000INSTRUCTOR000001", true},
		{"01KSEED000ATTEND0000000003", "01KSEED000EVENT000000000001", "01KSEED000ATHLETE000000003", "", "athlete", "missed", "mobile", "", true},
		{"01KSEED000ATTEND0000000004", "01KSEED000EVENT000000000001", "", "01KSEED000INSTRUCTOR000001", "professor", "confirmed", "mobile", "01KSEED000INSTRUCTOR000001", true},
		{"01KSEED000ATTEND0000000005", "01KSEED000EVENT000000000002", "01KSEED000ATHLETE000000001", "", "athlete", "location_validated", "mobile", "", true},
		{"01KSEED000ATTEND0000000006", "01KSEED000EVENT000000000002", "01KSEED000ATHLETE000000004", "", "athlete", "pending", "web", "", false},
		{"01KSEED000ATTEND0000000007", "01KSEED000EVENT000000000002", "", "01KSEED000INSTRUCTOR000001", "professor", "missed", "system", "", false},
	}
	for _, ar := range attendance {
		w(`INSERT INTO attendance_records (
    id, event_id, athlete_id, instructor_id, role, status, is_self_request,
    pending_marked_at, location_validated_at, confirmed_at, confirmed_by_instructor_id,
    last_validated_latitude, last_validated_longitude, distance_meters, source, client_mutation_id
) VALUES (
    %s, %s, %s, %s, %s, %s, %t,
    NOW() - INTERVAL '20 days', %s, %s, %s,
    -8.8275000, 13.2343000, 18, %s, %s
) ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    location_validated_at = EXCLUDED.location_validated_at,
    confirmed_at = EXCLUDED.confirmed_at,
    confirmed_by_instructor_id = EXCLUDED.confirmed_by_instructor_id,
    updated_at = NOW();

`, q(ar.id), q(ar.eventID), nullable(ar.athleteID), nullable(ar.instructorID), q(ar.role), q(ar.status), ar.self, map[bool]string{true: "NOW() - INTERVAL '20 days' + INTERVAL '10 minutes'", false: "NULL"}[ar.status == "location_validated" || ar.status == "confirmed"], map[bool]string{true: "NOW() - INTERVAL '20 days' + INTERVAL '20 minutes'", false: "NULL"}[ar.status == "confirmed"], nullable(ar.confirmedBy), q(ar.source), q("seed-"+ar.id))
	}

	w("-- Documentos, comunicações e auditoria\n")
	w(`INSERT INTO athlete_documents (id, academy_id, athlete_id, doc_type, file_name, file_path, mime_type, file_size)
VALUES
    ('01KSEED000DOCUMENT00000001', %s, '01KSEED000ATHLETE000000001', 'national_id', 'bi-joao-pedro.pdf', '/demo/documents/bi-joao-pedro.pdf', 'application/pdf', 302912),
    ('01KSEED000DOCUMENT00000002', %s, '01KSEED000ATHLETE000000001', 'payment_proof', 'comprovativo-maio-joao.pdf', '/demo/proofs/atl001-maio-2026.pdf', 'application/pdf', 248192),
    ('01KSEED000DOCUMENT00000003', %s, '01KSEED000ATHLETE000000002', 'enrollment_proof', 'ficha-marta.pdf', '/demo/documents/ficha-marta.pdf', 'application/pdf', 189210)
ON CONFLICT (id) DO NOTHING;

INSERT INTO communications (id, academy_id, title, summary, body, channel, audience_type, status, scheduled_at, sent_at, created_by)
VALUES
    ('01KSEED000COMM000000000001', %s, 'Treino especial de sábado', 'Treino aberto para todas as faixas.', 'No sábado teremos treino especial na Sede Maianga às 08h00.', 'in_app', 'all', 'sent', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days', '01KSEED000USER000000000002'),
    ('01KSEED000COMM000000000002', %s, 'Mensalidades de Maio', 'Lembrete de pagamento até dia 10.', 'A mensalidade vence no dia 10. Após essa data há multa semanal.', 'email', 'membership_status', 'scheduled', NOW() + INTERVAL '1 day', NULL, '01KSEED000USER000000000002')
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
    ('01KSEED000CONTENT000000001', %s, 'help', 'Ajuda da Academia', 'Contacte a recepção ou fale com o professor responsável durante o horário de funcionamento.', TRUE, '01KSEED000USER000000000002'),
    ('01KSEED000CONTENT000000002', %s, 'terms', 'Termos de Participação', 'O aluno deve respeitar horários, higiene do kimono e regras de presença por GPS.', TRUE, '01KSEED000USER000000000002')
ON CONFLICT (academy_id, key) DO UPDATE SET
    title = EXCLUDED.title,
    body = EXCLUDED.body,
    is_published = EXCLUDED.is_published,
    updated_at = NOW();

INSERT INTO audit_logs (id, academy_id, actor_user_id, action, entity_type, entity_id, metadata)
VALUES
    ('01KSEED000AUDIT00000000001', %s, '01KSEED000USER000000000002', 'seed.created', 'academy', %s, '{"source":"seed_demo"}'::jsonb),
    ('01KSEED000AUDIT00000000002', %s, '01KSEED000USER000000000002', 'payment.registered', 'payment', '01KSEED000PAYMENT000000001', '{"amount":28000,"currency":"AOA"}'::jsonb)
ON CONFLICT (id) DO NOTHING;

INSERT INTO sync_changes (academy_id, domain, entity_type, entity_id, operation, changed_at, payload)
VALUES
    (%s, 'athlete', 'athlete', '01KSEED000ATHLETE000000001', 'created', NOW() - INTERVAL '20 days', '{"seed":true}'::jsonb),
    (%s, 'agenda', 'agenda_event', '01KSEED000EVENT000000003', 'created', NOW() - INTERVAL '1 day', '{"seed":true}'::jsonb),
    (%s, 'membership', 'membership_charge', '01KSEED000CHARGEMONTH000001', 'updated', NOW() - INTERVAL '2 days', '{"status":"paid"}'::jsonb);

`, q(academyID), q(academyID), q(academyID), q(academyID), q(academyID), q(academyID), q(academyID), q(academyID), q(academyID), q(academyID), q(academyID), q(academyID), q(academyID))

	w(`COMMIT;

-- =============================================================
-- Credenciais
-- =============================================================
-- Superadmin:      superadmin@cladflow.ao    / %s
-- Web master:      master@gfteam.ao           / %s
-- Web staff:       staff@gfteam.ao            / %s
-- App professor:   carlos.mendes@gfteam.ao    / %s
-- App professor:   ana.costa@gfteam.ao        / %s
-- App atleta:      joao.pedro@example.ao      / %s
-- App atleta:      marta.silva@example.ao     / %s
-- Convite atleta:  convite.atleta@example.ao  / pendente
-- Convite prof.:   convite.professor@example.ao / pendente
-- =============================================================
`, demoPassword, demoPassword, demoPassword, demoPassword, demoPassword, demoPassword, demoPassword)

	if err := os.WriteFile("scripts/seed_demo.sql", []byte(b.String()), 0644); err != nil {
		fmt.Fprintln(os.Stderr, "erro ao escrever seed_demo.sql:", err)
		os.Exit(1)
	}

	fmt.Println("seed_demo.sql gerado com sucesso!")
	fmt.Println("Execute: psql $DATABASE_URL -f scripts/seed_demo.sql")
}
