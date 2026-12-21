# Database HRIS

59 tabel baru + tabel bawaan starter (`users` diperluas, `sessions`, cache, queue). Migration ada di `database/migrations/` (urut dependensi FK, terdaftar di `migrations.All`). `docs/schema.sql` adalah DDL referensi PostgreSQL yang dibuat dari spesifikasi yang sama, ditambah lapisan constraint/trigger yang tidak bisa diekspresikan schema builder.

## Urutan migration

1. Starter: users (+`is_active`, `must_change_password`, `password_changed_at`, `last_login_at`), sessions, cache, jobs
2. `password_reset_tokens`
3. Organisasi: companies, branches, departments, positions, employment_types
4. RBAC: roles, permissions, role_permissions, user_roles
5. Karyawan: employees, department_managers, employee_histories, bank_accounts, emergency_contacts, documents, addresses
6. Approval (sebelum attendance/leave karena tabel lain merujuknya)
7. Shift, jadwal, kehadiran
8. Cuti, lembur
9. Payroll (100043–100052) dan Performance (100053–100056): sesuai PRD §12 bukan MVP. Tidak ada tabel di luar keduanya yang bergantung pada mereka, jadi migration-nya bisa dikomentari dari `migrations.All` sampai kebutuhan payroll (PRD §15 poin 5) jelas.
10. Notifikasi, audit

## Penyimpangan dan tambahan terhadap PRD §6.2

| Perubahan | Alasan |
|---|---|
| **+`department_managers`** | Departemen ↔ employees saling merujuk (employees punya `department_id`). Penugasan manager dipisah, sekaligus memberi histori efektif per tanggal dan mendukung manager pengganti (`is_acting`). |
| **+`approval_assignments`** | "Dynamic approver resolution" menghasilkan approver konkret saat step aktif. Disimpan sebagai snapshot agar perubahan organisasi tidak mengubah siapa yang berhak, dan agar pending approval dashboard cukup satu query. |
| `roles` tanpa `company_id` | Enam role PRD bersifat global; kustomisasi role per perusahaan bisa ditambahkan nanti. |
| `departments.manager` tidak ada kolomnya | Lihat `department_managers`. |
| Kolom `request_id`, `period_id`, `balance_id`, `structure_id`, `component_id`, `review_id`, `criteria_id` | Nama index/constraint otomatis (`tabel_kolom_..._unique`) harus ≤ 63 karakter di PostgreSQL. |

## Prinsip PRD yang diterapkan

- **PK `BIGINT` identity**, FK bertipe sama, **uang `NUMERIC`**, FK default `NO ACTION` (data HR tidak ikut terhapus). `ON DELETE CASCADE` hanya untuk baris anak murni (role_permissions, shift_breaks, leave_request_days, payroll_item_details, notifications, dst).
- **Soft delete** hanya `employee_documents.deleted_at`. Karyawan tidak dihapus, melainkan `employment_status` + `termination_*`.
- **Efektif-tanggal**: `employee_histories` (jabatan/departemen/status/manager), `employee_salary_histories`, `overtime_rates`, `leave_policies`, `approval_workflows`, `department_managers`. `employees` menyimpan *snapshot kondisi saat ini* (denormalisasi untuk query cepat) yang harus diperbarui dalam transaksi yang sama dengan insert histori.
- **Attendance mentah vs hasil**: `attendance_events` (tidak pernah diubah) → `attendance_sessions` (banyak per hari: `unique(employee_id, work_date, sequence)`) → `attendance_daily_summaries` (`version` untuk hitung ulang). `work_date` terpisah dari `clock_in_at` sehingga shift lewat tengah malam tetap jatuh ke tanggal kerja yang benar. Koreksi membuat event baru (`source = correction`, `correction_id`) dan tidak menimpa event asli.
- **Ledger cuti**: `leave_balance_transactions` (bertanda, ada `balance_after`); `leave_balances.balance/reserved` hanyalah cache.
- **Payroll**: snapshot (`config_snapshot`, `employee_snapshot`, `salary_snapshot`, `component_code/name` di detail), revisi lewat `payroll_adjustments`/`payroll_revisions` dan `supersedes_run_id`.

## Mekanisme konkurensi dan idempotensi (tanpa partial index)

Schema builder tidak mendukung partial unique index, jadi dipakai pola kolom nullable di dalam unique:

| Risiko (PRD §6.3 / §10.3) | Mekanisme |
|---|---|
| Dua clock-in bersamaan | `attendance_sessions.open_slot` = 1 saat sesi terbuka, `NULL` saat tertutup; `unique(employee_id, open_slot)` mengizinkan maksimal satu sesi terbuka. `attendance_events.idempotency_key` + `unique(employee_id, idempotency_key)` untuk retry klien. |
| Approval diproses dua kali | `approval_actions.unique(assignment_id)`; `approval_assignments.unique(request_id, step_id, approver_user_id)`; `approval_requests.row_version` untuk optimistic lock. |
| Saldo cuti dipakai dua pengajuan | `leave_balances.version` (optimistic lock) atau `SELECT ... FOR UPDATE` pada baris saldo di dalam transaksi; `leave_balance_transactions.idempotency_key` unik untuk accrual/job yang di-retry. |
| Payroll dipublikasikan dua kali | `payroll_runs.published_slot` = 1 untuk run terbit yang berlaku; `unique(period_id, run_type, scope, published_slot)`. Run revisi berikutnya memakai `run_number` baru dan melepas slot run lama. `idempotency_key` unik untuk retry job. |
| Nomor karyawan ganda | `unique(company_id, employee_number)` |
| Shift bertabrakan | Tidak bisa dijaga schema builder (butuh exclusion constraint). Divalidasi di aplikasi dalam transaksi; constraint opsional ada di `schema.sql` bila kebijakan perusahaan melarang tumpang tindih. |

## Nilai enumerasi yang diusulkan

Disimpan sebagai `VARCHAR`; nilainya didefinisikan di `schema.sql` (bagian *Enumerated values*) dan sebaiknya dijadikan konstanta di model/package domain. Ini usulan saya, PRD tidak menetapkannya.

## Multi-company

`company_id` ada di entitas master dan transaksi level perusahaan; tabel anak (mis. `leave_request_days`) mewarisi lewat induknya. Seperti PRD §7, kolom saja tidak cukup: setiap query, job, file storage, dan ekspor tetap harus memfilter tenant.

## ERD

### Organisasi, akses, dan karyawan

```mermaid
erDiagram
    branches |o--o{ departments : branch_id
    branches |o--o{ employee_histories : branch_id
    branches |o--o{ employees : branch_id
    branches |o--o{ user_roles : branch_id
    companies |o--o{ user_roles : company_id
    companies ||--o{ branches : company_id
    companies ||--o{ departments : company_id
    companies ||--o{ employees : company_id
    companies ||--o{ employment_types : company_id
    companies ||--o{ positions : company_id
    departments |o--o{ departments : parent_id
    departments |o--o{ employee_histories : department_id
    departments |o--o{ employees : department_id
    departments |o--o{ positions : department_id
    departments |o--o{ user_roles : department_id
    departments ||--o{ department_managers : department_id
    employees |o--o{ employee_histories : manager_id
    employees |o--o{ employees : manager_id
    employees ||--o{ department_managers : employee_id
    employees ||--o{ employee_addresses : employee_id
    employees ||--o{ employee_bank_accounts : employee_id
    employees ||--o{ employee_documents : employee_id
    employees ||--o{ employee_emergency_contacts : employee_id
    employees ||--o{ employee_histories : employee_id
    employment_types |o--o{ employee_histories : employment_type_id
    employment_types |o--o{ employees : employment_type_id
    permissions ||--o{ role_permissions : permission_id
    positions |o--o{ employee_histories : position_id
    positions |o--o{ employees : position_id
    roles ||--o{ role_permissions : role_id
    roles ||--o{ user_roles : role_id
    users |o--o{ employees : user_id
    users ||--o{ user_roles : user_id
```

### Approval

```mermaid
erDiagram
    approval_assignments ||--o{ approval_actions : assignment_id
    approval_delegations |o--o{ approval_actions : delegation_id
    approval_requests ||--o{ approval_actions : request_id
    approval_requests ||--o{ approval_assignments : request_id
    approval_workflow_steps ||--o{ approval_actions : step_id
    approval_workflow_steps ||--o{ approval_assignments : step_id
    approval_workflows ||--o{ approval_requests : workflow_id
    approval_workflows ||--o{ approval_workflow_steps : workflow_id
    companies ||--o{ approval_delegations : company_id
    companies ||--o{ approval_requests : company_id
    companies ||--o{ approval_workflows : company_id
    employees ||--o{ approval_requests : requester_employee_id
    positions |o--o{ approval_workflow_steps : approver_position_id
    roles |o--o{ approval_workflow_steps : approver_role_id
    users |o--o{ approval_actions : on_behalf_of_user_id
    users |o--o{ approval_workflow_steps : approver_user_id
    users ||--o{ approval_assignments : approver_user_id
    users ||--o{ approval_delegations : delegate_user_id
    users ||--o{ approval_delegations : delegator_user_id
```

### Jadwal dan kehadiran

```mermaid
erDiagram
    approval_requests |o--o{ attendance_corrections : approval_request_id
    attendance_corrections |o--o{ attendance_events : correction_id
    attendance_devices |o--o{ attendance_events : device_id
    attendance_events |o--o{ attendance_sessions : clock_in_event_id
    attendance_events |o--o{ attendance_sessions : clock_out_event_id
    branches |o--o{ attendance_devices : branch_id
    branches |o--o{ holidays : branch_id
    companies ||--o{ attendance_devices : company_id
    companies ||--o{ holidays : company_id
    companies ||--o{ shifts : company_id
    employee_shift_assignments |o--o{ work_schedule_days : assignment_id
    employees ||--o{ attendance_corrections : employee_id
    employees ||--o{ attendance_daily_summaries : employee_id
    employees ||--o{ attendance_events : employee_id
    employees ||--o{ attendance_sessions : employee_id
    employees ||--o{ employee_shift_assignments : employee_id
    employees ||--o{ work_schedule_days : employee_id
    shifts |o--o{ attendance_daily_summaries : shift_id
    shifts |o--o{ attendance_sessions : shift_id
    shifts |o--o{ work_schedule_days : shift_id
    shifts ||--o{ employee_shift_assignments : shift_id
    shifts ||--o{ shift_breaks : shift_id
```

### Cuti dan lembur

```mermaid
erDiagram
    approval_requests |o--o{ leave_requests : approval_request_id
    approval_requests |o--o{ overtime_requests : approval_request_id
    attendance_daily_summaries |o--o{ overtime_records : attendance_summary_id
    companies ||--o{ leave_policies : company_id
    companies ||--o{ leave_types : company_id
    companies ||--o{ overtime_rates : company_id
    employees ||--o{ leave_balance_transactions : employee_id
    employees ||--o{ leave_balances : employee_id
    employees ||--o{ leave_request_days : employee_id
    employees ||--o{ leave_requests : employee_id
    employees ||--o{ overtime_records : employee_id
    employees ||--o{ overtime_requests : employee_id
    employment_types |o--o{ leave_policies : employment_type_id
    leave_balances |o--o{ leave_request_days : leave_balance_id
    leave_balances ||--o{ leave_balance_transactions : balance_id
    leave_requests |o--o{ leave_balance_transactions : leave_request_id
    leave_requests ||--o{ leave_request_days : leave_request_id
    leave_types ||--o{ leave_balances : leave_type_id
    leave_types ||--o{ leave_policies : leave_type_id
    leave_types ||--o{ leave_requests : leave_type_id
    overtime_requests |o--o{ overtime_records : overtime_request_id
```

### Payroll

```mermaid
erDiagram
    approval_requests |o--o{ payroll_adjustments : approval_request_id
    approval_requests |o--o{ payroll_revisions : approval_request_id
    approval_requests |o--o{ payroll_runs : approval_request_id
    companies ||--o{ payroll_adjustments : company_id
    companies ||--o{ payroll_periods : company_id
    companies ||--o{ payroll_runs : company_id
    companies ||--o{ salary_components : company_id
    companies ||--o{ salary_structures : company_id
    employees ||--o{ employee_salary_histories : employee_id
    employees ||--o{ payroll_adjustments : employee_id
    employees ||--o{ payroll_items : employee_id
    payroll_items |o--o{ payroll_adjustments : original_item_id
    payroll_items ||--o{ payroll_item_details : payroll_item_id
    payroll_periods ||--o{ payroll_adjustments : payroll_period_id
    payroll_periods ||--o{ payroll_runs : period_id
    payroll_runs |o--o{ payroll_adjustments : payroll_run_id
    payroll_runs |o--o{ payroll_runs : supersedes_run_id
    payroll_runs ||--o{ payroll_items : payroll_run_id
    payroll_runs ||--o{ payroll_revisions : payroll_run_id
    payroll_runs ||--o{ payroll_revisions : previous_run_id
    salary_components |o--o{ payroll_adjustments : salary_component_id
    salary_components |o--o{ payroll_item_details : salary_component_id
    salary_components ||--o{ salary_structure_components : component_id
    salary_structures |o--o{ employee_salary_histories : salary_structure_id
    salary_structures ||--o{ salary_structure_components : structure_id
```

### Kinerja, notifikasi, audit

```mermaid
erDiagram
    companies |o--o{ audit_logs : company_id
    companies ||--o{ performance_criteria : company_id
    companies ||--o{ performance_periods : company_id
    departments |o--o{ performance_criteria : department_id
    employees |o--o{ performance_reviews : reviewer_employee_id
    employees ||--o{ performance_reviews : employee_id
    performance_criteria ||--o{ performance_review_details : criteria_id
    performance_periods |o--o{ performance_criteria : performance_period_id
    performance_periods ||--o{ performance_reviews : performance_period_id
    performance_reviews ||--o{ performance_review_details : review_id
    positions |o--o{ performance_criteria : position_id
    users |o--o{ audit_logs : user_id
    users ||--o{ notification_preferences : user_id
    users ||--o{ notifications : user_id
```
