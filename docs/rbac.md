# RBAC HRIS

Sumber kebenaran: `support/rbac/` (katalog permission + matriks) → di-seed ke tabel `roles`, `permissions`, `role_permissions` oleh `database/seeders/rbac.go`. Saat runtime, **database** yang menjadi acuan; kode Go hanya bahan seed.

## Model

| Tabel | Peran |
|---|---|
| `roles` | 6 role dari PRD §4. Global (tanpa `company_id`), `code` unik. |
| `permissions` | Katalog `module.action` (86 permission). |
| `role_permissions` | Role → permission + **`data_scope`**. |
| `user_roles` | User → role. Opsional dipersempit via `company_id` / `branch_id` / `department_id`, dan `expires_at` untuk akses sementara. |

Data scope disimpan **per role-permission**, bukan per role, karena permission yang sama punya cakupan berbeda antar role (mis. `attendance.view`: Employee = `own`, Department Manager = `department`, HR Admin = `company`).

| Scope | Arti |
|---|---|
| `own` | Data milik sendiri (atau approval yang ditugaskan ke dirinya). |
| `team` | Bawahan langsung dan tidak langsung (`employees.manager_id`). |
| `department` | Departemen yang dikelola (`department_managers` aktif) beserta sub-departemen (`departments.parent_id`). |
| `branch` | Satu cabang. |
| `company` | Satu perusahaan. |
| `all` | Semua perusahaan (Super Admin). |

Urutan cakupan: `own < team < department < branch < company < all`.

## Aturan resolusi

1. Setiap user yang terhubung ke `employees` otomatis memegang role **Employee**, selain role yang ditetapkan di `user_roles`. Role lain di matriks hanya berisi permission *tambahan*.
2. Jika user punya beberapa role, ambil scope **terluas** per permission (`rbac.Grants.Add`).
3. Penyempitan di `user_roles`: bila `branch_id` / `department_id` terisi, scope `company` pada role itu dibatasi ke cabang/departemen tersebut (untuk "HR Admin sesuai kewenangannya"). `company_id` mengunci tenant; hanya Super Admin yang boleh tanpa `company_id`.
4. Baris `user_roles` dengan `expires_at` lampau diabaikan.
5. Department Manager tidak perlu `department_id` di `user_roles`: departemennya ditentukan dari `department_managers` (efektif per tanggal), sehingga pindah departemen tidak membutuhkan perubahan role.
6. Permission tanpa konsep data (mis. `*.manage` konfigurasi) dinilai pada scope `company`.
7. `approval.act` bermakna "hanya untuk `approval_assignments` yang ditujukan ke user ini" (scope `own`); siapa yang boleh approve ditentukan workflow, bukan role.

Query referensi untuk memuat grant satu user (PostgreSQL):

```sql
SELECT p.code, rp.data_scope, ur.company_id, ur.branch_id, ur.department_id
FROM user_roles ur
JOIN role_permissions rp ON rp.role_id = ur.role_id
JOIN permissions p ON p.id = rp.permission_id
WHERE ur.user_id = $1
  AND (ur.expires_at IS NULL OR ur.expires_at > now());
```

## Matriks ringkas

`S` = scope. `•` = ada. Daftar lengkap ada di `support/rbac/matrix.go`.

| Area | Employee | Dept Manager | HR Admin | HR Manager | Payroll Admin | Super Admin |
|---|---|---|---|---|---|---|
| Profil, dokumen, payslip sendiri | own | – | – | – | – | all |
| Clock in/out, koreksi, cuti, lembur (ajukan) | own | – | – | – | – | all |
| Lihat karyawan | – | department | company | company | company | all |
| Data sensitif (NIK, NPWP, rekening) | – | – | company | company | company | all |
| Buat/ubah/terminasi karyawan | – | – | company | – | – | all |
| Master organisasi (cabang, dept, jabatan, tipe) | – | – | company (manage) | company (view) | company (view) | all |
| Kehadiran (lihat) | own | department | company | company | company | all |
| Kehadiran manual, perangkat | – | – | company | – | – | all |
| Shift, jadwal, hari libur | view | schedule: department | company (manage) | company (view) | – | all |
| Jenis & kebijakan cuti, saldo adjust | – | – | – | company | – | all |
| Lihat cuti/lembur tim | – | department | company | company | company | all |
| Workflow approval (konfigurasi) | – | – | – | company | – | all |
| Tarif lembur | – | – | – | company | – | all |
| Struktur/komponen/gaji karyawan | – | – | – | – | company | all |
| Hitung / publish payroll | – | – | – | – | company | all |
| **Setujui payroll** | – | – | – | company | – | all |
| Kinerja: self-assess | own | – | – | – | – | all |
| Kinerja: nilai / finalisasi | – | assess: department | view | assess + finalize | – | all |
| Dashboard | employee | manager | hr | hr + manager | – | all |
| Laporan | – | attendance, leave, overtime | employee, attendance, leave, overtime | + turnover | overtime, payroll | all |
| Kelola user & role, audit log, sesi | – | – | user (tanpa assign role) | audit log | – | all |

Keputusan default yang perlu Anda konfirmasi:

- **Pemisahan tugas payroll**: Payroll Admin menghitung dan mempublikasikan, HR Manager menyetujui; tidak ada role selain Super Admin yang memegang `calculate` sekaligus `approve`.
- **Payroll Admin** diberi `employee.view_sensitive` (butuh rekening dan NPWP untuk pembayaran/pajak).
- **Assign role, kelola role, sesi** hanya Super Admin.
- `attendance.manage`, kebijakan cuti, dan tarif lembur dipisah antara HR Admin (operasional) dan HR Manager (kebijakan), mengikuti deskripsi role di PRD.

## Skenario uji dari PRD §10.3 yang menyentuh RBAC

- Manager mengakses data di luar cakupan bawahannya → harus ditolak (atau 404); query selalu difilter dengan scope, bukan hanya dicek di handler.
- Karyawan pindah departemen → scope Department Manager berubah mengikuti `department_managers` dan `employees.department_id`, tanpa menyentuh `user_roles`.
